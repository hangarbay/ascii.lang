package lint

import (
	"strings"
	"testing"
)

func lintSource(name, source string) []Finding {
	module := ParseModule(name, []byte(source))
	findings := append([]Finding{}, module.Findings...)
	findings = append(findings, checkSemantics([]*Module{module})...)
	findings = append(findings, checkDiagrams(module)...)
	findings = append(findings, checkPolicy(module)...)
	sortFindings(findings)
	return findings
}

func expectCode(t *testing.T, name, source, code string) {
	t.Helper()
	findings := lintSource(name, source)
	for _, finding := range findings {
		if finding.Code == code {
			return
		}
	}
	t.Fatalf("%s: expected finding %s, got %v", name, code, findings)
}

func expectClean(t *testing.T, name, source string) {
	t.Helper()
	if findings := lintSource(name, source); len(findings) != 0 {
		t.Fatalf("%s: expected no findings, got %v", name, findings)
	}
}

func hasCode(findings []Finding, code string) bool {
	for _, finding := range findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

const fullFeature = `module fixtures

type TaskID = Integer

type Task = { id: TaskID, title: Text, completed: Boolean }

feature Fixtures
  input: None
  output: None

  architecture fixture-boundary
    +--------+       +------------+
    | Caller |------>| Fixtures   |
    +--------+       +------------+

  relationships none: fixture module declares scalar helpers only

  MUST ignore this placeholder requirement.

  example placeholder
    None => None
`

const bareFeature = `module fixtures

feature Bare
  input: None
  output: None

  architecture bare-boundary
    +--------+       +---------+
    | Caller |------>|   Bare  |
    +--------+       +---------+

  MUST work at all times.
`

func TestParseModuleAcceptsWellFormedModule(t *testing.T) {
	expectClean(t, "fixtures.ascii", fullFeature)
}

func TestLexicalRules(t *testing.T) {
	expectCode(t, "fixtures.ascii", fullFeature+"\n\n\tconst Broken: Text = value\n", "LEX001")
	expectCode(t, "fixtures.ascii", "module \"\xc3\x28\"\n", "LEX002")
	expectCode(t, "fixtures.ascii", "module fixtures\n\nconst Broken: Text = \"unterminated\n", "LEX003")
}

func TestStructuralRules(t *testing.T) {
	expectCode(t, "fixtures.ascii", "module fixtures\n\nnonsense here\n", "GRM001")
	expectCode(t, "fixtures.ascii", "module\n", "GRM003")
	expectCode(t, "fixtures.ascii", "module one\n\nmodule two\n", "GRM003")
	expectCode(t, "fixtures.ascii", "module fixtures\n\n feature Skewed\n", "GRM004")
	expectCode(t, "fixtures.ascii",
		"module fixtures\n\nfeature Once\n  input: None\n  input: None\n  output: None\n  MUST work\n", "GRM005")
	expectCode(t, "fixtures.ascii", "feature Stranded\n  input: None\n  output: None\n  MUST work\n", "GRM002")
}

func TestSemanticRules(t *testing.T) {
	expectCode(t, "fixtures.ascii", fullFeature+"\n\nfeature Fixtures\n  input: None\n  output: None\n  MUST work\n", "SEM001")
	expectCode(t, "fixtures.ascii", "module fixtures\n\nuse elsewhere\n\nfeature X\n  input: None\n  output: None\n  MUST work\n", "SEM002")
	expectCode(t, "fixtures.ascii",
		strings.Replace(fullFeature, "input: None", "input: Review", 1), "SEM006")
	expectCode(t, "fixtures.ascii", "module fixtures\n\nfeature Empty\n  output: None\n", "SEM004")
	expectCode(t, "fixtures.ascii",
		strings.Replace(fullFeature, "  MUST ignore this placeholder requirement.\n", "", 1), "SEM005")
}

func TestPolicyRules(t *testing.T) {
	noArchitecture := "module fixtures\n\nfeature Bare\n  input: None\n  output: None\n  MUST work at all times\n"
	expectCode(t, "fixtures.ascii", noArchitecture, "STY001")

	if hasCode(lintSource("fixtures.ascii", fullFeature), "STY002") {
		t.Fatalf("unexpected STY002 for a spec with relationships")
	}
	relaxed := strings.Replace(fullFeature,
		"  relationships none: fixture module declares scalar helpers only\n", "", 1)
	expectCode(t, "fixtures.ascii", relaxed, "STY002")

	expectCode(t, "fixtures.ascii", bareFeature, "STY003")
}

func TestPolicyRequirementStyle(t *testing.T) {
	if !hasCode(lintSource("fixtures.ascii",
		bareFeature+"  this prose must not count\n"), "STY005") {
		t.Fatalf("expected STY005 for requirement-like prose")
	}
	if hasCode(lintSource("fixtures.ascii",
		bareFeature+"  MUST exit 0 when clean,\n  and 1 when findings exist.\n"), "STY005") {
		t.Fatalf("wrapped requirement continuation must not be flagged as prose")
	}
	expectCode(t, "fixtures.ascii", bareFeature+"  MUST ship quickly. MUST verify it carefully\n", "STY006")
}

func renderNarrow(drift bool) []string {
	widths := []int{8, 8}
	starts := []int{0, widths[0] + 7}
	centers := []int{widths[0] / 2, starts[1] + widths[1]/2}
	total := starts[1] + widths[1]

	newRow := func() []byte { return []byte(strings.Repeat(" ", total)) }

	top := newRow()
	top[0], top[widths[0]-1] = '+', '+'
	top[starts[1]], top[total-1] = '+', '+'
	for i := 1; i < widths[0]-1; i++ {
		top[i] = '-'
	}
	for i := starts[1] + 1; i < total-1; i++ {
		top[i] = '-'
	}

	names := newRow()
	for side, name := range []string{"Left", "Right"} {
		left, width := starts[side], widths[side]
		names[left], names[left+width-1] = '|', '|'
		for i, char := range name {
			names[left+2+i] = byte(char)
		}
	}

	bottom := newRow()
	for side := range starts {
		start, width, center := starts[side], widths[side], centers[side]
		for i := start; i < start+width; i++ {
			bottom[i] = '-'
		}
		bottom[start], bottom[start+width-1] = '+', '+'
		bottom[center] = '+'
	}

	lifeline := newRow()
	lifeline[centers[0]] = '|'
	lifeline[centers[1]] = '|'

	label := newRow()
	copy(label, lifeline)
	for i, char := range " do it " {
		label[centers[0]+1+i] = byte(char)
	}

	forward := newRow()
	copy(forward, lifeline)
	for i := centers[0] + 1; i < centers[1]-1; i++ {
		forward[i] = '-'
	}
	if drift {
		lifeline = newRow()
		lifeline[centers[0]+1] = '|'
		lifeline[centers[1]] = '|'
		forward[centers[1]-2] = '>'
	} else {
		forward[centers[1]-1] = '>'
	}

	return []string{trim(top), trim(names), trim(bottom), trim(lifeline), trim(label), trim(forward), trim(lifeline)}
}

func trim(row []byte) string {
	return strings.TrimRight(string(row), " ")
}

func blockSource(header string, rows []string) string {
	var builder strings.Builder
	builder.WriteString("\n  " + header + "\n")
	for _, row := range rows {
		builder.WriteString("    " + row + "\n")
	}
	return builder.String()
}

func TestDiagramRules(t *testing.T) {
	diagram := fullFeature + blockSource("sequence narrow", renderNarrow(false))
	expectClean(t, "fixtures.ascii", diagram)

	drifted := fullFeature + blockSource("sequence narrow", renderNarrow(true))
	expectCode(t, "fixtures.ascii", drifted, "DGM002")

	unlabelled := strings.Replace(fullFeature,
		"  relationships none: fixture module declares scalar helpers only\n",
		"  relationships broken\n    | A |---------->| B |\n", 1)
	expectCode(t, "fixtures.ascii", unlabelled, "DGM005")
}

func TestDecisionAndFlowRules(t *testing.T) {
	expectCode(t, "fixtures.ascii", fullFeature+"\n\n  decision missing-fallback\n    if broken -> return 1\n", "DEC001")
	expectClean(t, "fixtures.ascii", fullFeature+"\n\n  decision covered\n    if broken -> return 1\n    else -> return 2\n")
	expectCode(t, "fixtures.ascii",
		fullFeature+"\n\n  flow dead-end\n    start -> check\n    check -> done : ok\n", "FLW001")
}

func TestOperationBodiesParse(t *testing.T) {
	source := fullFeature + `

  operation Ship(task: Task) -> Task
    MUST return a shipped task.
    algorithm
      mark task shipped
      return task
`
	findings := lintSource("fixtures.ascii", source)
	if hasCode(findings, "GRM001") {
		t.Fatalf("operation body should parse cleanly, got %v", findings)
	}
	module := ParseModule("fixtures.ascii", []byte(source))
	operations := module.Features[0].Operations
	if len(operations) != 1 || operations[0].Name != "Ship" {
		t.Fatalf("operation not parsed: %+v", operations)
	}
	if operations[0].Result != "Task" || len(operations[0].Parameters) != 1 {
		t.Fatalf("operation signature not parsed: %+v", operations[0])
	}
}
