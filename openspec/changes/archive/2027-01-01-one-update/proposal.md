## Why

A repository that lacks some units and is behind on others needs two commands today, `frip setup --pr` and then `frip update --pr`, with a merge between them. Nobody wants only one of the two. And `frip setup github` does something else under the same name: it makes a workspace, variables and tokens outside the repository, once.

## What Changes

- **BREAKING**: `frip setup` is removed.
- `frip update` also adds what a repository is missing, in the same commit or pull request as the updates. `frip update agents` and `frip update github pr-title` do only that part, and `--component` only one component.
- On a terminal, `frip update` first lists the repositories. Each unit to add has a checkbox, and an unticked one is recorded as not needed. Updates have none: to leave something out of an update, the user names the part to update. `frip setup` had one checkbox for each repository, not for each unit.
- A unit with a conflict is left out and reported, as today, and the rest goes ahead.
- New: `frip provision` links one repository to GitHub and HCP Terraform: the workspace, the Actions variables, the tokens, the settings unit and its first files. `--renew` replaces the tokens. Until then, `frip update` leaves the settings out and names the command.
- New branches are called `frip/update-…` and `frip/provision-…`; there is no `frip/setup-…` any more.

## Capabilities

### New Capabilities
- `provision`: links a repository to GitHub and HCP Terraform, and renews its tokens

### Modified Capabilities
- `update`: adds missing units and first files, takes a strand, a unit or a component, and lets the user choose what is added
- `setup`: removed; its requirements move to `update` and `provision`
- `new`: adds what `frip update` would, and ends with `frip provision`
- `versions`: an unticked row in `frip update` writes `not_needed`
- `adopt`: knows the new branch names
- `strand-agents`, `strand-docs`, `strand-github`, `strand-tooling`: name the new commands; what they say is otherwise the same

## Impact

- `internal/setup` splits: planning files goes under `internal/update`, and the workspace, variables and tokens to a new `internal/provision`. `internal/newrepo` uses the first.
- `.agents/rules/common.md` names `frip setup make --pr`. It is a shared file, so after the merge it is adopted and reaches every repository with the next `frip update --pr`.
- The user guide, the glossary and `AGENTS.md`.
- It builds on #115, which has to be merged first. Pull requests open from a `frip/setup-…` branch should be merged or closed before the new version is used.
