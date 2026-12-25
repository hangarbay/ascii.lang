# ASCII-lang examples

Each directory is one project, named for the problem rather than a language. The authoritative specification lives in `ascii/`; target implementations live in a language directory beside it.

```text
docs/examples/calculator/
  ascii/calculator.ascii
  go/                # Go implementation and tests
```

- `hello-world/`: smallest function and command-line program.
- `todo-list/`: stateful operations, lifecycle sequence, method trace, error flows, decisions, and state invariants.
- `calculator/`: operation contracts, arithmetic behavior, and division edge cases.
- `task-board/`: a multi-module HTTP task service split into project composition, shared types, repository, service, and API contracts.

Every project keeps its specification and its implementation side by side, so a second target language only adds another directory. Each specification is a contract for behavior that has already been decided; alternatives, tradeoff notes, and open questions live outside `ascii/` or as non-normative `#` comments. Read the local `ascii/` files and the repository `specs/ASCII.md` before implementing; treat the specs as the source of truth, report ambiguities rather than guessing, and add tests covering the normative examples and error rules. Run `go test ./...` inside each `go/` directory.
