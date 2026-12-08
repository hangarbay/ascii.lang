package lint

import (
	"fmt"
	"strings"
)

type segment struct {
	start int
	end   int
}

func checkDiagrams(module *Module) []Finding {
	var findings []Finding
	for _, block := range module.Relationships {
		findings = append(findings, checkRelationshipBlock(module, block)...)
	}
	for _, feature := range module.Features {
		findings = append(findings, checkBlocks(module, feature.Blocks)...)
		for _, operation := range feature.Operations {
			findings = append(findings, checkBlocks(module, operation.Blocks)...)
		}
	}
	return findings
}

func checkBlocks(module *Module, blocks []Block) []Finding {
	var findings []Finding
	for _, block := range blocks {
		switch block.Kind {
		case "architecture":
			findings = append(findings, checkArchitecture(module, block)...)
		case "sequence":
			findings = append(findings, checkSequence(module, block)...)
		case "relationships":
			findings = append(findings, checkRelationshipBlock(module, block)...)
		case "flow":
			findings = append(findings, checkFlow(module, block)...)
		case "decision":
			findings = append(findings, checkDecision(module, block)...)
		}
	}
	return findings
}

func borderSegments(line string) []segment {
	var segments []segment
	i := 0
	for i < len(line) {
		if line[i] != '+' {
			i++
			continue
		}
		j := i + 1
		for j < len(line) && (line[j] == '-' || line[j] == '+') {
			j++
		}
		run := line[i:j]
		if line[j-1] == '+' && strings.Contains(run, "-") {
			segments = append(segments, segment{start: i, end: j - 1})
		}
		i = j
	}
	return segments
}

func hasCharAt(line string, index int, char byte) bool {
	return index >= 0 && index < len(line) && line[index] == char
}

func checkArchitecture(module *Module, block Block) []Finding {
	var findings []Finding
	lines := block.Lines
	for index, line := range lines {
		for _, seg := range borderSegments(line) {
			openAbove := index == 0 || !hasCharAt(lines[index-1], seg.start, '|')
			openBelow := index+1 < len(lines) && hasCharAt(lines[index+1], seg.start, '|')
			if !openAbove || !openBelow {
				continue
			}
			if !hasMatchingBottom(lines, index, seg) {
				findings = append(findings, newFinding("DGM001", module.Path, block.Line+index+1, seg.start+1,
					"box border starting at column %d is never closed", seg.start+1))
			}
		}
		for position, r := range line {
			if r != '>' {
				continue
			}
			if !hasCharAt(line, position+1, '|') && !hasCharAt(line, position+1, '+') {
				findings = append(findings, newFinding("DGM004", module.Path, block.Line+index+1, position+1,
					"arrow at column %d does not point at a box", position+1))
			}
		}
	}
	return findings
}

func hasMatchingBottom(lines []string, top int, seg segment) bool {
	for index := top + 1; index < len(lines); index++ {
		if !hasCharAt(lines[index], seg.start, '|') || !hasCharAt(lines[index], seg.end, '|') {
			if !containsSegment(lines[index], seg) {
				return false
			}
		}
		if containsSegment(lines[index], seg) {
			return true
		}
	}
	return false
}

func containsSegment(line string, want segment) bool {
	for _, seg := range borderSegments(line) {
		if seg.start == want.start && seg.end == want.end {
			return true
		}
	}
	return false
}

func checkSequence(module *Module, block Block) []Finding {
	var findings []Finding
	lines := block.Lines
	if len(lines) < 3 {
		if len(lines) > 0 {
			findings = append(findings, newFinding("DGM001", module.Path, block.Line+1, 1,
				"sequence diagram needs a header row, participant row, and border row"))
		}
		return findings
	}
	borderIndex := 2
	centers := lifelineCenters(lines[borderIndex])
	if len(centers) == 0 {
		findings = append(findings, newFinding("DGM001", module.Path, block.Line+borderIndex+1, 1,
			"sequence diagram border row declares no participant lifelines"))
		return findings
	}
	want := map[int]bool{}
	for _, center := range centers {
		want[center] = true
	}
	for index := borderIndex + 1; index < len(lines); index++ {
		line := lines[index]
		if strings.TrimSpace(line) == "" {
			continue
		}
		seen := map[int]bool{}
		for position, r := range line {
			if r == '|' {
				seen[position] = true
			}
		}
		if len(seen) == 0 {
			continue
		}
		if len(seen) != len(want) || !sameColumns(seen, want) {
			findings = append(findings, newFinding("DGM002", module.Path, block.Line+index+1, 1,
				"lifelines %v do not match participant columns %v", sortedColumns(seen), centers))
		}
		for position, r := range line {
			switch r {
			case '>':
				if !hasCharAt(line, position+1, '|') || !want[position+1] {
					findings = append(findings, newFinding("DGM003", module.Path, block.Line+index+1, position+1,
						"arrow at column %d does not land on a participant lifeline", position+1))
				}
			case '<':
				if !hasCharAt(line, position-1, '|') || !want[position-1] {
					findings = append(findings, newFinding("DGM003", module.Path, block.Line+index+1, position+1,
						"arrow at column %d does not land on a participant lifeline", position+1))
				}
			}
		}
	}
	return findings
}

func lifelineCenters(border string) []int {
	var centers []int
	for _, seg := range borderSegments(border) {
		for i := seg.start + 1; i < seg.end; i++ {
			if border[i] == '+' {
				centers = append(centers, i)
			}
		}
	}
	return centers
}

func sameColumns(a, b map[int]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for column := range a {
		if !b[column] {
			return false
		}
	}
	return true
}

func sortedColumns(seen map[int]bool) []int {
	columns := make([]int, 0, len(seen))
	for column := range seen {
		columns = append(columns, column)
	}
	for i := 0; i < len(columns); i++ {
		for j := i + 1; j < len(columns); j++ {
			if columns[j] < columns[i] {
				columns[i], columns[j] = columns[j], columns[i]
			}
		}
	}
	return columns
}

var relationshipLabels = []string{"is-a", "has-a", "composition"}

func checkRelationshipBlock(module *Module, block Block) []Finding {
	var findings []Finding
	for index, line := range block.Lines {
		if !strings.Contains(line, ">") {
			continue
		}
		labelled := hasRelationshipLabel(line)
		if !labelled && index > 0 && hasRelationshipLabel(block.Lines[index-1]) {
			labelled = true
		}
		if !labelled {
			findings = append(findings, newFinding("DGM005", module.Path, block.Line+index+1, 1,
				"relationship edge is missing an is-a, has-a, or composition label"))
		}
	}
	return findings
}

func hasRelationshipLabel(line string) bool {
	for _, label := range relationshipLabels {
		if strings.Contains(line, label) {
			return true
		}
	}
	return false
}

func checkFlow(module *Module, block Block) []Finding {
	type edge struct {
		from  string
		to    string
		guard string
		line  int
	}
	var edges []edge
	for index, line := range block.Lines {
		from, rest, ok := splitOnce(line, "->")
		if !ok {
			continue
		}
		to := rest
		guard := ""
		if target, condition, hasGuard := splitOnce(rest, ":"); hasGuard {
			to = target
			guard = trimSpace(condition)
		}
		edges = append(edges, edge{
			from:  trimSpace(from),
			to:    trimSpace(to),
			guard: guard,
			line:  block.Line + index + 1,
		})
	}
	if len(edges) == 0 {
		return nil
	}
	outgoing := map[string]int{}
	terminalGuards := map[string][]string{}
	for _, e := range edges {
		outgoing[e.from]++
		terminalGuards[e.to] = append(terminalGuards[e.to], e.guard)
	}
	var findings []Finding
	reported := map[string]bool{}
	for _, e := range edges {
		if outgoing[e.to] > 0 || reported[e.to] {
			continue
		}
		if isTerminalNode(e.to, terminalGuards[e.to]) {
			continue
		}
		reported[e.to] = true
		findings = append(findings, newFinding("FLW001", module.Path, e.line, 0,
			"flow node %q has no outgoing transition and no terminal outcome", e.to))
	}
	return findings
}

func isTerminalNode(node string, guards []string) bool {
	switch node {
	case "end", "return", "raise":
		return true
	}
	for _, guard := range guards {
		lower := strings.ToLower(guard)
		for _, outcome := range []string{"return", "raise", "wait", "loop", "stop"} {
			if strings.Contains(lower, outcome) {
				return true
			}
		}
	}
	return false
}

func checkDecision(module *Module, block Block) []Finding {
	if strings.Contains(strings.ToLower(block.Name), "unordered") {
		return nil
	}
	for _, line := range block.Lines {
		lower := strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(lower, "else") ||
			strings.Contains(lower, "unordered") ||
			strings.Contains(lower, "no result") {
			return nil
		}
	}
	return []Finding{newFinding("DEC001", module.Path, block.Line, 0,
		"decision block %q has no else branch and does not state that unmatched input yields no result",
		blockLabel(block))}
}

func blockLabel(block Block) string {
	if block.Name != "" {
		return block.Name
	}
	return fmt.Sprintf("%s:%d", block.Kind, block.Line)
}
