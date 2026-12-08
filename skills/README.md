# ASCII-lang LLM skills

Four skills ship with this repository, each in its own directory:

- `ascii-ideate`: design a feature or project in ASCII-lang before code exists.
- `ascii-change`: keep specs and implementation aligned while changing code.
- `ascii-review`: review a pull request against the specs and report gaps, mismatches, and coverage holes.
- `ascii-bootstrap`: draft a provisional spec from a legacy codebase.

## Installing

```sh
ascii skill install
```

Detection uses `~/.claude/skills` for Claude and `crush/skills` below the XDG config home for Crush. The skills are embedded in the binary, so installation needs no checkout and no network. The command upserts, so running it after a binary upgrade refreshes the installed skills.

## Distribution

Keep this repository as the canonical source. Release binaries carry the skills, so distribution is "ship the binary": package managers only need to place the executable, and `ascii skill install` puts the skills where each agent expects them.

Keep platform-specific wrappers thin; the canonical text lives in `skills/*/SKILL.md`.
