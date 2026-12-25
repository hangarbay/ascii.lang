# ASCII-lang Rules

A condensed normative checklist for authoring and reviewing ASCII-lang specifications. This is the short form of `specs/ASCII.md`; it MUST remain a strict subset with no new obligations. When this checklist and the full specification disagree, the specification wins.

## 1. Sources and intent

1. Keep authoritative specs under `ascii/`, one module per file, named with lowercase words.
2. Treat `ascii/` as first-class reviewable source. Generated code is derived, never authoritative.
3. Record what the software should do, not how a target language happens to do it.
4. Write contracts for behavior that has been decided; keep options, tradeoffs, and brainstorming outside `ascii/`.
5. Mark inferred or unverified behavior as such. Never present an inference as intent.

## 2. Structure

6. Declare `module` once per file, and make the name match the path below `ascii/`.
7. Declare every external module with `use`; no self-reference and no cycles.
8. Declare shared types, enums, and constants in a shared module rather than repeating them.
9. Split multi-component systems by responsibility, with one project overview module.
10. A feature MUST declare `input` and `output`, using `None` when absent.
11. Each feature MUST declare behavior through requirements, algorithms, or operations.
12. Each operation MUST declare a parameter list and a result type.

## 3. Requirements

13. Use `MUST`, `MUST NOT`, `SHOULD`, `SHOULD NOT`, or `MAY` for obligations.
14. State one requirement per line and make it checkable.
15. Name preconditions, postconditions, bounds, and observable effects.
16. Replace vague adjectives with measurable criteria, or record the unknown as a non-binding open question.
17. Keep open questions and other non-binding notes in `#` comments or project notes; never encode them as requirements, invariants, decision branches, or normative examples.
18. State expected failures and their outcomes, or state that none are expected.
19. Declare side effects, mutation, persistence, and nondeterminism explicitly.
20. State assumptions about concurrency, time, locale, retries, or external systems.
21. Report target mismatches, such as unbounded integers mapped to bounded ones.

## 4. Diagrams

22. Each feature MUST contain an `architecture` block near its start.
23. Features that model domain entities MUST contain a `relationships` block; otherwise write `relationships none:` with a reason.
24. Label every relationship edge `is-a`, `has-a`, or `composition`; state multiplicity and lifecycle where relevant.
25. Use `sequence` diagrams with participant lifelines for ordering and response paths.
26. Keep every lifeline column present on every message row, and land arrows on lifelines.
27. Make every flow path terminate, return, raise, or state a waiting condition.
28. Give every decision a fallback branch with `else`.
29. Preserve diagram characters and alignment exactly; diagrams are normative.
30. Prefer a short diagram that matches the text over a decorative one that does not.

## 5. Examples and traces

31. Include at least one concrete example per feature.
32. Keep examples consistent with declared types and requirements.
33. Mark explanatory, non-required examples and traces `(illustrative)`.
34. Cover boundaries and failure cases, not only the happy path.

## 6. Implementation handoff

35. Read the whole affected module set before implementing.
36. Resolve or escalate ambiguities instead of inventing behavior.
37. Map each normative requirement to code and to a test.
38. Leave `ascii/` unchanged unless the task includes revising the contract.
39. Do not claim conformance because tests pass; review the code against the spec.
