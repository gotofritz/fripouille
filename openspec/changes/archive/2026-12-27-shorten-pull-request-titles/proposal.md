# Proposal

## Why

The shared rules limit a pull request's title to 72 characters, because a squash merge makes it the commit's subject. Nothing checks the length, and frip breaks the rule itself: its titles name every unit, so pull request 83 here has 229 characters, and miyagi's pull request 29 has 209.

## What Changes

- The commits and pull requests of `frip setup`, `frip update` and `frip adopt` get a subject of at most 72 characters. It names the units, as now, when that fits, and gives their number when it does not: `chore: frip setup agents: add 7 units`. The description still lists them all.
- The shared workflow `github/pr-title` also fails on a title of more than 72 characters, for every pull request except Dependabot's, whose titles nobody here writes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `setup`: the length of the subject
- `update`: the length of the subject
- `adopt`: the length of the subject
- `strand-github`: `pr-title` checks the length

## Impact

- `internal/pulls`, `internal/setup`, `internal/update`, `internal/adopt`
- `.github/workflows/pr-title.yml`, which becomes a new version of `github/pr-title` once adopted, and then reaches the other repositories with `frip update`
- `docs/user-guide.md`, under Shared workflows
- No new dependency: the pinned commitizen has the option
