---
name: ascii-change
description: Keep ASCII-lang specs and implementation aligned while changing code. Use when adding, altering, or removing behavior in a codebase that already has ascii/ specifications, so the spec change lands first and the code follows it.
---

# ASCII Change

Change intent before changing code, then make the implementation and tests agree with the updated specification.

## Ground first

1. Read `ascii/` for the affected area, then run `ascii rules` for the checklist. Use `ascii spec` for the full language authority when a rule is unclear.
2. Find the affected modules and features. If the change touches behavior that no spec covers, say so before editing code; that gap is a decision, not a formality.
3. Do not reverse-engineer motivation from existing code. If the intent behind current behavior is unclear, ask or record it as unresolved.

## Work the change

1. Update the authoritative spec first: types, signatures, requirements, errors, and the diagrams that would otherwise become wrong. A diagram that no longer matches the text is a defect.
2. Run `ascii validate` and resolve findings. Errors block the change; warnings are policy calls you should either fix or explain.
3. Implement to the spec, not to your reading of the diff. Map each changed requirement to code and to a test.
4. Add or update examples and tests for the new behavior, including the boundary or failure case that motivated the change.
5. Run the project's test command, plus `go test -race` for concurrent code.

## Report

State the spec changes, the implementation changes, the tests that cover each changed requirement, and any requirement left uncovered with the reason. Never claim the code conforms because tests pass; conformance means the code satisfies the specification.
