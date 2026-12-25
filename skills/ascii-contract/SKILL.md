---
name: ascii-contract
description: Write an ASCII-lang contract for behavior that has already been decided. Use when accepted behavior must be made precise before implementation. Not for brainstorming, comparing options, or choosing scope.
---

# ASCII Contract

Write accepted behavior as an ASCII-lang contract under `ascii/`.

## Gate

If options, tradeoffs, or scope are still open, stop and return the open questions with the decision each blocks. Do not draft a contract from an undecided design and do not invent answers.

## Draft

1. Read the repository's `ascii/` directory and any existing conventions. Run `ascii rules` for the checklist, or `ascii spec` when a rule is unclear.
2. Record decided behavior in this order: types, enums, and errors; architecture and relationships; `input`/`output` and operation signatures; `MUST`/`MUST NOT`/`SHOULD` requirements; one representative success sequence, plus a failure sequence when meaningful; flow, decision, and logic blocks where they matter; and one concrete example.
3. Keep non-binding context and unresolved questions in `#` comments or the report. Do not encode guesses as requirements, invariants, or normative examples.
4. Run `ascii validate` and fix findings. Prefer short, accurate diagrams over decorative ones.
5. Report the module tree, the accepted decisions encoded, open questions with the decision each blocks, and that the contract is a proposal until a reviewer accepts it.
