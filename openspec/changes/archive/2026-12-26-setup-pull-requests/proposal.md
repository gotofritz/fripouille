# Open pull requests from frip setup

## Why

`frip update --pr` brings every repository to a new unit version with one question, but only for units a repository already has. Giving repositories a unit they lack still means running `frip setup` in each one, pushing its branch and opening a pull request by hand. The next shared unit, `github/pr-title` (#44), is missing from ten repositories (#52).

## What Changes

- `frip setup <strand> --pr` pushes the branch and opens its pull request on GitHub, instead of making a local branch. Like `frip update --pr`, it starts from the default branch as GitHub has it now, and changes nothing in the local copy.
- `frip setup github --pr` in the root, or with `--all`, covers every repository frip knows, with one question for all of them. A repository that needs you, for a token or a choice, is skipped with the command to run in it.
- The pull request merges by itself when its required checks pass, but only when it just adds shared files. It stays open when there is something for you to look at or finish: a first `Makefile` or `infra/main.tf`, lines to add by hand, files it replaces, or the settings unit, whose merge changes live settings.
- What is left for you to do is listed in the pull request's description.
- Without `--pr`, `frip setup` does what it does today.

`frip setup make --all` is not part of this: make units belong to a component, and almost always need an edit to the `Makefile`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `setup`: The new `--pr` and `--all` flags: where the setup starts from, which repositories it covers, what is asked, what is pushed and opened, and what merges by itself.
- `update`: `frip update --pr` also skips a repository with an open setup pull request.

## Impact

- `internal/setup`, `internal/scan`, `internal/cli/setup.go`. The code that opens and merges pull requests moves out of `internal/update` to a package both commands use.
- No new kind of write: the same new branch, pull request and merge as `frip update --pr`.
- Until #44, `--all` finds nothing to add, because every repository has `github/settings`.
