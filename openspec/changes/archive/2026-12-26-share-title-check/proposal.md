# Share the pull request title check

## Why

Five repositories check that a pull request's title is a Conventional Commit, with five different workflows, and ten do not check at all. The title becomes the commit on `main`, and releases and changelogs are worked out from it. frip compares these workflows but cannot share them, because the github strand has one unit, the settings (#44).

## What Changes

- The github strand gets a second unit, `github/pr-title`: the workflow `.github/workflows/pr-title.yml`. Every repository is expected to have it, unless its `.fripouille.yml` says it is not needed. Adopting, updating and reporting it work as for the settings.
- `frip setup` takes an optional unit: `frip setup github pr-title --pr`. It then does only that unit, so sharing a workflow needs no HCP Terraform login, no tokens and no public repository.
- `frip setup github` sets up each unit on its own terms. A repository that does without the settings can still get the title check, and a unit the store lacks is a note instead of a refusal.
- `frip setup github --pr` in the root shows a list of all the repositories with checkboxes, so that you choose which get a pull request without editing files in each. In the list you can also mark a repository as not needed, and frip records that in a pull request there (#60). `--all` skips the list, and still leaves out what `not_needed` names.
- **BREAKING**: for the github strand, `frip setup` replaces a unit's files that are there but not recorded, instead of leaving them alone. It names them in the question, and the pull request stays open for you. This is how the five existing copies become the shared one.
- fripouille gets the first version of the workflow, for you to adopt.

Not part of this: requiring the check on `main` everywhere (#58), and the CI, audit and release workflows (#57), which follow the same pattern.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: the strand has two units, and either can be missing.
- `setup`: the optional unit, setting up units one by one, choosing the repositories from a list, and replacing files that are not recorded.
- `versions`: the github units, how their content is stored, and who writes `not_needed`.
- `adopt`: adopting any github unit.

## Impact

- `internal/strand`, `internal/setup`, `internal/cli/setup.go`, the user guide and `AGENTS.md`.
- `.github/workflows/pr-title.yml` in fripouille, a new check on its pull requests.
- No new kind of write or request.
