# ascii-lang

<p align="center">
  <img src="assets/ascii.svg" alt="ascii-lang: contracts for settled software behavior" width="640">
  <br />
  <em>Contracts for behavior you have already decided.</em>
</p>

<p align="center">
  <a href="https://github.com/hangarbay/ascii.lang/releases"><img src="https://img.shields.io/github/v/release/hangarbay/ascii.lang" alt="Latest release"></a>
  <a href="https://github.com/hangarbay/ascii.lang/actions/workflows/ci.yml"><img src="https://github.com/hangarbay/ascii.lang/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/hangarbay/ascii.lang" alt="Go version"></a>
  <a href="https://github.com/hangarbay/homebrew.repo"><img src="https://img.shields.io/badge/homebrew-hangarbay%2Fhomebrew.repo-orange" alt="Homebrew tap"></a>
  <a href="https://hangarbay.github.io/rpm.repo/"><img src="https://img.shields.io/badge/rpm-hangarbay.github.io%2Frpm.repo-blue" alt="RPM repository"></a>
</p>

ASCII-lang is a target-independent contract language for describing settled
software behavior to people and coding LLMs. Write the authoritative contract in
`ascii/`; use that same contract to guide reviewed implementations in Go, Rust,
or other target languages.

ASCII-lang is not a brainstorming or design-exploration format. Compare options
and track tradeoffs outside `ascii/`, and keep open questions in non-normative
`#` comments or surrounding project notes. What lands in `ascii/` is the behavior
the team has accepted.

Full documentation, including the language specification, examples, validation
rules, and agent workflows, lives at [specs/ASCII.md](specs/ASCII.md) and
[docs/examples/](docs/examples/). The static docs site source is in [site/](site/).

## Why ascii-lang

- **One authoritative contract.** Types, requirements, examples, and diagrams
  live in plain `.ascii` files beside the code and review like source.
- **Contract-only by design.** Open questions stay non-normative; requirements
  and examples state what has been decided.
- **Checkable before implementation.** `ascii validate` reports structure,
  names, diagrams, and policy findings without rewriting specs.
- **Target independent.** A separate language profile selects the target while
  the shared contract stays the same.
- **Agent-ready.** Four bundled skills cover contract writing, changes, review,
  and bootstrapping from legacy code.

## Installation

Homebrew (macOS and Linux):

```bash
brew tap hangarbay/homebrew.repo https://github.com/hangarbay/homebrew.repo.git
brew install hangarbay/homebrew.repo/ascii
```

Yum / DNF (Fedora, RHEL, Rocky, AlmaLinux):

```bash
sudo tee /etc/yum.repos.d/hangarbay.repo <<'EOF'
[hangarbay]
name=HangarBay
baseurl=https://hangarbay.github.io/rpm.repo/
enabled=1
gpgcheck=0
EOF
sudo dnf install ascii
```

Go:

```bash
go install github.com/hangarbay/ascii.lang/cmd/ascii@latest
```

From source (Go >= 1.24):

```bash
make release            # tests, then builds dist/ascii-*
```

Then install the agent skills:

```bash
ascii skill install
```

## Quick start

```bash
ascii validate              # validate ascii/ recursively
ascii validate --strict     # treat policy warnings as failures
ascii validate --json       # stable JSON report for CI and agents
ascii validate --codes      # list finding codes, layers, and severities
ascii spec                  # full language specification
ascii rules                 # condensed rules checklist
ascii skill install         # upsert skills for every detected agent
```

`ascii validate --codes` prints the current rule registry; the versioned codes
come from the binary itself. The `ascii` command name shadows the classic
`ascii(1)` utility on a few Linux distributions only; package-manager and
`GOPATH/bin` paths take precedence.

Exit codes are `0` for a clean run, `1` when findings fail validation, and `2`
for usage or I/O errors. Specification files and skill directories are never
rewritten by `validate`; `skill install` writes only inside its destination and
preserves skills it does not bundle.

## Agent skills

Four skills live in [`skills/`](skills/README.md), one per job:

- `ascii-contract` writes a contract for behavior that has already been decided.
- `ascii-change` updates the contract first, then code and tests follow it.
- `ascii-review` checks a diff against the contract and reports gaps.
- `ascii-bootstrap` drafts a provisional contract from legacy code.

The binary embeds them and installs them for every detected agent with
`ascii skill install`.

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

Keep contracts under `ascii/`, split related features into modules, and
declare/import every domain type. For each target, give your coding LLM the
contract and a separate target profile (language, version, framework, and output
path). Have it surface ambiguities before implementation, map requirements to
code and tests, and leave `ascii/` unchanged unless you explicitly revise the
contract. Review generated code against the contract; generated implementations
are proposals, not proof of conformance.
