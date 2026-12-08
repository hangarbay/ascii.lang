---
name: ascii-bootstrap
description: Create a provisional ASCII-lang specification for a legacy or unfamiliar codebase that has no ascii/ directory. Use when reverse-documenting existing behavior before changing it, while clearly separating inferred behavior from verified intent.
---

# ASCII Bootstrap

Existing code shows what happens, not why. Bootstrap produces a reviewable draft that maintainers adopt, not an authoritative specification by fiat.

## Ground first

1. Read `ascii rules` for the checklist. If the tool is unavailable, read `specs/ASCII.md` and `specs/RULES.md`.
2. Build a component inventory before drafting. Enumerate top-level packages/modules and executable entry points, then group them by stable responsibility and dependency boundary. Include cross-cutting and external components (for example UI, CLI, configuration, providers, tools, plugins, hooks, MCP/LSP integrations, server/client, workspace, persistence, background jobs, and build/release infrastructure when behaviorally relevant). Record each component's purpose, owned state, inbound/outbound interactions, persistence and side effects, and representative source/test evidence. Reconcile the inventory against the proposed module tree: every in-scope component must map to a module or be explicitly excluded with a reason. Do not present a partial map as complete.
3. Survey build and test commands, public interfaces, domain types, state ownership, persistence, side effects, error paths, and existing tests. Read relevant code paths deeply instead of sampling the whole repository into prose. Cite the file and line for each inferred requirement and component responsibility.

## Draft the specification

1. Propose a component map from the completed inventory, then choose modules by cohesive domain and stable responsibility boundaries, not by mechanically mirroring source directories or creating one module per package/function. Use `ascii/` unless project conventions say otherwise. Add a project overview module for multi-component systems. Group packages that share lifecycle, state ownership, and contract; split domains when responsibilities, actors, or change/review boundaries are independent or a module becomes difficult to navigate. Prefer a small, legible module tree over many shallow folders. Use nested directories only when they clarify meaningful subdomains (for example `agent/turns.ascii`, `persistence/storage.ascii`, `providers/routing.ascii`), and ensure each module declaration matches its path. The overview architecture must account for every in-scope component and show important connections; each component must map to a module/feature or be explicitly external.
2. Draft in this order: shared types, architecture diagrams, `relationships` with `is-a`, `has-a`, or `composition` labels, then feature contracts, requirements, errors, interaction sequences, control flows, decisions, and at least one example per feature. Do not stop at architecture boxes: inspect each feature for ordered calls, asynchronous work, state transitions, branching, retries, and failure outcomes. Add `sequence` diagrams wherever actor/component ordering or request/response matters, including representative success and meaningful failure paths. Add `flow` diagrams where control branches, converges, loops, or terminates; use a decision only for focused conditional logic. If a diagram would add no clarity or behavior is unknown, state that explicitly rather than inventing it. Keep diagrams focused and avoid duplicating the same interaction across modules.
3. Mark everything inferred. State in your report which requirements are observed directly in code and which are guesses, and cite the file and line behind each one.
4. Record what the code cannot tell you: motivation, tolerances, and unreachable branches belong in an open-questions list.
5. Run `ascii validate` and fix structural and diagram findings. Also perform a manual coverage check: every in-scope inventory component is represented, each feature has its required architecture view, and each meaningful interaction or branch has an appropriate sequence, flow, or decision, or an explicit reason for omission. Passing validation does not establish component completeness or behavioral accuracy. Leave policy warnings visible instead of rewriting behavior to satisfy style.
6. Do not modify the legacy code, and do not label the draft authoritative. Maintainers adopt it in review.

## Report

Return the inventory-to-module mapping (including explicit exclusions), rationale for domain groupings and splits, proposed module tree, drafted files, per-module inferred requirements and component responsibilities with evidence locations, and a diagram coverage summary (architecture, sequences, flows, and intentional omissions). Include open questions and test/validation commands run. State plainly which requirements and component mappings remain unverified.
