# Proposal

## Why

The point of frip is to take the Makefiles from today's mix to a managed
set. Units are single targets today, and that does not get there (issue
#13):

- **A target alone is not complete.** fripouille's `test` runs
  `go test -count=1 $(ARGS)`, and `ARGS ?= ./...` sits outside the target.
  Placed in timbuktu's Makefile, it fails with "no Go files".
- **Most shared targets are not units.** 17 targets are identical in
  fripouille and timbuktu (`fmt`, `vet`, `coverage`, `release-patch`, ...),
  but only the required ones can be versioned.
- **Groups are too narrow.** `help` is identical in griot, miyagi and
  nutrisho, yet it would be a separate unit in each, because units are
  keyed by language and function.

An include file holds targets together with their variables, and can be
replaced as a whole without touching a repository's own targets.

## What Changes

- **BREAKING** The make units become **shared includes**: `mk/common.mk`
  and one per language, such as `mk/go.mk`. Their keys are `make/common`
  and `make/go`, whatever the component's function. A single target is no
  longer a unit.
- A shared include can bring **helper files**, in the folder of the same
  name: `mk/go.mk` with `mk/go/check-coverage.sh`. They are versioned
  together.
- A repository's `Makefile` keeps its settings (`BIN := tbuk`), an
  `include` line for each shared include, and its own targets.
- **BREAKING** `frip adopt make go` adopts an include, with its helper
  files, instead of `frip adopt make test`.
- `frip status`:
  - reports the unit and version state on each shared include
  - gives targets that come from a shared include the kind `shared`
  - lists targets a repository defines a second time next to the include
    (`overrides`), instead of warning about them
  - lists the shared includes a component should have and does not
- A repository can add its own checks to a shared target with a line that
  has prerequisites and no recipe (`qa: scenarios`). That is not an
  override.
- fripouille's own Makefile moves to this layout, as the first source to
  adopt from, with the target names agreed for every repository:
  `check-ci` becomes `qa`, made of `lint`, `build` and a new `test-cov`
  (all tests, with the coverage minimum), and `check` and `coverage` go.
  `qa` never changes a file.

### Decisions

1. Units are keyed by language, not by language and function: every Go
   project shares the same Go targets. Function-specific includes can be
   added when a second function needs different targets.
2. frip holds no table of old names. Renaming `check-ci` to `qa` happens
   once per repository, when it moves onto the includes, and belongs to
   that work (issue #21). Until then `qa` is reported missing, as today.
3. Nothing is converted. Anything adopted as a single target is left
   behind and has to be adopted again as an include (see design.md,
   Migration).
4. An include is only expected once the store has a version of it, so
   status does not ask for a `terraform.mk` nobody has written.

### Not in this change

- Adding an include to a repository that lacks it: issue #16.
- Updating includes: `add-update` (#12), which has to be revised to merge
  whole files.
- The to-do view and `frip check`: issue #20.
- The agent skill that moves old targets out: issue #21.
- One Makefile that serves several components, as in nutrisho: issue #22.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `strand-make`: shared includes and helper files, the `shared` kind,
  overrides, additions to a shared target.
- `versions`: a make unit is a shared include; a version can hold several
  files.
- `adopt`: adopts an include instead of a target.
- `status`: version state per shared include, and missing includes.
- `store`: its scenarios name the new command.

## Impact

- `internal/strand`: finds shared includes in a file list, and tells an
  addition to a target from an override. `UnitKey` no longer depends on the group.
- `internal/store`: a version is a folder of files instead of one file.
- `internal/adopt`, `internal/status`, `internal/instance`, `internal/cli`:
  follow the new unit.
- fripouille's `Makefile`, `scripts/`, CI workflows, `README.md`,
  `AGENTS.md`, `CONTRIBUTING.md`, the PR template and the glossary.
- `add-update` (#12) builds on this change and needs revising first.
- No new dependencies.
