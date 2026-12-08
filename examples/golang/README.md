# Go examples from ASCII-lang

Each directory is a standalone Go project. Its `.ascii/` directory contains the authoritative requirements and high-level ASCII architecture and relationship diagrams for `is-a`, `has-a`, and composition; relevant interaction-heavy examples include visual sequence diagrams with participant lifelines and horizontal message arrows. Go code is a separate implementation to review against those specs.

- `hello-world/`: smallest function and command-line program.
- `todo-list/`: stateful operations, lifecycle sequence, method trace, error flows, decisions, and state invariants.
- `calculator/`: operation contracts, arithmetic behavior, and division edge cases.
- `task-board/`: a multi-module HTTP task service split into project composition, shared types, repository, service, and API contracts.

Implementation task profile: Go 1.24, standard library only. Keep each example's Go code and tests inside its project directory. Read the complete local `.ascii/` spec and the repository `ASCII-LANG-SPEC.md` first. Report ambiguities before implementation; do not modify the ASCII-lang files. Implement the declared operations, document a runnable entry point, and add tests covering every normative example and important edge/error rules. Run `go test ./...` in each project. The multi-component project demonstrates splitting specs by responsibility instead of keeping all contracts in one large file.
