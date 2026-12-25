# ASCII-lang Language Specification

Version 0.1.0

ASCII-lang is a target-independent contract language for describing settled software behavior that people and coding LLMs can read and write. An ASCII-lang project is the authoritative contract for behavior that has already been decided. It is not a brainstorming or design-exploration format, and it does not record option comparisons or undecided scope. It is not source code in Go, Rust, or another implementation language, and it does not prescribe how a runtime executes a program. Implementations in target languages are derived artifacts that must satisfy this specification.

The language deliberately combines structured declarations, prose, pseudocode, sequence diagrams, method traces, control-flow diagrams, decision trees, and logic expressions. These complementary views make both requirements and the path through a system explicit enough to guide implementation and review without pretending that every useful requirement can be formalized.

Open questions and other non-binding notes stay outside the normative language. Record them in `#` comments, surrounding project notes, or a review report, and keep them out of requirements, invariants, decision branches, and normative examples. A specification never resolves an open question by inventing a behavior.

## 1. Conformance and interpretation

A conforming document follows the syntax and meanings defined here. An implementation conforms to a document when it satisfies all applicable declarations, requirements, invariants, error behavior, and concrete examples, traces, and diagrams. A document may leave behavior underdetermined; implementers must not treat missing information as an implicit requirement. Comments and other non-binding notes are context, not obligations, and do not resolve underdetermination.

Interpretation priority, highest first:

1. Explicit normative requirements in the document, including `MUST`, `MUST NOT`, `SHOULD`, `SHOULD NOT`, and `MAY`.
2. Declared types, signatures, invariants, and error behavior.
3. Examples, traces, and diagrams, which are concrete required cases unless labeled `illustrative`.
4. Algorithms and explanatory prose.

If two requirements conflict, or a requirement cannot be represented in a selected target, report the conflict before choosing an interpretation. Do not silently weaken or discard a requirement. A spec author resolves the conflict by editing the authoritative document.

The reference number for cross-references in this specification is its section number, not its absolute position in a rendered copy.

Keywords `MUST`, `MUST NOT`, `SHOULD`, `SHOULD NOT`, and `MAY` are normative. `SHOULD` departures require a stated reason in implementation notes.

## 2. Files and project organization

An ASCII-lang project SHOULD keep its authoritative specifications under the visible `ascii/` directory. This makes intent discoverable and reviewable as a first-class source rather than hidden tool metadata. The project MAY configure another source directory when required by existing conventions; the language itself does not require a particular filesystem location. UTF-8 text and LF line endings are used. File names end in `.ascii`; names should be stable and use lowercase words separated by hyphens. Directories organize related capabilities, not target-language output. Brainstorming notes, option comparisons, and design exploration live outside `ascii/`; the directory holds only accepted behavior.

```text
project/
  ascii/
    project.ascii
    domain/
      order.ascii
    services/
      group-orders.ascii
      create-order.ascii
  docs/
    examples/
      hello-world/
        ascii/
        go/
  go.mod
  cmd/
    ascii/
  src-go/
  src-rust/
```

Each file contains one module. A module may declare one or more related `feature` declarations. For a single-feature project, one file MAY contain the complete specification. For a multi-component project, specifications SHOULD be split into modules by stable responsibility or domain boundary (for example, shared types, persistence, service rules, and API contracts), with a project-level module describing system architecture and cross-component behavior. Avoid one-file-per-function fragmentation and avoid an oversized project file that duplicates component contracts. Shared concepts belong in a types/domain module; component modules import them with `use`, and the project overview imports the modules it composes. A project overview SHOULD describe component responsibilities and interactions; detailed contracts belong with each component. Definitions and behavior in `ascii/` are authoritative; generated implementations, tests, and language-specific build files are not replacements for the specs. Target code can live in conventional language-specific directories. Keep target-specific choices out of shared specifications unless they are explicitly conditional requirements.

## 3. Lexical conventions

The language is ASCII-only except inside quoted strings and fenced prose/code bodies, where UTF-8 text is permitted. Keywords are lowercase and case-sensitive. Identifiers begin with an ASCII letter or underscore and continue with letters, digits, underscores, or hyphens. Qualified identifiers use `.` between names, such as `orders.Order`.

Indentation is two spaces per nesting level. Tabs are forbidden. Indentation delimits nested declarations and blocks. Blank lines are insignificant. A `#` outside a quoted string starts a line comment; comments are non-normative. Strings use double quotes; `\\`, `\"`, `\n`, and `\t` are the defined escapes. Unrecognized escapes are errors.

The grammar below uses EBNF. `NL` is a line ending; `INDENT` and `DEDENT` are indentation transitions. Text blocks preserve internal line breaks and indentation relative to the block. The grammar is a structural guide; the semantic rules in later sections govern meaning.

```ebnf
document       = { module_item } ;
module_item     = module_decl | use_decl | type_decl | enum_decl | const_decl
                | relationship_decl | feature_decl | text_block ;
module_decl     = "module" identifier NL ;
use_decl        = "use" qualified_name [ "as" identifier ] NL ;
type_decl       = "type" identifier "=" type_expr NL ;
enum_decl       = "enum" identifier NL INDENT enum_case { NL enum_case } DEDENT ;
enum_case       = identifier [ "=" literal ] ;
const_decl      = "const" identifier ":" type_expr "=" expression NL ;
feature_decl    = "feature" identifier NL INDENT { feature_item } DEDENT ;
feature_item    = signature | requirement_decl | state_decl | operation_decl
                | invariant_decl | relationship_decl | algorithm_decl
                | architecture_decl | sequence_decl
                | trace_decl | flow_decl | decision_decl | logic_decl | example_decl | text_block ;
signature       = "input" ":" type_expr NL
                | "output" ":" type_expr NL
                | "returns" ":" type_expr NL ;
requirement_decl= requirement_level requirement_body NL
                | requirement_level requirement_body NL INDENT text_block DEDENT ;
requirement_level = "MUST" | "MUST NOT" | "SHOULD" | "SHOULD NOT" | "MAY" ;
state_decl      = "state" identifier ":" type_expr NL ;
operation_decl  = "operation" identifier "(" [ parameter_list ] ")" "->" type_expr NL
                  INDENT { operation_item } DEDENT ;
operation_item  = requirement_decl | invariant_decl | relationship_decl
                | algorithm_decl | architecture_decl | sequence_decl
                | trace_decl | flow_decl | decision_decl
                | logic_decl | example_decl | text_block ;
invariant_decl  = "invariant" [ identifier ] NL INDENT text_block DEDENT
                | "invariant" [ identifier ] ":" text_block ;
relationship_decl = "relationships" [ identifier ] NL INDENT relationship_diagram DEDENT ;
algorithm_decl   = "algorithm" [ identifier ] NL INDENT pseudocode DEDENT ;
architecture_decl = "architecture" [ identifier ] NL INDENT ascii_art DEDENT ;
sequence_decl     = "sequence" [ identifier ] NL INDENT sequence_diagram DEDENT ;
trace_decl      = "trace" identifier [ "(illustrative)" ] NL INDENT trace_body DEDENT ;
flow_decl       = "flow" [ identifier ] NL INDENT flow_body DEDENT ;
decision_decl   = "decision" [ identifier ] [ "(unordered)" ] NL INDENT decision_body DEDENT ;
logic_decl      = "logic" [ identifier ] NL INDENT logic_body DEDENT ;
example_decl    = "example" [ identifier ] [ "(illustrative)" ] NL INDENT example_body DEDENT ;
parameter_list  = parameter { "," parameter } ;
parameter       = identifier ":" type_expr ;
type_expr       = qualified_name [ "<" type_expr { "," type_expr } ">" ]
                | "(" type_expr { "," type_expr } ")" "->" type_expr
                | "{" identifier ":" type_expr { "," identifier ":" type_expr } "}"
                | "?" type_expr | "[" type_expr "]" ;
qualified_name  = identifier { "." identifier } ;
identifier      = letter { letter | digit | "_" | "-" } ;
```

The grammar's `text_block`, `requirement_body`, `pseudocode`, `ascii_art`, `sequence_diagram`, `trace_body`, `flow_body`, `decision_body`, `logic_body`, `example_body`, `expression`, and `literal` are intentionally open text regions. Their interpretation is constrained by this specification and the normative language in the document. They are not host-language code. Diagram and trace blocks use ASCII text notation defined below; they are not image attachments or target-language source. In `ascii_art`, indentation establishes the block boundary; after removing the common block indentation, all remaining characters and spacing MUST be preserved exactly.

## 4. Modules and names

`module` gives a document's qualified identity. A module name SHOULD correspond to its path below `ascii/`, with `/` represented as `.`. For example, `ascii/domain/order.ascii` SHOULD declare `module domain.order`.

`use` makes declarations from another module available by qualified name or optional alias. A referenced module MUST exist in the project. A project overview MAY import multiple component modules to define their composition; this does not make the imported modules implementation dependencies beyond the explicitly stated interactions. A module MUST NOT depend on itself, directly or through a dependency cycle. Names are unique within a module. Duplicate declarations are errors unless a declaration explicitly says it extends another declaration; version 0.1 defines no implicit extension behavior.

`type`, `enum`, and `const` declare reusable domain concepts. A declaration MUST have a single stable meaning throughout the project. `enum` values are closed: an implementation MUST reject or explicitly handle values outside the declared cases at external boundaries, as specified by the relevant feature.

## 5. Types

Types describe values and boundaries, not representation, memory layout, or a particular programming language. A target mapping MUST preserve the distinctions expressed by the types or report a mismatch.

- `Text` is a sequence of Unicode scalar values.
- `Boolean` is either `true` or `false`.
- `Integer` is a signed whole number with unbounded mathematical range unless constrained.
- `Decimal` is a finite base-10 number; precision and rounding MUST be stated when material.
- `Bytes` is an ordered sequence of octets.
- `List<T>` is an ordered, mutable-or-immutable-at-implementation-choice sequence of `T`; mutation rules are specified separately.
- `Set<T>` contains unique values of `T`; iteration order is unspecified unless stated.
- `Map<K, V>` maps unique keys of type `K` to values of type `V`; iteration order is unspecified unless stated.
- `?T` is an optional value: either absent or present with a value of type `T`. It is not the same as a nullable value unless explicitly defined.
- `[T]` is a list of zero or more `T` values, equivalent to `List<T>`.
- `(A, B, ...) -> R` denotes a callable from the listed inputs to result `R`.
- `None` is the absence of an input or result; it has exactly one value, `None`.
- A declared `type` is an alias or domain type as stated at declaration. It MUST NOT be erased when doing so would violate a documented invariant.
- Record types use `{ field: Type, ... }`; field names are unique and all fields are required unless their type is optional.
- `Operation` declarations have no implicit meaning and use the same type rules as any other declared operation name.

Types may carry constraints in prose or requirements, such as `Integer greater than or equal to 0`. Constraints apply at all stated boundaries. A type name not defined by this section or a project declaration MUST be declared, imported, or explicitly marked as an external concept with its required meaning.

## 6. Features and interfaces

`feature Name` names a capability or behavior that can be implemented and reviewed independently. A feature MUST have an `input` and an `output`, including `None` when it has no input or returns no value. A feature SHOULD have at least one concrete example. Features may contain multiple named operations when these are part of one coherent capability.

`input` and `output` describe the feature's public contract. An `operation` declares a named callable contract and its result type. Parameters are inputs; `-> None` means no returned value. Public behavior MUST be specified through requirements and algorithms or explanatory text, not inferred from a name alone.

## 7. Requirements and behavior

A requirement is a testable statement about permitted inputs, outputs, side effects, ordering, state, errors, performance, or other externally meaningful behavior. Prefer one requirement per statement. Use normative keywords for obligations. A statement without a normative keyword is explanatory and MUST NOT override an explicit normative requirement.

Requirements SHOULD state relevant preconditions, postconditions, bounds, and observable effects. Vague adjectives such as "fast", "secure", "valid", or "reasonable" MUST be replaced with measurable or reviewable criteria when they affect correctness. If a criterion is not yet known, leave the affected behavior out of normative statements and record the open question in a `#` comment or surrounding project notes rather than inventing a value. Do not encode it as a requirement or a normative example.

An `algorithm` block describes behavior in readable pseudocode. Pseudocode is descriptive, not directly executable; it does not inherit syntax or semantics from a programming language. Unless a requirement says otherwise, the algorithm MUST be read consistently with all normative requirements. If the algorithm and a requirement disagree, the requirement takes precedence and the inconsistency MUST be reported.

Natural-language rules are allowed. They SHOULD name the actor or operation, conditions, and observable result. Requirements about concurrency, time, randomness, locale, retries, or external services MUST state the assumptions that affect results.

## 8. Diagrams, traces, flows, decisions, and logic

ASCII-lang includes first-class, readable views of system structure, interaction, and control flow. Use these views to make responsibilities, connections, behavior over time, and branch reasoning visible. They complement requirements and algorithms; they do not replace them. Architecture, sequence, trace, flow, decision, and logic blocks are part of the feature grammar, not merely free-form prose. A diagram or trace in a feature is part of that feature's specification.

### 8.1 High-level architecture diagrams

Each feature MUST contain one `architecture` block near the beginning of the feature. It gives a compact overview of its boundary, major components or actors, responsibilities, and important connections. When the feature models domain entities or nested components, it MUST also contain a `relationships` block that makes inheritance and ownership explicit. A module with shared type declarations but no feature SHOULD place a `relationships` block at module scope to show those type relationships. Use box-drawing characters made from ASCII `+`, `-`, `|`, arrows such as `-->` and `<-->`, and brief labels. The diagram is intentionally free-form monospace art; it does not declare implementation classes, files, or deployment topology unless the text explicitly says so. Components shown MUST correspond to declared actors, state, operations, or external dependencies, or be identified as conceptual roles. Connections SHOULD be labeled with the purpose or data they carry. Keep the overview high-level; detail belongs in sequence, flow, and algorithm blocks.

```text
architecture todo-list
  +-------------------+       +-------------------+
  |      Caller       |       |     TodoList      |
  | add / complete /  |------>| validate and      |
  | remove / list     |       | manage task state |
  +-------------------+       +---------+---------+
                                        |
                                        v
                              +-------------------+
                              |   Task collection |
                              | ordered tasks and  |
                              | next task ID      |
                              +-------------------+
```

An architecture diagram MUST NOT imply undocumented requirements. It SHOULD distinguish owned state from external actors and show important external dependencies. For small pure features, a one-box diagram or a clearly labeled caller-to-feature boundary is sufficient; do not add artificial components merely to fill the diagram.

### 8.2 Relationship diagrams

A `relationships` block is a visual ASCII diagram of domain or component relationships. Use a labeled tree of boxes and connectors. Relationship labels are explicit: `is-a` means subtype or specialization, `has-a` means a reference/association that may exist independently, and `composition` means owned parts whose lifecycle is bounded by the owner. Do not infer inheritance or ownership merely from box nesting. Each edge MUST name its relationship kind; composition SHOULD state multiplicity and lifecycle when relevant. Relationship endpoints MUST be declared types, components, or clearly identified conceptual roles. Relationship diagrams describe structure, not runtime call order; use `sequence` for interactions.

```text
relationships order-domain
  +----------+  is-a     +----------+
  |UrgentTask|---------->|   Task   |
  +----------+           +----+-----+
                              | composition 1..*
                              v
                       +--------------+
                       |  TaskComment |
                       +--------------+

  +----------+  has-a 0..1  +----------+
  |   Task   |-------------->|  Assignee|
  +----------+               +----------+
```

Read an arrow as pointing from the specialized or owning type to the more general or contained/referenced type: `UrgentTask is-a Task`, `Task composition 1..* TaskComment`, and `Task has-a 0..1 Assignee`. A composition edge MUST mean the part is owned by one whole at a time; deleting or ending the whole's lifecycle also ends the part's lifecycle unless an explicit exception is stated. A `has-a` edge alone does not imply ownership, cascade deletion, or shared mutability. A type may have multiple `is-a` parents only when the spec explicitly permits that model and the target profile can represent it; otherwise report incompatibility. Do not use `is-a` for mere field inclusion or code reuse.

For a pure function or feature without meaningful entity/component relationships, write `relationships none: no domain relationships` rather than inventing boxes or edges.

### 8.3 Sequence diagrams

A `sequence` block shows participants as columns and time as top-to-bottom lifelines. It MUST use a visual ASCII diagram, not a list of arrow statements. Declare participant names in a header row, draw a vertical `|` lifeline under each name, and align each message arrow horizontally between the sender and receiver. Messages are ordered from top to bottom. Use `------>` for a call/message, `<------` for a response/return, `---->>` for an asynchronous send, and `<<----` for asynchronous completion. Put a concise operation and relevant data above or below each arrow. Vertical spacing separates events; it does not denote elapsed time. Participants are named roles, not necessarily classes, processes, or network services. An external initiator MAY be identified with `(actor)` after its name. Each participant name MUST be unique and each message endpoint MUST name a declared participant. Sequence blocks are optional; use them where ordering, collaboration, or response/error paths matter. A feature SHOULD show one representative success sequence and, when meaningful, one failure sequence, but need not enumerate every operation if that would repeat the same interaction pattern.

```text
sequence create-order
  +--------+       +-------------+       +-----------+
  | Client |       | OrderService|       | OrderStore|
  +---+----+       +------+------+       +-----+-----+
      |                   |                    |
      | create(request)   |                    |
      |------------------>|                    |
      |                   | save(order)        |
      |                   |------------------->|
      |                   | saved(order_id)    |
      |                   |<-------------------|
      | Created(order_id) |                    |
      |<------------------|                    |
      |                   |                    |
```

For readability, participant box widths SHOULD be at least as wide as their names; all lifelines and message endpoints MUST align consistently within one diagram. Use `note <participant>: <text>` on a separate line adjacent to the relevant message, or annotate the message label itself. An `alt` frame encloses mutually exclusive guarded paths; label each branch with its guard and separate branches with `+----` lines. A `loop` frame encloses repeated messages and MUST state its continuation/exit condition. Frames MUST span every participant column they affect and MUST NOT obscure lifelines or arrow direction. For simple cases, omit frames rather than use unclear ASCII art.

```text
sequence create-task-validation
  +--------+       +-------------+       +-----------+
  | Client |       | TaskService |       | Repository|
  +---+----+       +------+------+       +-----+-----+
      |                   |                    |
      | CreateTask(input) |                    |
      |------------------>|                    |
      |                   |                    |
      |   +---------------+--------------------+---+
      |   | alt: title and priority validation      |
      |   +-----------------------------------------+
      |   | title invalid -> InvalidTitle           |
      |   |-----------------------------------------|
      |   | title valid, priority invalid            |
      |   |              -> InvalidPriority         |
      |   +-----------------------------------------+
      |                   |                    |
      | error             |                    |
      |<------------------|                    |
      |                   |                    |
```

A sequence describes message order, not timing, concurrency guarantees, or transport behavior unless those are explicitly stated. Every request with a response SHOULD show its response arrow. All diagram characters, spaces, and alignment MUST be preserved exactly under the `ascii_art` indentation rule.

### 8.4 Method traces

A `trace name` block is a concrete execution walkthrough. It records initial state or input, each named operation or significant step in order, relevant state changes, and final output or error. Use `call <qualified-name>(...)`, `state <name> = <value>`, `return <value>`, and `raise <ErrorName>` as step prefixes; explanatory text MAY follow a step. Traces SHOULD use named values rather than unexplained abbreviations. A trace is an example and MUST be labeled `(illustrative)` in its header if it is not a required case. A trace cannot override a general requirement. The grammar form is `trace identifier ["(illustrative)"]`; the marker distinguishes explanatory walkthroughs from required concrete traces.

```text
trace retry-after-timeout
  input request = Request(id: 7)
  call orders.create(request)
  state attempt = 1
  call store.save(request) -> Timeout
  state attempt = 2
  call store.save(request) -> Stored(id: 7)
  return Created(id: 7)
```

The trace notation is descriptive, not an executable script. Every state change shown MUST be compatible with declared state and side-effect rules. If a trace introduces behavior not stated elsewhere, it is a normative concrete case unless marked illustrative.

### 8.5 Control-flow diagrams

A `flow` block defines named nodes and directed transitions. `start` identifies the entry node. `end` identifies a terminal node; `return` and `raise` may be used to state terminal outcomes. Each transition MUST have a unique source and destination pair, and conditional transitions MUST state their guard. Every reachable non-terminal node MUST have at least one outgoing transition. Every reachable path MUST terminate, return, raise, or explicitly identify a waiting/looping state. Cycles MUST state a progress or exit condition.

```text
flow authorize-request
  start -> load-user
  load-user -> reject-user : user missing
  load-user -> check-role : user found
  check-role -> reject-role : required role absent
  check-role -> allow : required role present
  reject-user -> end : Unauthorized
  reject-role -> end : Forbidden
  allow -> end : Authorized
```

A flow describes control and outcomes, not concurrency or scheduling. Data required by a guard MUST be available at its source node or declared as input. Labels and guards SHOULD be mutually understandable; overlapping guards MUST have a specified priority or be stated to be nondeterministic.

### 8.6 Decision trees

A `decision` block describes ordered or explicitly unordered condition evaluation. Use `if <condition> -> <outcome>` and `else -> <outcome>` branches. Unless declared `unordered`, branches are evaluated top-to-bottom and the first true condition wins. A decision MUST cover all cases with `else` or explicitly state that unmatched input yields no result. Conditions MUST be boolean and have defined inputs; they MUST NOT have side effects unless explicitly required.

```text
decision shipping-rate
  if destination is unsupported -> reject UnsupportedDestination
  if weight_kg <= 0 -> reject InvalidWeight
  if weight_kg > 30 -> use freight-rate
  else -> use standard-rate
```

`else if` MAY abbreviate a subsequent `if` branch. A decision's outcomes MUST agree with declared errors and operation results. Use a `flow` when the process has named intermediate steps or converging paths; use a decision tree for focused conditional logic.

### 8.7 Logic expressions

A `logic` block states invariants or logical relationships using `AND`, `OR`, `NOT`, `IMPLIES`, `IFF`, `FOR ALL`, and `THERE EXISTS`. Parentheses define grouping. `true` and `false` are boolean constants. Expressions MUST have a stated scope, either in the block label or its first line, and MUST refer only to declared values, states, and predicates. Natural-language predicates MAY be used when their meaning is defined by a requirement or local explanation. Logic is declarative: it asserts a property and does not prescribe evaluation order or implementation technique.

```text
logic order-invariants
  scope: every persisted order
  order.id is unique AND order.total >= 0
  order.status = Shipped IMPLIES order.shipped_at is present
  FOR ALL line IN order.lines: line.quantity > 0
```

Use `logic` for properties that should always hold, not for an ordered procedure. A target implementation MUST preserve the truth of these assertions at their stated scope. If an assertion cannot be evaluated or preserved for a target, report the limitation rather than weakening it.

### 8.8 Cross-view consistency

Requirements define the obligation. Algorithms and diagrams provide complementary explanations of how cases proceed. All views within a feature MUST be mutually consistent. If a diagram is marked `(illustrative)`, it cannot add obligations. If views conflict, report the conflict; the precedence rules in Section 1 apply. Each nontrivial branch in a decision or flow SHOULD correspond to a requirement, example, or explicitly named unresolved question so that it can be tested and reviewed.

## 9. State, invariants, and side effects

`state name: Type` declares information retained across operations. The document MUST specify initialization, ownership, and which operations may change it. `invariant` declares a property that MUST hold whenever its stated scope applies, including before and after each operation if no narrower scope is given.

Implementations MUST NOT introduce externally observable side effects that violate the document. Side effects include mutation of caller-owned inputs, I/O, network calls, persistence, logging of sensitive values, process-wide state changes, and nondeterminism. Required side effects and permitted mutation MUST be explicit. If no mutation or side effect is specified, behavior SHOULD be pure with respect to caller-visible inputs and external systems.

## 10. Errors and partial outcomes

Errors are part of the contract. A feature MUST state expected failure conditions and their observable outcomes, or explicitly state that it has no expected errors. Errors SHOULD have stable names and a description of when they occur. A result may be represented as a declared sum type, an output plus documented errors, or another explicit contract.

Unless stated otherwise, an error MUST NOT be silently converted to success, ignored, or replaced with a materially different error. Partial completion, retries, rollback, idempotency, and cleanup behavior MUST be specified when relevant. Target-language exceptions, error values, and status codes are implementation mechanisms; they MUST preserve the specified outcome, not dictate it.

## 11. Examples

An `example` gives concrete input and expected output, error, or state transition. Each example MUST be consistent with the types and requirements. Examples are normative unless marked `(illustrative)`; illustrative examples clarify intent but do not add requirements. An example MUST identify relevant error or side-effect behavior rather than leave its result ambiguous.

Example body format is readable text. The `=>` token separates a stated input from its expected outcome by convention, not as a general executable expression operator. Examples SHOULD cover ordinary behavior, boundaries, and important failure cases. A suite of examples does not replace general requirements.

## 12. External dependencies and assumptions

External services, libraries, actors, and systems MUST be declared or clearly identified, with the guarantees the feature relies on. An assumption is not a requirement on the implementation unless explicitly phrased as one. If an assumption is false in the actual environment, implementation must report the mismatch rather than silently changing semantics.

A feature that depends on an external interface SHOULD state the relevant request and response shape, failure behavior, timeout expectations, and whether repeated requests are safe. Credentials and secrets MUST be represented as external configuration, never as literal values in a specification.

## 13. Target profiles and translation

The shared specification describes intent without selecting a programming language. To produce an implementation, provide a target profile separately, for example:

```text
language: Go
version: 1.24
framework: standard library
project-path: src/go
```

A target profile selects implementation constraints only; it MUST NOT alter feature behavior. Different target profiles MAY point to different generated directories. The same `ascii/` feature can therefore guide Go, Rust, or another implementation.

Before implementation, the coding agent MUST:

1. Read all referenced modules and relevant project conventions.
2. Identify undefined types, contradictory requirements, ambiguous outcomes, and target-profile mismatches.
3. Ask for or record resolution of any ambiguity that changes behavior. It MUST NOT silently choose among materially different interpretations.
4. Map each normative requirement to implementation logic and tests, preserving error and side-effect behavior.
5. Keep the ASCII-lang source unchanged unless explicitly asked to revise the specification.

An implementation SHOULD identify its source module and feature in its normal project documentation or metadata. Updates to an implementation SHOULD be based on the current specification, not by treating previously generated code as the source of truth. If requirements change, update the spec and regenerate or revise each target implementation, then run each target project's tests.

Translation is not proof of correctness. Reviewers MUST evaluate the implementation and its tests against the source specification. Tests generated from examples are necessary but not sufficient; tests SHOULD also cover general requirements, boundaries, and error behavior.

## 14. Diagnostics and unresolved intent

A conforming authoring or translation workflow SHOULD report diagnostics with the module, feature, and relevant declaration. Diagnostics SHOULD distinguish syntax errors, unresolved names, type mismatches, contradictions, and ambiguity. An unresolved question is not a license to invent behavior. Record it outside the normative language, as a non-normative `#` comment or a limitation in surrounding notes; it MUST NOT be expressed as a requirement, invariant, or normative example. It MUST either be resolved by the author or carried forward as an explicit limitation that blocks claims of conformance for the affected behavior.

## 15. Minimal example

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

  example empty-input
    [] => {}

  example preserves-relative-order
    [A:1, B:2, A:3] => {A: [1, 3], B: [2]}
```

`Order` and `CustomerId` in a real project MUST be declared locally or imported. The notation `A:1` and the map rendering are example conventions whose exact value shape must be defined by those declarations; this sketch demonstrates structure, not a complete domain model.

## 16. Versioning

This document specifies ASCII-lang 0.1.0. A document SHOULD declare its language version using a top-level `ascii-lang 0.1` line when versioned tooling is used. A change is incompatible if it changes the interpretation of existing valid documents or the behavior required of conforming implementations. Incompatible changes require a new major language version. New optional declarations and clarifications that preserve existing meaning may be introduced in a minor version.
