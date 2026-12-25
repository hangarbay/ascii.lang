# ascii.lang

[![Build](https://github.com/hangarbay/ascii.lang/actions/workflows/ci.yml/badge.svg)](https://github.com/hangarbay/ascii.lang/actions/workflows/ci.yml)
[![Release](https://github.com/hangarbay/ascii.lang/actions/workflows/release.yml/badge.svg)](https://github.com/hangarbay/ascii.lang/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/hangarbay/ascii.lang)](https://github.com/hangarbay/ascii.lang/releases/latest)

ASCII-lang is a target-independent contract language for describing settled software behavior to people and coding LLMs. Write the authoritative contract in `ascii/`; use that same contract to guide reviewed implementations in Go, Rust, or other target languages. It is not a brainstorming or design-exploration format: compare options and track tradeoffs outside `ascii/`, and keep open questions in non-normative `#` comments or surrounding project notes. ASCII-lang describes agreed behavior, not executable behavior or a guarantee of correctness.

The language specification, including syntax, types, requirements, examples, high-level ASCII architecture diagrams, relationship diagrams for `is-a`, `has-a`, and composition, visual lifeline sequence diagrams with optional `alt` and `loop` frames, method traces, control-flow diagrams, decision trees, logic expressions, project organization, and translation rules, is in [specs/ASCII.md](specs/ASCII.md).

## Command-line tool

The `ascii` binary validates specifications and serves the language rules, so agents and CI read the same versioned source of truth.

On macOS, install with Homebrew:

```sh
brew tap hangarbay/homebrew.repo https://github.com/hangarbay/homebrew.repo.git
brew install hangarbay/homebrew.repo/ascii
ascii skill install
```

On RPM-based Linux, configure the HangarBay repository and install with Yum or DNF:

```sh
sudo tee /etc/yum.repos.d/hangarbay.repo >/dev/null <<'EOF'
[hangarbay]
name=HangarBay RPM Repository
baseurl=https://hangarbay.github.io/rpm.repo/
enabled=1
gpgcheck=0
EOF
sudo yum install ascii
```

Use `sudo dnf install ascii` on distributions that use DNF, then run `ascii skill install`. Successful tagged releases trigger an immediate repository rebuild; a daily refresh also reconciles published releases. The release workflow requires an `RPM_REPO_GITHUB_TOKEN` Actions secret with workflow dispatch permission for `hangarbay/rpm.repo`.

To build from source instead, run `go build ./cmd/ascii` or `make release`.

```sh
ascii validate              # validate ascii/ recursively
ascii validate --strict     # treat policy warnings as failures
ascii validate --json       # stable JSON report for CI and agents
ascii validate --codes      # list finding codes, layers, and severities

`ascii validate --codes` prints the current rule registry; the versioned codes come from the binary itself. The `ascii` command name shadows the classic `ascii(1)` utility on a few Linux distributions only; prefer Go's `GOPATH/bin` or package-manager paths, which take precedence.
ascii spec                  # full language specification
ascii rules                 # condensed rules checklist
ascii skill install         # upsert skills for every detected agent
```

Exit codes are `0` for a clean run, `1` when findings fail validation, and `2` for usage or I/O errors. Specification files and skill directories are never rewritten by `validate`; `skill install` writes only inside its destination.

## LLM skills

Four skills live in [`skills/`](skills/README.md), one per job:

- `ascii-contract` writes a contract for behavior that has already been decided.
- `ascii-change` updates the contract first, then code and tests follow it.
- `ascii-review` checks a diff against the contract and reports gaps.
- `ascii-bootstrap` drafts a provisional contract from legacy code.

The binary embeds them and installs them for every detected agent with `ascii skill install`. Installed skills are preserved; only the four bundled directories are refreshed.

## Example

```text
module orders

feature GroupOrders
  input: List<Order>
  output: Map<CustomerId, List<Order>>

  MUST preserve the input order of orders within each customer group.
  MUST NOT mutate the input list or any order.
  MUST omit customers that have no orders.

  algorithm
    groups := empty map
    for each order in orders:
      append order to groups[order.customer_id]
    return groups

  relationships none: each Order is grouped by its customer ID; no inheritance or ownership is introduced

  sequence grouping
    +--------+       +-------------+
    | Caller |       | GroupOrders |
    +---+----+       +------+------+
        |                   |
        | group(orders)     |
        |------------------>|
        | grouped-orders    |
        |<------------------|
        |                   |

  decision customer-group
    if customer_id already in groups -> append order to existing group
    else -> create group with this order

  logic group-invariants
    scope: returned map
    every input order occurs exactly once AND group key = order.customer_id

  example empty-input
    [] => {}
```

Keep specs under `ascii/`, split related features into modules, and declare/import every domain type. For each target, give your coding LLM the contract and a separate target profile (language, version, framework, and output path). Have it surface ambiguities before implementation, map requirements to code and tests, and leave `ascii/` unchanged unless you explicitly revise the contract. Review generated code against the contract; generated implementations are proposals, not proof of conformance.
