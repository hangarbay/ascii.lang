package asciilang

import (
	"strings"
	"testing"
)

func TestSpecAndRulesEmbedded(t *testing.T) {
	if !strings.Contains(string(Spec()), "ASCII-lang Language Specification") {
		t.Fatalf("spec content unexpected")
	}
	if !strings.Contains(string(Rules()), "ASCII-lang Rules") {
		t.Fatalf("rules content unexpected")
	}
}
