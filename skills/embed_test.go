package skills

import (
	"io/fs"
	"testing"
)

func TestEverySkillEmbedded(t *testing.T) {
	want := []string{"ascii-ideate", "ascii-change", "ascii-review", "ascii-bootstrap"}
	tree := FS()
	for _, name := range want {
		data, err := fs.ReadFile(tree, name+"/SKILL.md")
		if err != nil || len(data) == 0 {
			t.Fatalf("skill %s missing from embed: %v", name, err)
		}
	}
}
