package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectFindsInstalledAgents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	if targets := Detect(); len(targets) != 0 {
		t.Fatalf("expected no targets in an empty home, got %v", targets)
	}

	mkdir(t, filepath.Join(home, ".claude"))
	mkdir(t, filepath.Join(home, ".config", "crush"))

	targets := Detect()
	if len(targets) != 2 {
		t.Fatalf("targets = %v, want claude and crush", targets)
	}
	if targets[0].Agent != "claude" || targets[1].Agent != "crush" {
		t.Fatalf("targets = %v", targets)
	}
}

func TestDetectHonoursXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	config := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", config)

	mkdir(t, filepath.Join(config, "crush"))

	targets := Detect()
	if len(targets) != 1 || targets[0].Directory != filepath.Join(config, "crush", "skills") {
		t.Fatalf("targets = %v", targets)
	}
}

func TestInstallUpsertsEverySkill(t *testing.T) {
	destination := t.TempDir()
	if err := Install(destination); err != nil {
		t.Fatalf("Install(): %v", err)
	}
	for _, name := range Names {
		data, err := os.ReadFile(filepath.Join(destination, name, "SKILL.md"))
		if err != nil || len(data) == 0 {
			t.Fatalf("installed skill %s unreadable: %v", name, err)
		}
	}

	stale := filepath.Join(destination, "ascii-review", "SKILL.md")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatalf("stale: %v", err)
	}
	if err := Install(destination); err != nil {
		t.Fatalf("second install: %v", err)
	}
	data, err := os.ReadFile(stale)
	if err != nil || string(data) == "stale" {
		t.Fatalf("upsert did not replace stale content: %q", data)
	}
}

func TestInstallPreservesUnbundledSkills(t *testing.T) {
	destination := t.TempDir()
	userSkill := filepath.Join(destination, "ascii-ideate", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(userSkill), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(userSkill, []byte("user-installed"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := Install(destination); err != nil {
		t.Fatalf("Install(): %v", err)
	}
	data, err := os.ReadFile(userSkill)
	if err != nil || string(data) != "user-installed" {
		t.Fatalf("install must not delete skills it does not bundle: %v %q", err, data)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}
