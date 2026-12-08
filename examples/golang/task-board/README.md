# Task Board

A semi-complex ASCII-lang example: an in-memory task API with HTTP/JSON handlers, service validation, repository state, filtering, task completion, and deletion.

The authoritative project definition is split by responsibility under `.ascii/`:

- `project.ascii`: system overview, cross-component obligations, and end-to-end sequences.
- `types.ascii`: shared records, filters, errors, and relationship diagram.
- `store.ascii`: repository state, ID allocation, ordering, and lookup behavior.
- `service.ascii`: title/priority validation and domain operations.
- `api.ascii`: HTTP routes, JSON contracts, status codes, and error mapping.

Target profile: Go 1.24, standard library only. Build a runnable HTTP server and tests under this project directory. Read the repository's `ASCII-LANG-SPEC.md` and all `.ascii/*.ascii` files. Treat them as the full source of truth, do not modify specs, and surface contradictions before coding. Verify all HTTP status/body examples, ordering, failed-operation state preservation, and route edge cases. Run `go test ./...`.
