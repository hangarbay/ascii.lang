# ascii.lang

ASCII-lang is a target-independent language for describing software behavior to people and coding LLMs. Write the authoritative project definition in `.ascii/`; use that same definition to guide reviewed implementations in Go, Rust, or other target languages. ASCII-lang describes intent, not executable behavior or a guarantee of correctness.

The language specification, including syntax, types, requirements, examples, high-level ASCII architecture diagrams, relationship diagrams for `is-a`, `has-a`, and composition, visual lifeline sequence diagrams with optional `alt` and `loop` frames, method traces, control-flow diagrams, decision trees, logic expressions, project organization, and translation rules, is in [ASCII-LANG-SPEC.md](ASCII-LANG-SPEC.md).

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

Keep specs under `.ascii/`, split related features into modules, and declare/import every domain type. For each target, give your coding LLM the spec and a separate target profile (language, version, framework, and output path). Have it surface ambiguities before implementation, map requirements to code and tests, and leave `.ascii/` unchanged unless you explicitly revise the source of intent. Review generated code against the spec; generated implementations are proposals, not proof of conformance.
