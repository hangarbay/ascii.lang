package lint

import (
	"os"
	"path/filepath"
	"strings"
)

func Lint(paths []string) ([]Finding, error) {
	files, err := Discover(paths)
	if err != nil {
		return nil, err
	}
	modules := make([]*Module, 0, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		modules = append(modules, ParseModule(file, data))
	}
	findings := make([]Finding, 0, 16)
	for _, module := range modules {
		findings = append(findings, module.Findings...)
	}
	findings = append(findings, checkSemantics(modules)...)
	for _, module := range modules {
		findings = append(findings, checkDiagrams(module)...)
		findings = append(findings, checkPolicy(module)...)
	}
	sortFindings(findings)
	return findings, nil
}

type moduleIndex map[string]*Module

func indexModules(modules []*Module) moduleIndex {
	index := make(moduleIndex, len(modules))
	for _, module := range modules {
		if module.Name != "" {
			index[module.Name] = module
		}
	}
	return index
}

func checkSemantics(modules []*Module) []Finding {
	index := indexModules(modules)
	var findings []Finding
	for _, module := range modules {
		findings = append(findings, duplicateNames(module)...)
		findings = append(findings, resolveUses(module, index)...)
		findings = append(findings, featureContracts(module)...)
		findings = append(findings, declaredTypes(module, index)...)
	}
	return append(findings, useCycles(modules, index)...)
}

func duplicateNames(module *Module) []Finding {
	var findings []Finding
	seen := map[string]int{}
	report := func(kind, name string, line int) {
		key := kind + ":" + name
		if first, ok := seen[key]; ok {
			findings = append(findings, newFinding("SEM001", module.Path, line, 0,
				"duplicate %s %q, first declared on line %d", kind, name, first))
			return
		}
		seen[key] = line
	}
	for _, decl := range module.Decls {
		report(decl.Kind, decl.Name, decl.Line)
	}
	for _, feature := range module.Features {
		report("feature", feature.Name, feature.Line)
		operations := map[string]int{}
		for _, operation := range feature.Operations {
			if first, ok := operations[operation.Name]; ok {
				findings = append(findings, newFinding("SEM001", module.Path, operation.Line, 0,
					"duplicate operation %q in feature %q, first declared on line %d", operation.Name, feature.Name, first))
				continue
			}
			operations[operation.Name] = operation.Line
		}
	}
	return findings
}

func resolveUses(module *Module, index moduleIndex) []Finding {
	var findings []Finding
	for _, use := range module.Uses {
		if use.Name == module.Name {
			findings = append(findings, newFinding("SEM003", module.Path, use.Line, 0,
				"module %q cannot use itself", use.Name))
			continue
		}
		if _, ok := index[use.Name]; !ok {
			findings = append(findings, newFinding("SEM002", module.Path, use.Line, 0,
				"use target %q is not declared by any specification in this run", use.Name))
		}
	}
	return findings
}

func useCycles(modules []*Module, index moduleIndex) []Finding {
	var findings []Finding
	reported := map[string]bool{}
	state := map[string]int{}

	var visit func(name string, stack []string)
	visit = func(name string, stack []string) {
		if state[name] == 1 {
			cycle := append(append([]string{}, stack...), name)
			start := 0
			for i, entry := range cycle {
				if entry == name {
					start = i
					break
				}
			}
			key := strings.Join(cycle[start:], "->")
			if !reported[key] && len(cycle[start:]) > 1 {
				reported[key] = true
				module := index[name]
				line := 0
				if module != nil {
					line = module.Line
				}
				findings = append(findings, newFinding("SEM003", modulePath(index, name), line, 0,
					"use cycle: %s", strings.Join(cycle[start:], " -> ")))
			}
			return
		}
		if state[name] == 2 {
			return
		}
		module, ok := index[name]
		if !ok {
			return
		}
		state[name] = 1
		for _, use := range module.Uses {
			visit(use.Name, append(stack, name))
		}
		state[name] = 2
	}
	for name := range index {
		visit(name, nil)
	}
	return findings
}

func modulePath(index moduleIndex, name string) string {
	if module, ok := index[name]; ok {
		return module.Path
	}
	return name
}

func featureContracts(module *Module) []Finding {
	var findings []Finding
	for _, feature := range module.Features {
		if !feature.HasInput {
			findings = append(findings, newFinding("SEM004", module.Path, feature.Line, 0,
				"feature %q is missing an input section", feature.Name))
		}
		if !feature.HasOutput {
			findings = append(findings, newFinding("SEM004", module.Path, feature.Line, 0,
				"feature %q is missing an output section", feature.Name))
		}
		if !hasBehavior(feature) {
			findings = append(findings, newFinding("SEM005", module.Path, feature.Line, 0,
				"feature %q declares no requirements, operations, or algorithm", feature.Name))
		}
	}
	return findings
}

func hasBehavior(feature Feature) bool {
	if len(feature.Requirements) > 0 || len(feature.Operations) > 0 {
		return true
	}
	return feature.HasBlock("algorithm")
}

func declaredTypes(module *Module, index moduleIndex) []Finding {
	allowed := map[string]bool{}
	for name := range index {
		for _, decl := range index[name].Decls {
			allowed[decl.Name] = true
		}
	}
	var findings []Finding
	check := func(typeExpr string, line int, context string) {
		for _, name := range typeReferences(typeExpr) {
			if allowed[name] {
				continue
			}
			findings = append(findings, newFinding("SEM006", module.Path, line, 0,
				"%s references undeclared type %q", context, name))
		}
	}
	for _, decl := range module.Decls {
		if decl.Kind == "type" {
			check(decl.Value, decl.Line, "type "+decl.Name)
		}
	}
	for _, feature := range module.Features {
		if feature.HasInput {
			check(feature.Input, feature.Line, "feature "+feature.Name+" input")
		}
		if feature.HasOutput {
			check(feature.Output, feature.Line, "feature "+feature.Name+" output")
		}
		if feature.HasReturns {
			check(feature.Returns, feature.Line, "feature "+feature.Name+" returns")
		}
		for _, state := range feature.States {
			check(state.Value, state.Line, "state "+state.Name)
		}
		for _, operation := range feature.Operations {
			for _, parameter := range operation.Parameters {
				check(parameter.Type, operation.Line, "operation "+operation.Name+" parameter "+parameter.Name)
			}
			check(operation.Result, operation.Line, "operation "+operation.Name+" result")
		}
	}
	return findings
}

func checkPolicy(module *Module) []Finding {
	var findings []Finding
	findings = append(findings, modulePathPolicy(module)...)
	for _, feature := range module.Features {
		if !feature.HasBlock("architecture") {
			findings = append(findings, newFinding("STY001", module.Path, feature.Line, 0,
				"feature %q has no architecture block", feature.Name))
		}
		if len(module.Decls) > 0 && !feature.HasBlock("relationships") {
			findings = append(findings, newFinding("STY002", module.Path, feature.Line, 0,
				"feature %q models domain declarations but has no relationships block", feature.Name))
		}
		if !feature.HasBlock("example") {
			findings = append(findings, newFinding("STY003", module.Path, feature.Line, 0,
				"feature %q has no example block", feature.Name))
		}
		findings = append(findings, requirementStyle(module, feature)...)
	}
	return findings
}

func modulePathPolicy(module *Module) []Finding {
	if module.Name == "" {
		return nil
	}
	normalized := strings.ReplaceAll(module.Path, "\\", "/")
	index := strings.LastIndex(normalized, "/ascii/")
	if index < 0 {
		return nil
	}
	relative := normalized[index+len("/ascii/"):]
	directory := filepath.Dir(relative)
	if directory == "." {
		return nil
	}
	expected := strings.ReplaceAll(directory, "/", ".") + "." + strings.TrimSuffix(filepath.Base(relative), ".ascii")
	if module.Name == expected {
		return nil
	}
	return []Finding{newFinding("STY004", module.Path, module.Line, 0,
		"module %q does not match its path, expected %q", module.Name, expected)}
}

func requirementStyle(module *Module, feature Feature) []Finding {
	var findings []Finding
	for _, line := range append(append([]TextLine{}, feature.Requirements...), feature.Prose...) {
		if countRequirements(line.Text) > 1 {
			findings = append(findings, newFinding("STY006", module.Path, line.Line, 0,
				"more than one requirement statement on one line"))
		}
	}
	for _, line := range feature.Prose {
		lower := strings.ToLower(line.Text)
		if strings.Contains(lower, " must ") || strings.Contains(lower, " should ") {
			findings = append(findings, newFinding("STY005", module.Path, line.Line, 0,
				"requirement-like text does not start with a normative keyword"))
		}
	}
	return findings
}

func countRequirements(text string) int {
	count := 0
	for _, statement := range strings.Split(text, ". ") {
		if _, _, ok := requirement(trimSpace(statement)); ok {
			count++
		}
	}
	return count
}
