# ASCII-lang LLM skills

Four skills ship with this repository, each in its own directory:

- `ascii-contract`: write a contract for behavior that has already been decided, without brainstorming or inventing answers to open questions.
- `ascii-change`: keep contracts and implementation aligned while changing code.
- `ascii-review`: review a pull request against the contract and report gaps, mismatches, and coverage holes.
- `ascii-bootstrap`: draft a provisional contract from a legacy codebase, while clearly separating inferred behavior from verified intent.

## Installing

```sh
ascii skill install
```

Detection uses `~/.claude/skills` for Claude and `crush/skills` below the XDG config home for Crush. The skills are embedded in the binary, so installation needs no checkout and no network. The command upserts, so running it after a binary upgrade refreshes the installed skills.

## Distribution

Keep this repository as the canonical source. Release binaries carry the skills, so distribution is "ship the binary": package managers only need to place the executable, and `ascii skill install` puts the skills where each agent expects them.

Keep platform-specific wrappers thin; the canonical text lives in `skills/*/SKILL.md`.
