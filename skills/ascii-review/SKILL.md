---
name: ascii-review
description: Review a diff against existing ASCII-lang contracts. Use when a pull request needs spec gaps, implementation mismatches, or missing coverage reported. Report findings; do not edit the diff.
---

# ASCII Review

Check the diff against the contract and report findings as a reviewer would.

1. Read the `ascii/` specs for touched areas and the complete diff, including tests. Use the project's test command when behavior is unclear.
2. Classify each finding under exactly one heading: **spec gap** (behavior changed, contract absent or stale), **implementation mismatch** (appears to violate a `MUST`), **coverage gap** (no test evidence), or **question** (intent ambiguous). Quote evidence and anchor to file and line.
3. Non-normative `#` comments and `(illustrative)` examples are context, not obligations. Never claim a mismatch from an undocumented expectation; that is a question.
4. Lead with the highest severity. Say plainly when nothing was found and which areas you did not review. Do not edit files or post comments unless asked.
