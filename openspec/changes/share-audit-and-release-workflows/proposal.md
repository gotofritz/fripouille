# Share the audit and release workflows

## Why

Only miyagi and nutrisho check their Python dependencies for known vulnerabilities every week. fripouille and timbuktu check their Go ones inside their own CI, and podcast-creator does not. A trial run on 26 December 2026 found known vulnerabilities in three repositories that nothing had reported: copier-python-template, yarkie and podcast-creator. The release workflows of fripouille and timbuktu are two copies that differ in one comment. This is the first half of #57.

## What Changes

- The github strand gets three units, each one or two workflow files:
  - `github/audit-python`: runs `make audit` for every Python project of the repository, on pull requests, on `main` and every Monday.
  - `github/audit-go`: the same for every Go module.
  - `github/release-go`: tags a version once CI has passed on `main`, and publishes it.
- A github unit can belong to a language. frip then expects it only in repositories with a component in that language, wherever that component is. `github/settings` and `github/pr-title` stay expected everywhere.
- `mk/go.mk` gets `make audit`, as `mk/python.mk` has it. It runs `govulncheck`, with the rule fripouille and timbuktu have today: a vulnerable dependency the code calls fails, one in Go's standard library only warns.
- fripouille gets the first version of each workflow, for you to adopt, and its CI loses its own `Vulnerability scan` job.

Not part of this: sharing the CI steps, the second half of #57; the coverage badge (#55); requiring the title check (#58); audits for the JavaScript and Rust repositories.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: three more units, and which repositories are expected to have a unit.
- `setup`: units of a language the repository does not have.
- `versions`: the github units are those the strand lists.

## Impact

- `internal/strand/github.go`, and the places `internal/status` and `internal/setup` give it; the user guide and `AGENTS.md`.
- `mk/go.mk` and `mk/go/audit.sh`: a new version of `make/go` to adopt.
- `.github/workflows/` and `infra/main.tf` in fripouille.
- No new kind of write or request.
