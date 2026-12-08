package lint

import "strings"

const indentUnit = 2

func indentation(raw string) (int, bool) {
	spaces := 0
	for _, r := range raw {
		switch r {
		case ' ':
			spaces++
		case '\t':
			return spaces, true
		default:
			return spaces, false
		}
	}
	return spaces, false
}

func trimSpaces(s string) string { return strings.TrimRight(strings.TrimLeft(s, " "), " ") }

func trimSpace(s string) string { return strings.TrimSpace(s) }

func startsWith(s, prefix string) bool { return strings.HasPrefix(s, prefix) }

func endsWith(s, suffix string) bool { return strings.HasSuffix(s, suffix) }

func startsWithAny(s string, prefixes ...string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func splitKeyword(text string) (string, string) {
	trimmed := trimSpace(text)
	if trimmed == "" {
		return "", ""
	}
	if index := strings.IndexAny(trimmed, " \t"); index >= 0 {
		return trimmed[:index], trimSpace(trimmed[index+1:])
	}
	return trimmed, ""
}

func singleToken(rest string) (string, bool) {
	tokens := strings.Fields(rest)
	if len(tokens) != 1 {
		return "", false
	}
	return tokens[0], true
}

func splitOnce(s, sep string) (string, string, bool) {
	index := strings.Index(s, sep)
	if index < 0 {
		return s, "", false
	}
	return s[:index], s[index+len(sep):], true
}

func requirement(text string) (string, string, bool) {
	for _, level := range requirementPrefixes {
		if !startsWith(text, level) {
			continue
		}
		rest := trimSpace(text[len(level):])
		if rest == "" {
			return level, "", true
		}
		if startsWith(text, level+" ") || strings.HasPrefix(text, level+"\t") || len(text) == len(level) {
			return level, rest, true
		}
	}
	return "", "", false
}

func optionalName(rest string) string {
	tokens := strings.Fields(rest)
	if len(tokens) == 0 {
		return ""
	}
	return tokens[0]
}

func countQuotes(text string) int {
	count := 0
	escaped := false
	for _, r := range text {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			count++
		}
	}
	return count
}

func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case i > 0 && (r >= '0' && r <= '9' || r == '-'):
		default:
			return false
		}
	}
	return true
}

func recordFields(typeExpr string) []string {
	var names []string
	for _, field := range strings.Split(typeExpr, ",") {
		name, _, ok := splitOnce(field, ":")
		if !ok {
			continue
		}
		name = trimSpace(strings.TrimLeft(trimSpace(name), "{"))
		if isIdentifier(name) {
			names = append(names, name)
		}
	}
	return names
}

func stringsHasSentenceEnd(text string) bool {
	trimmed := rightTrim(text)
	return endsWith(trimmed, ".")
}

func rightTrim(text string) string {
	trimmed := trimSpace(text)
	return trimmed
}

func opensSection(text string) bool {
	keyword, _ := splitKeyword(text)
	switch keyword {
	case "input", "output", "returns", "state", "operation":
		return true
	}
	_, _, ok := requirement(text)
	return ok
}
