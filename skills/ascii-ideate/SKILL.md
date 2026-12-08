---
name: ascii-ideate
description: Design a new feature, service, or project in ASCII-lang before writing code. Use when requirements are still being shaped, when comparing design options, or when a feature needs architecture, relationships, examples, and open questions agreed first.
---

# ASCII Ideate

Shape intent before implementation. Produce an ASCII-lang design that a reviewer can accept or reject without reading code.

## Ground first

1. Read the repository's `ascii/` directory and the existing conventions. Run `ascii rules` for the short checklist and `ascii spec` when you need the full language authority. If the tool is unavailable, read `specs/ASCII.md` and `specs/RULES.md` in the ASCII-lang repository.
2. Establish the goal, actors, inputs and outputs, data ownership, external dependencies, target language profile, and explicit non-goals from the user's request and existing specs.
3. Do not invent product decisions. Where behavior is genuinely open, record it as a question instead of choosing silently.

## Draft the spec

1. Choose the module boundary: one file for a single feature; a project overview plus responsibility modules for a multi-component system.
2. Write in this order, because each step constrains the next:
   - domain types, enums, filters, and errors
   - a high-level `architecture` diagram of components, actors, and connections
   - a `relationships` diagram with `is-a`, `has-a`, or `composition` labels, or `relationships none:` with a reason
   - `input` and `output`, then operations with signatures
   - `MUST`, `MUST NOT`, and `SHOULD` requirements, one statement per line
   - one representative success `sequence`, plus a failure path when meaningful
   - `flow`, `decision`, and `logic` blocks where branches or invariants matter
   - at least one concrete `example`, including a boundary or failure case
3. Keep diagrams generated from consistent columns; run `ascii validate` after each editing pass and fix diagram findings immediately.
4. Prefer a short accurate diagram over a decorative one. Never show a component you cannot justify from a requirement.

## Report

Return the proposed module tree, the spec files you created or changed, and a short list of open questions with the decision each one blocks. State explicitly that no code was written and that generated specs are proposals until a reviewer accepts them.
