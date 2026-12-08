//go:build integration

package cli

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	binary := t.TempDir() + "/ascii"
	command := exec.Command("go", "build", "-o", binary, "github.com/hangarbay/ascii.lang/cmd/ascii")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("go build: %v: %s", err, stderr.String())
	}
	return binary
}

func runASCII(t *testing.T, args ...string) (int, string) {
	t.Helper()
	command := exec.Command(buildBinary(t), args...)
	var stdout bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stdout
	err := command.Run()
	exit := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exit = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run ascii %v: %v", args, err)
	}
	return exit, stdout.String()
}

func findRepositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		t.Fatalf("locate module root: %v", err)
	}
	return strings.TrimSpace(string(dir))
}

func TestValidateAcceptsRepositorySpecifications(t *testing.T) {
	root := findRepositoryRoot(t)
	exit, output := runASCII(t, "validate", root+"/ascii")
	if exit != 0 {
		t.Fatalf("ascii validate returned %d:\n%s", exit, output)
	}
}

func TestValidateAcceptsExampleSpecifications(t *testing.T) {
	root := findRepositoryRoot(t)
	exit, output := runASCII(t, "validate", root+"/docs/examples")
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, " error ") {
			t.Fatalf("example specs must not contain error findings:\n%s", output)
		}
	}
	if exit != 0 {
		t.Fatalf("example specs should validate cleanly, exit=%d output:\n%s", exit, output)
	}
}

func TestValidateRejectsBrokenSpecification(t *testing.T) {
	exit, output := runASCII(t, "validate", t.TempDir())
	if exit != 2 {
		t.Fatalf("empty directory should be a run failure (exit 2), got %d: %s", exit, output)
	}
}

func TestSpecCommandPrintsEmbeddedSpecification(t *testing.T) {
	exit, output := runASCII(t, "spec")
	if exit != 0 || !strings.Contains(output, "ASCII-lang Language Specification") {
		t.Fatalf("ascii spec: exit=%d output=%q", exit, output)
	}
}
