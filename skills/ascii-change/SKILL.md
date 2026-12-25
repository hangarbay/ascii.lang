---
name: ascii-change
description: Change code under an existing ASCII-lang contract. Use when behavior is being added, altered, or removed in a codebase with ascii/ specifications, so the contract lands first and the code follows it.
---

# ASCII Change

Change the contract first, then make code and tests agree with it.

1. Read the affected `ascii/` modules. If a rule is unclear, run `ascii rules` or `ascii spec`.
2. Update the contract before code: types, signatures, requirements, errors, and any diagram that would become wrong. Run `ascii validate`; errors block the change, warnings need fixing or a stated reason.
3. Implement to the contract, not to your reading of the diff. Map each changed requirement to code and to a test, including the boundary or failure case that motivated the change.
4. Run the project's tests.
5. Report the contract change, the code change, the tests covering each changed requirement, and any requirement left uncovered with the reason.
