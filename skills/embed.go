package skills

import (
	"embed"
	"io/fs"
)

//go:embed ascii-contract/SKILL.md ascii-change/SKILL.md ascii-review/SKILL.md ascii-bootstrap/SKILL.md
var files embed.FS

func FS() fs.FS { return files }
