# Share the audit and release workflows

## Why

Only miyagi and nutrisho check their Python dependencies for known vulnerabilities every week. fripouille and timbuktu check their Go ones inside their own CI, and podcast-creator does not. Nothing checks the JavaScript ones at all, in anklipper, nutrisho's extension, yarkie's `ui` and the blog. A trial run on 26 December 2026 found vulnerabilities in five repositories that nothing had reported: 128 in anklipper, 14 in nutrisho's extension, and some in copier-python-template, yarkie and podcast-creator. The release workflows of fripouille and timbuktu are two copies that differ in one comment. This is the first half of #57.

## What Changes

- The github strand gets four units, each one or two workflow files:
  - `github/audit-python`: runs `make audit` for every Python project of the repository, on pull requests, on `main` and every Monday.
  - `github/audit-go`: the same for every Go module.
  - `github/audit-javascript`: the same for every JavaScript or TypeScript project that uses pnpm.
  - `github/release-go`: tags a version once CI has passed on `main`, and publishes it.
- A github unit can belong to one or more languages. frip then expects it only in repositories with a component in one of them, wherever that component is. `github/settings` and `github/pr-title` stay expected everywhere.
- `mk/go.mk` gets `make audit`, as `mk/python.mk` has it. It runs `govulncheck`, with the rule fripouille and timbuktu have today: a vulnerable dependency the code calls fails, one in Go's standard library only warns.
- A shared include for TypeScript, `make/typescript`: `setup`, `fmt`, `lint`, `lint-fix`, `typecheck`, `test`, `audit` and `qa`. anklipper and nutrisho's extension have these targets today as two copies that are nearly the same. frip already knows an include by that name, so this needs no code.
- Each unit starts in a repository that uses it: the Go ones in fripouille, `audit-python` in miyagi, `audit-javascript` and `make/typescript` in anklipper. fripouille's CI loses its own `Vulnerability scan` job.

Not part of this: sharing the CI steps, the second half of #57; the coverage badge (#55); requiring the title check (#58); an audit for Rust; projects that use npm or yarn, as there are none.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: four more units, and which repositories are expected to have a unit.
- `setup`: units of a language the repository does not have.
- `versions`: the github units are those the strand lists.

## Impact

- `internal/strand/github.go`, and the places `internal/status` and `internal/setup` give it; the user guide and `AGENTS.md`.
- `mk/go.mk` and `mk/go/audit.sh`: a new version of `make/go` to adopt.
- `.github/workflows/` and `infra/main.tf` in fripouille.
- A pull request in anklipper and one in miyagi, for the units that start there.
- No new kind of write or request.
