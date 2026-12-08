package asciilang

import _ "embed"

//go:embed specs/ASCII.md
var spec []byte

//go:embed specs/RULES.md
var rules []byte

func Spec() []byte { return spec }

func Rules() []byte { return rules }
