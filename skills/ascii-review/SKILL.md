---
name: ascii-review
description: Review a coworker's pull request against ASCII-lang specifications. Use when a diff needs to be checked for spec gaps, implementation mismatches, and missing test coverage, and when review comments should be drafted rather than applied.
---

# ASCII Review

Review intent against the diff, and report findings as a reviewer would. This skill does not edit the pull request.

## Ground first

1. Read the current `ascii/` specs for the touched areas, then run `ascii rules` for the checklist.
2. Read the complete relevant diff, including tests and generated code. Use the project's test command to see what the change actually does when behavior is unclear.
3. Treat the specification as the source of intent. Code that behaves differently from an explicit requirement is a mismatch, not a redesign.

## Classify findings

Report every actionable item under exactly one heading:

- **Spec gap** — behavior changed but the authoritative spec is absent or stale.
- **Implementation mismatch** — the diff appears to violate an explicit MUST.
- **Coverage gap** — a requirement has no test evidence.
- **Question** — intent is ambiguous and the author must decide.

Anchor each item to a changed file and line where possible, and quote the evidence. Never claim a mismatch from an undocumented expectation; that is a question.

## Review checklist

- Are contract changes reflected in types, signatures, and errors?
- Do architecture, relationship, sequence, flow, decision, and logic diagrams still match the text?
- Are failure paths, side effects, ordering, and state preservation specified and tested?
- Are external dependencies, numeric bounds, and target-language limits stated?
- Does the diff add behavior with no example or test?

## Report

Lead with the highest-severity findings. Say plainly when nothing was found and which areas you did not review. Do not edit files, rewrite specs, or post comments unless the user asks; when asked, draft concise comments tied to specific lines.
