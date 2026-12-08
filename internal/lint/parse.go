package lint

import (
	"sort"
	"unicode/utf8"
)

type Module struct {
	Path          string
	Name          string
	Line          int
	Uses          []Use
	Decls         []Decl
	Features      []Feature
	Relationships []Block
	Findings      []Finding
}

type Use struct {
	Name  string
	Alias string
	Line  int
}

type Decl struct {
	Kind   string
	Name   string
	Line   int
	Value  string
	Fields []string
	Cases  []string
}

type Feature struct {
	Name         string
	Line         int
	Input        string
	Output       string
	Returns      string
	HasInput     bool
	HasOutput    bool
	HasReturns   bool
	States       []Decl
	Requirements []TextLine
	Operations   []Operation
	Blocks       []Block
	Prose        []TextLine
}

type Operation struct {
	Name         string
	Line         int
	Signature    string
	Parameters   []Parameter
	Result       string
	Requirements []TextLine
	Blocks       []Block
}

type Parameter struct {
	Name string
	Type string
}

type Block struct {
	Kind  string
	Name  string
	Line  int
	Lines []string
}

type TextLine struct {
	Line int
	Text string
}

func (f Feature) HasBlock(kind string) bool { return hasBlock(f.Blocks, kind) }

func (m *Module) hasRelationshipsBlock() bool {
	if len(m.Relationships) > 0 {
		return true
	}
	for _, feature := range m.Features {
		if feature.HasBlock("relationships") {
			return true
		}
	}
	return false
}

func hasBlock(blocks []Block, kind string) bool {
	for _, block := range blocks {
		if block.Kind == kind {
			return true
		}
	}
	return false
}

var blockKinds = map[string]bool{
	"algorithm":     true,
	"architecture":  true,
	"sequence":      true,
	"trace":         true,
	"flow":          true,
	"decision":      true,
	"logic":         true,
	"invariant":     true,
	"relationships": true,
	"example":       true,
}

var requirementPrefixes = []string{"MUST NOT", "MUST", "SHOULD NOT", "SHOULD", "MAY"}

type parser struct {
	lines        []string
	mod          *Module
	enum         int
	continuation bool
}

func ParseModule(path string, data []byte) *Module {
	mod := &Module{Path: path}
	if !utf8.Valid(data) {
		mod.report(1, 0, "LEX002", "file is not valid UTF-8")
		return mod
	}
	p := &parser{lines: splitLines(string(data)), mod: mod}
	p.parse()
	if p.mod.Line == 0 {
		p.mod.report(1, 0, "GRM002", "missing module declaration; start the file with 'module Name'")
	}
	return mod
}

func (m *Module) report(line, column int, code, format string, args ...any) {
	m.Findings = append(m.Findings, newFinding(code, m.Path, line, column, format, args...))
}

func splitLines(text string) []string {
	var lines []string
	var current []rune
	for _, r := range text {
		switch r {
		case '\n':
			lines = append(lines, string(current))
			current = current[:0]
		case '\r':
		default:
			current = append(current, r)
		}
	}
	if len(current) > 0 {
		lines = append(lines, string(current))
	}
	return lines
}

func (p *parser) parse() {
	var feature *Feature
	var operation *Operation
	enumOpen := false

	for i := 0; i < len(p.lines); i++ {
		line := i + 1
		indent, hasTab := indentation(p.lines[i])
		if hasTab {
			p.mod.report(line, indent+1, "LEX001", "tab used for indentation")
			continue
		}
		text := trimSpace(p.lines[i])
		if text == "" || startsWith(text, "#") {
			continue
		}
		if countQuotes(text)%2 != 0 {
			p.mod.report(line, 0, "LEX003", "unterminated string literal")
		}
		if indent%indentUnit != 0 {
			p.mod.report(line, indent+1, "GRM004", "indentation must use two spaces per level")
			continue
		}
		depth := indent / indentUnit

		if depth == 0 {
			enumOpen = false
			feature = nil
			operation = nil
			var consumed int
			feature, operation, enumOpen, consumed = p.topLevel(i, text, line)
			i = consumed
			continue
		}
		if depth == 1 {
			if enumOpen {
				p.enumCase(text, line)
				continue
			}
			if feature == nil {
				p.mod.report(line, 0, "GRM004", "indented content without an enclosing declaration")
				continue
			}
			consumed := p.featureLevel(i, text, line, feature, &operation)
			i = consumed
			continue
		}
		if operation == nil {
			if feature != nil {
				feature.Prose = append(feature.Prose, TextLine{Line: line, Text: text})
				continue
			}
			p.mod.report(line, 0, "GRM004", "indented content without an enclosing block")
			continue
		}
		consumed := p.operationLevel(i, text, line, operation)
		i = consumed
	}
}

func (p *parser) topLevel(i int, text string, line int) (feature *Feature, operation *Operation, enumOpen bool, consumed int) {
	keyword, rest := splitKeyword(text)
	consumed = i
	switch keyword {
	case "module":
		name, ok := singleToken(rest)
		switch {
		case !ok:
			p.mod.report(line, 0, "GRM003", "module expects exactly one name")
		case p.mod.Name != "":
			p.mod.report(line, 0, "GRM003", "duplicate module declaration")
		default:
			p.mod.Name = name
			p.mod.Line = line
		}
	case "use":
		p.use(rest, line)
	case "type":
		consumed = p.typeDecl(i, rest, line)
	case "const":
		p.constDecl(rest, line)
	case "enum":
		name, ok := singleToken(rest)
		if !ok {
			p.mod.report(line, 0, "GRM003", "enum expects exactly one name")
			break
		}
		p.mod.Decls = append(p.mod.Decls, Decl{Kind: "enum", Name: name, Line: line})
		p.enum = len(p.mod.Decls) - 1
		enumOpen = true
	case "relationships":
		block, last := p.collectBlock(i, "relationships", optionalName(rest))
		p.mod.Relationships = append(p.mod.Relationships, block)
		consumed = last
	case "feature":
		p.continuation = false
		name, ok := singleToken(rest)
		if !ok {
			p.mod.report(line, 0, "GRM003", "feature expects exactly one name")
			break
		}
		p.mod.Features = append(p.mod.Features, Feature{Name: name, Line: line})
		feature = &p.mod.Features[len(p.mod.Features)-1]
	default:
		p.mod.report(line, 0, "GRM001", "unknown top-level declaration %q", keyword)
	}
	return feature, nil, enumOpen, consumed
}

func (p *parser) use(rest string, line int) {
	tokens := fields(rest)
	if len(tokens) == 0 || len(tokens) > 3 {
		p.mod.report(line, 0, "GRM003", "use expects a module name and optional 'as alias'")
		return
	}
	entry := Use{Name: tokens[0], Line: line}
	if len(tokens) == 3 {
		if tokens[1] != "as" {
			p.mod.report(line, 0, "GRM003", "use alias must be written 'as name'")
			return
		}
		entry.Alias = tokens[2]
	}
	p.mod.Uses = append(p.mod.Uses, entry)
}

func (p *parser) typeDecl(i int, rest string, line int) int {
	rest, consumed := p.recordBody(i, rest)
	name, typeExpr, ok := splitOnce(rest, "=")
	if !ok || trimSpace(name) == "" || trimSpace(typeExpr) == "" {
		p.mod.report(line, 0, "GRM003", "type declaration expects 'Name = Type'")
		return consumed
	}
	p.mod.Decls = append(p.mod.Decls, Decl{
		Kind:   "type",
		Name:   trimSpace(name),
		Line:   line,
		Value:  trimSpace(typeExpr),
		Fields: recordFields(typeExpr),
	})
	return consumed
}

func (p *parser) recordBody(i int, rest string) (string, int) {
	_, expr, hasAssign := splitOnce(trimSpace(rest), "=")
	if !hasAssign || !startsWith(trimSpace(expr), "{") || endsWith(trimSpace(rest), "}") {
		return rest, i
	}
	joined := trimSpace(rest)
	last := i
	for j := i + 1; j < len(p.lines); j++ {
		candidate := trimSpace(p.lines[j])
		if candidate == "" {
			break
		}
		joined += " " + candidate
		last = j
		if endsWith(candidate, "}") {
			break
		}
	}
	return joined, last
}

func (p *parser) constDecl(rest string, line int) {
	name, value, ok := splitOnce(rest, "=")
	if !ok {
		p.mod.report(line, 0, "GRM003", "const declaration expects 'Name: Type = value'")
		return
	}
	typeName, _, hasType := splitOnce(name, ":")
	if !hasType || trimSpace(typeName) == "" || trimSpace(value) == "" {
		p.mod.report(line, 0, "GRM003", "const declaration expects 'Name: Type = value'")
		return
	}
	p.mod.Decls = append(p.mod.Decls, Decl{Kind: "const", Name: trimSpace(typeName), Line: line, Value: trimSpace(value)})
}

func (p *parser) enumCase(text string, line int) {
	name, _, _ := splitOnce(text, "=")
	name = trimSpace(name)
	if !isIdentifier(name) {
		p.mod.report(line, 0, "GRM003", "enum case must be an identifier")
		return
	}
	p.mod.Decls[p.enum].Cases = append(p.mod.Decls[p.enum].Cases, name)
}

func (p *parser) featureLevel(i int, text string, line int, feature *Feature, operation **Operation) int {
	keyword, rest := splitKeyword(text)

	if blockKinds[keyword] {
		block, last := p.collectBlock(i, keyword, optionalName(rest))
		feature.Blocks = append(feature.Blocks, block)
		p.continuation = false
		return last
	}
	if keyword == "state" {
		name, value, ok := splitOnce(rest, ":")
		if !ok || trimSpace(name) == "" || trimSpace(value) == "" {
			p.mod.report(line, 0, "GRM003", "state expects 'Name: Type'")
			return i
		}
		feature.States = append(feature.States, Decl{Kind: "state", Name: trimSpace(name), Line: line, Value: trimSpace(value)})
		return i
	}
	if keyword == "operation" {
		op, ok := parseOperation(rest, line)
		if !ok {
			p.mod.report(line, 0, "GRM003", "operation expects 'Name(param: Type) -> Type'")
			return i
		}
		feature.Operations = append(feature.Operations, op)
		*operation = &feature.Operations[len(feature.Operations)-1]
		return i
	}
	if level, body, ok := requirement(text); ok {
		feature.Requirements = append(feature.Requirements, TextLine{Line: line, Text: level + " " + body})
		p.continuation = !stringsHasSentenceEnd(text)
		return i
	}
	if p.continuation {
		p.continuation = !opensSection(text) && !stringsHasSentenceEnd(text)
		return i
	}
	if name, value, ok := splitOnce(text, ":"); ok {
		switch trimSpace(name) {
		case "input":
			setSignature(&feature.HasInput, &feature.Input, p.mod, line, value)
			return i
		case "output":
			setSignature(&feature.HasOutput, &feature.Output, p.mod, line, value)
			return i
		case "returns":
			setSignature(&feature.HasReturns, &feature.Returns, p.mod, line, value)
			return i
		}
		if trimSpace(name) != "" && isIdentifier(trimSpace(name)) && trimSpace(value) != "" {
			p.mod.report(line, 0, "GRM001", "unknown feature section %q", trimSpace(name))
			return i
		}
	}
	feature.Prose = append(feature.Prose, TextLine{Line: line, Text: text})
	return i
}

func (p *parser) operationLevel(i int, text string, line int, operation *Operation) int {
	keyword, rest := splitKeyword(text)
	if blockKinds[keyword] {
		block, last := p.collectBlock(i, keyword, optionalName(rest))
		operation.Blocks = append(operation.Blocks, block)
		return last
	}
	if level, body, ok := requirement(text); ok {
		operation.Requirements = append(operation.Requirements, TextLine{Line: line, Text: level + " " + body})
		return i
	}
	operation.Requirements = append(operation.Requirements, TextLine{Line: line, Text: text})
	return i
}

func setSignature(present *bool, target *string, mod *Module, line int, value string) {
	if *present {
		mod.report(line, 0, "GRM005", "duplicate signature section")
		return
	}
	*present = true
	*target = trimSpace(value)
	if *target == "" {
		mod.report(line, 0, "GRM003", "signature section requires a type")
	}
}

func (p *parser) collectBlock(i int, kind, name string) (Block, int) {
	block := Block{Kind: kind, Name: name, Line: i + 1}
	baseIndent, _ := indentation(p.lines[i])
	last := i
	for j := i + 1; j < len(p.lines); j++ {
		raw := p.lines[j]
		indent, hasTab := indentation(raw)
		if trimSpace(raw) == "" {
			block.Lines = append(block.Lines, "")
			last = j
			continue
		}
		if hasTab {
			p.mod.report(j+1, indent+1, "LEX001", "tab used for indentation")
			last = j
			continue
		}
		if indent <= baseIndent {
			break
		}
		block.Lines = append(block.Lines, raw[baseIndent:])
		last = j
	}
	for len(block.Lines) > 0 && trimSpace(block.Lines[len(block.Lines)-1]) == "" {
		block.Lines = block.Lines[:len(block.Lines)-1]
	}
	return block, last
}

func sortFindings(findings []Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		if findings[i].Column != findings[j].Column {
			return findings[i].Column < findings[j].Column
		}
		return findings[i].Code < findings[j].Code
	})
}
