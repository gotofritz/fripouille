# Share the agent setup

## Why

Agent setup is where the repositories have drifted most. Of the 15, 11 have an `AGENTS.md`, and it is mostly the same text edited by hand: seven share an identical "Decision Order", the four Python ones have identical "Rules", and the branch rules exist in eight versions. The `tdd` skill has eight versions, and anklipper, which is TypeScript, and timbuktu, which is Go, carry the same one. A rule improved in one repository does not reach the others.

This replaces the first version of this change, written for `frip survey` before frip had units, `adopt`, `setup` and `update`.

## What Changes

- New strand `agents`: `frip status --agents`, `frip setup agents`, `frip adopt agents <unit>`, `frip update`.
- **Rules by layer.** `AGENTS.md` keeps only what is about its own repository, and imports shared files from `.agents/rules/`, as a `Makefile` includes `mk/common.mk`:

  | Layer | File | Which repositories |
  |---|---|---|
  | everywhere | `common.md` | all |
  | a way of working | `tdd.md`, `openspec.md` | all, with the skill of that name |
  | language | `go.md`, `python.md`, `rust.md`, `typescript.md` | those with a component in it |
  | function | `cli.md` | those with a `cli` component |
  | the app | `AGENTS.md` itself | never shared |

- **Skills**, each with its rule and hooks in one unit: `tdd`, `openspec`, `troglodyte` (in place of caveman), `ponytail`, `deai`.
- **One `tdd` for every stack**: a skill with no language in it, and an example file for each language beside it. The hook that asks for a test first becomes one script that knows every language.
- The status line leaves the repositories. It belongs in the developer's home folder.
- frip checks that what it shares is wired in: that `AGENTS.md` imports the rules and `.claude/settings.json` runs the hooks. It writes both files only when there is none.
- fripouille gets the first version of each unit, and its own `AGENTS.md` becomes the first to use them.

Not part of this:

- MCP servers and subagents: no repository has any. Each will be one more row in the table.
- Rules for TypeScript, Rust, Swift, and for Django or other tools: only one or two repositories each, so there is little to share yet.
- Replacing `docs/initial-context.md` and `docs/plans/` with OpenSpec in the repositories that still use them (#82).

## Capabilities

### New Capabilities

- `strand-agents`: the files, the units, which repositories should have them, and what must be wired in.

### Modified Capabilities

- `versions`: the agents units, and links in a unit.

## Impact

- `internal/strand` (a table like that of `github`, and the starters), `internal/gitx` and `internal/scan` (links), `internal/status` and `internal/setup` (function of a component, wiring).
- fripouille: `.agents/`, `.claude/`, `AGENTS.md`, user guide, glossary.
- After the merge: adopt each unit here, then one pull request for each repository, as in the design.
