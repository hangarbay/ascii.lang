---
name: ascii-bootstrap
description: Draft a provisional ASCII-lang contract from legacy or unfamiliar code with no ascii/ directory. Use when documenting existing behavior before changing it, while separating inferred behavior from verified intent.
---

# ASCII Bootstrap

Document what the code does as a reviewable draft. The draft is never authoritative; maintainers adopt it in review.

1. Inventory components and their responsibilities, state, interactions, persistence, side effects, and evidence. Map every in-scope component to a module or exclude it with a reason. Choose modules by cohesive responsibility, not one per package or function.
2. Draft types, architecture and relationship diagrams, feature requirements, sequences and flows where they matter, and at least one example per feature. Cite the file and line behind each inferred requirement. Do not invent behavior for gaps; mark what the code cannot tell you as an open question.
3. Run `ascii validate` and fix structural and diagram findings. Leave policy warnings visible instead of rewriting behavior to satisfy style.
4. Do not modify the legacy code. Report the component mapping, drafted files, inferred requirements with evidence, diagram coverage, and which requirements remain unverified.
