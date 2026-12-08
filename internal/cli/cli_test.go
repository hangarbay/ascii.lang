package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hangarbay/ascii.lang/internal/skill"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func writeSpec(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

const validSpec = `module demo

feature Demo
  input: None
  output: Text

  architecture demo-boundary
    +--------+       +---------+
    | Caller |------>|  Demo   |
    +--------+       +---------+

  relationships none: no domain entities

  MUST return the text "ok".

  example standard
    None => "ok"
`

func TestHelpAndVersion(t *testing.T) {
	code, stdout, _ := run(t)
	if code != exitClean || !strings.Contains(stdout, "Usage:") {
		t.Fatalf("no args: code=%d stdout=%q", code, stdout)
	}
	code, stdout, _ = run(t, "--version")
	if code != exitClean || !strings.HasPrefix(stdout, "ascii ") {
		t.Fatalf("version: code=%d stdout=%q", code, stdout)
	}
}

func TestUnknownCommandFails(t *testing.T) {
	code, _, stderr := run(t, "deploy")
	if code != exitFailure {
		t.Fatalf("expected exit %d, got %d", exitFailure, code)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestValidateCleanProject(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, filepath.Join(dir, "ascii"), "demo.ascii", validSpec)
	code, stdout, stderr := run(t, "validate", dir)
	if code != exitClean {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("expected no findings, got %q", stdout)
	}
}

func TestValidateFindingsExitCode(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, filepath.Join(dir, "ascii"), "broken.ascii", "feature Missing\n  input: None\n")
	code, stdout, _ := run(t, "validate", dir)
	if code != exitFindings {
		t.Fatalf("expected exit %d, got %d (%q)", exitFindings, code, stdout)
	}
	if !strings.Contains(stdout, "error") {
		t.Fatalf("expected error finding, got %q", stdout)
	}
}

func TestValidateStrictPromotesWarnings(t *testing.T) {
	dir := t.TempDir()
	warningOnly := `module demo

feature Demo
  input: None
  output: Text

  architecture demo-boundary
    +--------+       +---------+
    | Caller |------>|  Demo   |
    +--------+       +---------+

  relationships none: no domain entities

  MUST return the text "ok".
`
	writeSpec(t, filepath.Join(dir, "ascii"), "demo.ascii", warningOnly)
	if code, _, _ := run(t, "validate", dir); code != exitClean {
		t.Fatalf("warnings must not fail without --strict, got %d", code)
	}
	if code, _, _ := run(t, "validate", "--strict", dir); code != exitFindings {
		t.Fatalf("--strict should fail on warnings, got %d", code)
	}
}

func TestValidateJSON(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, filepath.Join(dir, "ascii"), "broken.ascii", "feature Missing\n  input: None\n")
	code, stdout, _ := run(t, "validate", "--json", dir)
	if code != exitFindings {
		t.Fatalf("expected findings exit, got %d", code)
	}
	var report jsonReport
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("invalid json: %v (%q)", err, stdout)
	}
	if report.Summary.Errors == 0 || len(report.Findings) == 0 {
		t.Fatalf("expected error findings in report: %+v", report)
	}
}

func TestValidateMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	code, _, stderr := run(t, "validate", dir)
	if code != exitFailure {
		t.Fatalf("expected exit %d, got %d", exitFailure, code)
	}
	if !strings.Contains(stderr, "ascii") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestValidateUnknownFlag(t *testing.T) {
	code, _, stderr := run(t, "validate", "--nope")
	if code != exitFailure || !strings.Contains(stderr, "unknown flag") {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}

func TestValidateCodes(t *testing.T) {
	code, stdout, _ := run(t, "validate", "--codes")
	if code != exitClean {
		t.Fatalf("code=%d", code)
	}
	for _, want := range []string{"LEX001", "DGM002", "STY001"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("codes output missing %s", want)
		}
	}
}

func TestServeSpecAndRules(t *testing.T) {
	code, stdout, _ := run(t, "spec")
	if code != exitClean || !strings.Contains(stdout, "ASCII-lang Language Specification") {
		t.Fatalf("spec: code=%d", code)
	}
	code, stdout, _ = run(t, "rules")
	if code != exitClean || !strings.Contains(stdout, "ASCII-lang Rules") {
		t.Fatalf("rules: code=%d", code)
	}
}

func TestSkillInstallDetectsAgents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	code, stdout, stderr := run(t, "skill", "install")
	if code != exitClean {
		t.Fatalf("install: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "claude") {
		t.Fatalf("stdout = %q", stdout)
	}
	for _, name := range skill.Names {
		if _, err := os.Stat(filepath.Join(home, ".claude", "skills", name, "SKILL.md")); err != nil {
			t.Fatalf("skill %s not installed: %v", name, err)
		}
	}
	if code, repeat, _ := run(t, "skill", "install"); code != exitClean {
		t.Fatalf("repeat install should upsert, got %d", code)
	} else if !strings.Contains(repeat, "claude") {
		t.Fatalf("repeat install stdout = %q", repeat)
	}
}

func TestSkillInstallRejectsArgs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	if code, _, stderr := run(t, "skill", "install", "--dir", "x"); code != exitFailure || !strings.Contains(stderr, "no arguments") {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}

func TestSkillInstallWithoutAgentFails(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	code, _, stderr := run(t, "skill", "install")
	if code != exitFailure || !strings.Contains(stderr, "--dir") {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}
