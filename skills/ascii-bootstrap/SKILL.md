---
name: ascii-bootstrap
description: Create a provisional ASCII-lang specification for a legacy or unfamiliar codebase that has no ascii/ directory. Use when reverse-documenting existing behavior before changing it, while clearly separating inferred behavior from verified intent.
---

# ASCII Bootstrap

Existing code shows what happens, not why. Bootstrap produces a reviewable draft that maintainers adopt, not an authoritative specification by fiat.

## Ground first

1. Read `ascii rules` for the checklist. If the tool is unavailable, read `specs/ASCII.md` and `specs/RULES.md`.
2. Survey the project: build and test commands, entry points, packages, public interfaces, domain types, state ownership, persistence, side effects, error paths, and existing tests.
3. Read relevant code paths deeply instead of sampling the whole repository into prose. Cite the file and line each inferred requirement came from.

## Draft the specification

1. Propose a component map first, then choose modules by stable responsibility or domain boundary. Use `ascii/` unless project conventions say otherwise. Add a project overview module for multi-component systems.
2. Draft in this order: shared types, then a high-level `architecture` diagram, then `relationships` with `is-a`, `has-a`, or `composition` labels, then feature contracts, requirements, errors, sequences, flows, decisions, and at least one example per feature.
3. Mark everything inferred. State in your report which requirements are observed directly in code and which are guesses, and cite the file and line behind each one.
4. Record what the code cannot tell you: motivation, tolerances, and unreachable branches belong in an open-questions list.
5. Run `ascii validate` and fix structural and diagram findings. Leave policy warnings visible instead of rewriting behavior to satisfy style.
6. Do not modify the legacy code, and do not label the draft authoritative. Maintainers adopt it in review.

## Report

Return the proposed module tree, the drafted files, a per-module list of inferred requirements with evidence locations, the open questions, and the test commands you ran. State plainly which requirements remain unverified.
