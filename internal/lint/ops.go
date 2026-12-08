package lint

import "strings"

func parseOperation(signature string, line int) (Operation, bool) {
	name, params, ok := splitOnce(signature, "(")
	name = trimSpace(name)
	if !ok || name == "" || !isIdentifier(name) {
		return Operation{}, false
	}
	paramList, result, ok := splitOnce(params, ")")
	if !ok || !startsWith(trimSpace(result), "->") {
		return Operation{}, false
	}
	result = trimSpace(strings.TrimPrefix(trimSpace(result), "->"))
	if result == "" {
		return Operation{}, false
	}
	op := Operation{Name: name, Line: line, Signature: signature, Result: result}
	if paramList != "" {
		for _, part := range strings.Split(paramList, ",") {
			paramName, paramType, ok := splitOnce(part, ":")
			if !ok || trimSpace(paramName) == "" || trimSpace(paramType) == "" {
				return Operation{}, false
			}
			if !isIdentifier(trimSpace(paramName)) {
				return Operation{}, false
			}
			op.Parameters = append(op.Parameters, Parameter{Name: trimSpace(paramName), Type: trimSpace(paramType)})
		}
	}
	return op, true
}

func typeReferences(typeExpr string) []string {
	expr := typeExpr
	if _, after, hasAssign := splitOnce(expr, "="); hasAssign {
		expr = after
	}
	var names []string
	for index, token := range strings.FieldsFunc(expr, func(r rune) bool {
		return r == ',' || r == '<' || r == '>' || r == '(' || r == ')' || r == '[' || r == ']' || r == '?' || r == '-'
	}) {
		if index == 0 {
			token = strings.TrimPrefix(token, "{")
			if _, fieldType, isField := splitOnce(token, ":"); isField && token != "" {
				token = trimSpace(fieldType)
			}
		}
		token = trimSpace(token)
		if token == "" || !isIdentifier(token) || builtinType(token) {
			continue
		}
		names = append(names, token)
	}
	return names
}

func builtinType(name string) bool {
	switch name {
	case "Text", "Integer", "Decimal", "Boolean", "Bytes", "None", "List", "Map", "Set":
		return true
	}
	return false
}

func fields(s string) []string { return strings.Fields(s) }
