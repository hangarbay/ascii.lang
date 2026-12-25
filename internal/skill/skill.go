package skill

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/hangarbay/ascii.lang/skills"
)

var Names = []string{"ascii-contract", "ascii-change", "ascii-review", "ascii-bootstrap"}

var ErrNoTargets = errors.New("no agent skill directory detected; pass --dir or --target")

type Target struct {
	Agent     string
	Directory string
}

func Detect() []Target {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}
	candidates := []struct {
		agent string
		dir   string
		owner string
	}{
		{"claude", filepath.Join(home, ".claude", "skills"), filepath.Join(home, ".claude")},
		{"crush", filepath.Join(configHome, "crush", "skills"), filepath.Join(configHome, "crush")},
	}
	var targets []Target
	for _, candidate := range candidates {
		info, err := os.Stat(candidate.owner)
		if err != nil || !info.IsDir() {
			continue
		}
		targets = append(targets, Target{Agent: candidate.agent, Directory: candidate.dir})
	}
	return targets
}

func Install(destination string) error {
	return copySkills(destination)
}

func copySkills(destination string) error {
	source := skills.FS()
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(source, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		target := filepath.Join(destination, path)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
