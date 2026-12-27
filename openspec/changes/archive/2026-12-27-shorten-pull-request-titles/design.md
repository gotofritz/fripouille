# Design

## Context

`setup`, `update` and `adopt` each build one text, which is the commit's message and the pull request's title. `discover --pr` has a fixed title of 44 characters. `pr-title.yml` runs `cz check --message`, which has no length limit unless it is given one.

## Goals / Non-Goals

**Goals:**
- One rule for the length, in one place in the code.

**Non-Goals:**
- Commits in the store, which are never a pull request.
- The titles of pull requests that are merged already.
- A length limit in the `commit-msg` hooks: a squash merge drops those commits.

## Decisions

**Name the units when they fit, else count them.** Most pull requests are about one or two units, and a title that names them is the more useful one. Always counting would be simpler, but `chore: frip update 1 unit` says less than `chore: frip update make/go to v4`. Cutting the list short (`make/common and 6 more`) puts one unit forward for no reason.

**One function in `internal/pulls`** takes the long and the short text and returns the long one when it has at most 72 characters. All three packages use `pulls` already. The short texts are:

| Command | Short text |
|---|---|
| `setup` | `chore: frip setup agents: add 7 units` |
| `setup`, starters only | `chore: frip setup github: add 2 files` |
| `setup`, not needed | `chore: frip setup agents: do without 7 units` |
| `update` | `chore: frip update 9 units` |
| `adopt` | `chore: frip adopt 12 units` |

They leave out the component, which the description names.

**`cz check --message-length-limit 72`.** It is in the pinned version, so there is no script to write. It accepts 72 characters and refuses 73.

**No limit for Dependabot**, by the pull request's author (`dependabot[bot]`), not by who caused the run, so an edit by someone else does not bring the limit back. The format is still checked. The limit is then `0`, which commitizen reads as none.

## Risks / Trade-offs

- [The number that GitHub adds on merging, ` (#83)`, makes the commit on `main` longer than 72] → Accepted. The rule is about the title, which is what someone writes.
- [An older frip opens a pull request with a long title in a repository that has the new workflow] → Its check fails, and editing the title fixes it. Installing the new frip before updating the workflow avoids it.
- [A pull request that is open when the workflow arrives fails on a long title] → Edit the title. The check runs again by itself.

## Migration Plan

1. Merge, and install the new frip.
2. `frip adopt github pr-title --pr` here.
3. `frip update --pr` for the other repositories.
