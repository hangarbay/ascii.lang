package lint

import (
	"fmt"
	"sort"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Path     string   `json:"path"`
	Line     int      `json:"line,omitempty"`
	Column   int      `json:"column,omitempty"`
	Message  string   `json:"message"`
}

func (f Finding) String() string {
	position := f.Path
	if f.Line > 0 {
		position = fmt.Sprintf("%s:%d", position, f.Line)
		if f.Column > 0 {
			position = fmt.Sprintf("%s:%d", position, f.Column)
		}
	}
	return fmt.Sprintf("%s: %s %s: %s", position, f.Severity, f.Code, f.Message)
}

type Rule struct {
	Code     string
	Layer    string
	Severity Severity
	Summary  string
}

var Rules = []Rule{
	{"LEX001", "lexical", SeverityError, "tab used for indentation"},
	{"LEX002", "lexical", SeverityError, "file is not valid UTF-8"},
	{"LEX003", "lexical", SeverityError, "unterminated string literal"},

	{"GRM001", "structural", SeverityError, "unknown top-level declaration"},
	{"GRM002", "structural", SeverityError, "missing module declaration"},
	{"GRM003", "structural", SeverityError, "malformed declaration or block header"},
	{"GRM004", "structural", SeverityError, "indentation does not form a valid block"},
	{"GRM005", "structural", SeverityError, "duplicate section within one block"},

	{"SEM001", "semantic", SeverityError, "duplicate declaration name within a module"},
	{"SEM002", "semantic", SeverityError, "unresolved use target"},
	{"SEM003", "semantic", SeverityError, "use cycle"},
	{"SEM004", "semantic", SeverityError, "feature missing a required signature section"},
	{"SEM005", "semantic", SeverityError, "feature missing required behavior"},
	{"SEM006", "semantic", SeverityError, "referenced type is undeclared"},

	{"DGM001", "diagram", SeverityError, "unclosed or ragged box border in an architecture diagram"},
	{"DGM002", "diagram", SeverityError, "sequence lifeline column missing from a message row"},
	{"DGM003", "diagram", SeverityError, "message arrow endpoint does not land on a declared lifeline"},
	{"DGM004", "diagram", SeverityError, "arrow or edge points at an undeclared node or participant"},
	{"DGM005", "diagram", SeverityError, "relationship edge without an is-a, has-a, or composition label"},
	{"FLW001", "diagram", SeverityError, "reachable flow path lacking a terminal outcome"},
	{"DEC001", "diagram", SeverityError, "decision block without a fallback branch"},

	{"STY001", "policy", SeverityWarning, "feature without an architecture block"},
	{"STY002", "policy", SeverityWarning, "feature with domain entities but no relationships block"},
	{"STY003", "policy", SeverityWarning, "feature without a concrete example"},
	{"STY004", "policy", SeverityWarning, "module name does not match its path below ascii/"},
	{"STY005", "policy", SeverityWarning, "requirement line without a normative keyword"},
	{"STY006", "policy", SeverityWarning, "more than one requirement statement on one line"},
}

var rulesByCode = func() map[string]Rule {
	byCode := make(map[string]Rule, len(Rules))
	for _, rule := range Rules {
		byCode[rule.Code] = rule
	}
	return byCode
}()

func Lookup(code string) (Rule, bool) {
	rule, ok := rulesByCode[code]
	return rule, ok
}

func SeverityFor(code string) Severity {
	if rule, ok := Lookup(code); ok {
		return rule.Severity
	}
	return SeverityError
}

func Codes() []Rule {
	ordered := make([]Rule, len(Rules))
	copy(ordered, Rules)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Code < ordered[j].Code })
	return ordered
}

func newFinding(code, path string, line, column int, format string, args ...any) Finding {
	return Finding{
		Code:     code,
		Severity: SeverityFor(code),
		Path:     path,
		Line:     line,
		Column:   column,
		Message:  fmt.Sprintf(format, args...),
	}
}
