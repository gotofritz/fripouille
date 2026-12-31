# strand-make Specification

## Purpose

The make strand tells `frip status` which files in an instance are Makefiles
and splits them into targets, so each target can be compared across
repositories, and checked against the targets every project must have. It also
finds the shared includes, the pieces that are versioned as a whole.

## Requirements

### Requirement: Make strand flag
`frip status --make` SHALL report the make strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: Make only
- **WHEN** the user runs `frip status --make`
- **THEN** the report's `strands` is `[make]`

### Requirement: Makefile files
The make strand SHALL include every file named `Makefile`, `makefile` or `GNUmakefile`, and every file ending in `.mk`, anywhere in the instance outside the directories `frip status` skips.

#### Scenario: Root Makefile and include
- **WHEN** an instance has `Makefile` and `mk/go.mk`
- **THEN** its `make` strand lists both files

#### Scenario: Similar names are not Makefiles
- **WHEN** an instance has `Makefile.bak` and `docs/makefiles.md`
- **THEN** neither file is listed under the `make` strand

### Requirement: Makefiles are only read
The make strand SHALL read Makefiles as plain text and SHALL NOT run `make` or expand variables. It SHALL NOT follow `include` directives, except to a shared include in a folder above the component. Targets come only from the text of the strand's own files.

#### Scenario: Include of a missing file
- **WHEN** an instance's `Makefile` contains `include does-not-exist.mk`
- **THEN** `frip status` lists `Makefile` and reports no error

### Requirement: Makefile targets
The make strand SHALL split each Makefile into targets. A target SHALL be a rule line naming one or more targets (`name:` or `a b:`, not a variable assignment such as `:=`, `::=`, `?=` or `+=`), together with the recipe lines that follow it, the comment lines directly above it, and a `##` help comment on the rule line. Special targets (names starting with `.`) and pattern rules (names containing `%`) SHALL NOT be targets.

#### Scenario: Targets in one file
- **WHEN** a component's `Makefile` defines `test:` with a two-line recipe and `## Run tests` on the rule line, and `VERSION := 1.0`
- **THEN** the make strand lists target `test` from `Makefile`, and no target `VERSION`

#### Scenario: Special and pattern rules
- **WHEN** a `Makefile` has `.PHONY: test` and `%.o: %.c`
- **THEN** neither is a target

### Requirement: Targets of a component
The targets of a component SHALL be gathered from all its Makefiles, including `.mk` files, keyed by target name, so single-file and include layouts are read the same way. A target defined both in a shared include and in another of the component's Makefiles SHALL be reported from the other file, and listed as an override naming the shared include. Any other target defined in more than one file of a component SHALL be reported with a warning naming both files, keeping the first in path order.

#### Scenario: Targets across includes
- **WHEN** a component's `Makefile` defines `seed-db` and its `mk/go.mk` defines `test`
- **THEN** the component's targets are `seed-db` from `Makefile` and `test` from `mk/go.mk`

#### Scenario: Repository's own copy of a shared target
- **WHEN** a component's `Makefile` and its shared include `mk/go.mk` both define `lint`
- **THEN** `lint` is reported from `Makefile`, the component's overrides list `lint` with the include `go`, and there is no warning

#### Scenario: Target defined twice
- **WHEN** a component's `Makefile` and `mk/release.mk` both define `release`
- **THEN** a warning names both files, and `release` is reported from `Makefile`

### Requirement: Target fingerprint
Each target SHALL have its own fingerprint, over its rule line, recipe and comments, with CRLF and LF line endings and trailing whitespace treated as equal. Two components whose `test` targets are the same SHALL have the same `test` fingerprint even when the rest of their Makefiles differ.

#### Scenario: Same target, different files
- **WHEN** instances `api` and `worker` have the same `test` target but different `build` targets
- **THEN** their `test` targets have the same fingerprint and their `build` targets do not

### Requirement: Required targets
frip SHALL hold, in its code, a table of required targets, each row naming a target and the languages and functions it applies to, or `any`. A component SHALL require every target whose row matches one of its languages and its function. The table SHALL require `help`, `qa`, `lint` and `test` for every component, and `install` for go, rust and swift ones. Targets with no matching row SHALL be `local`, unless they come from a shared include.

#### Scenario: Missing required target
- **WHEN** go cli component `api` has `help`, `lint` and `test` but no `qa` and no `install`
- **THEN** `frip status` reports `qa` and `install` as missing for `api/.`

#### Scenario: Language-specific target
- **WHEN** typescript spa component `yarkie/ui` has no `install` target
- **THEN** `install` is not reported missing for `yarkie/ui`

#### Scenario: Local target
- **WHEN** component `api` has a `seed-db` target in its `Makefile` that no row names
- **THEN** `seed-db` is listed for `api` as `local`

### Requirement: Targets compared like with like
Under `by_strand.make`, frip SHALL compare required targets only between components with the same languages and function, grouped as `<languages>/<function>` (languages in name order, joined with `+`), listing for each target its variants by fingerprint with the `instance/component` names in each, and for each required target the components missing it. Local targets SHALL be listed per instance only, never compared.

#### Scenario: Comparison per language and function
- **WHEN** go cli components `api/.` and `worker/.` have the same `test` target and typescript browser-extension component `anklipper/.` has a different one
- **THEN** `by_strand.make` has `go/cli` with one `test` variant listing `api/.` and `worker/.`, and `typescript/browser-extension` with `anklipper/.`'s `test`

### Requirement: Shared includes
A shared include SHALL be a file `mk/<name>.mk` directly under a component's folder, where `<name>` is `common` or the name of a language frip detects (`go`, `python`, ...), together with its helper files: every file of the instance under `mk/<name>/`. Any other `.mk` file SHALL be an ordinary Makefile of the repository.

#### Scenario: Include with helper files
- **WHEN** component `.` has `mk/go.mk`, `mk/go/check-coverage.sh` and `mk/release.mk`
- **THEN** it has one shared include, `go`, made of `mk/go.mk` and `mk/go/check-coverage.sh`, and `mk/release.mk` is an ordinary Makefile

#### Scenario: Folder without an include
- **WHEN** a component has `mk/go/notes.sh` and no `mk/go.mk`
- **THEN** it has no shared include `go`

### Requirement: Targets from a shared include
A target reported from a shared include SHALL have the kind `shared`, whether or not a required-targets row names it, and SHALL count as present when frip looks for missing required targets.

#### Scenario: Required target from a shared include
- **WHEN** go cli component `api` defines no `qa` in its `Makefile` and has `mk/go.mk`, which defines `qa`
- **THEN** `qa` is listed with kind `shared` and is not missing

### Requirement: Additions to a shared target
A target line that has prerequisites and no recipe, for a target that a shared include of the same component defines, SHALL be read as an addition to that target. The target SHALL be reported from the shared include with the kind `shared`, with no override and no warning.

#### Scenario: Repository adds a check to a shared target
- **WHEN** a component's `mk/go.mk` defines `qa` and its `Makefile` has the line `qa: scenarios` with no recipe
- **THEN** `qa` is reported from `mk/go.mk` with kind `shared`, and is not listed as an override

#### Scenario: Line with a recipe
- **WHEN** a component's `mk/go.mk` defines `qa` and its `Makefile` has `qa: scenarios` followed by a recipe
- **THEN** `qa` is reported from `Makefile` and listed as an override

### Requirement: Shared includes from a folder above
When a component's Makefile has an `include` line whose path, read from the component's folder, is a shared include of a folder above it in the same instance, the targets of that include SHALL be read as the component's shared targets. An include above that no line names SHALL NOT count. The file and its unit SHALL still be listed only for the component that holds them.

#### Scenario: Required target from the root's include
- **WHEN** component `server` has a `Makefile` with `include ../mk/common.mk`, and the root's `mk/common.mk` defines `help`
- **THEN** `help` is listed for `server` with kind `shared` and file `../mk/common.mk`, and is not missing

#### Scenario: Include above that is not included
- **WHEN** the root has `mk/common.mk`, which defines `help`, and the `Makefile` of component `server` has no `include` line for it and no `help`
- **THEN** `help` is missing for `server`

#### Scenario: Own copy of a target from above
- **WHEN** component `server` includes `../mk/common.mk`, which defines `help`, and defines `help` in its own `Makefile`
- **THEN** `help` is reported from `Makefile`, the overrides of `server` list `help` with the include `common`, and there is no warning

#### Scenario: Files and units stay where they are
- **WHEN** component `server` includes `../mk/common.mk`
- **THEN** neither the files nor the units of `server` list it

### Requirement: Version of golangci-lint
The unit `make/go` SHALL hold the version of golangci-lint that `make lint` installs. It SHALL read no version from a file outside the unit.

#### Scenario: No workflow of its own
- **WHEN** a Go repository has `mk/go.mk` with its helper files and no `.github/workflows/quality-check.yml`
- **THEN** `make lint` installs the unit's version and runs it

### Requirement: No badge target
The unit `make/python` SHALL have no target that writes a coverage badge, and `make qa` SHALL leave no file for one.

#### Scenario: Help
- **WHEN** the user runs `make help` in a Python repository
- **THEN** it lists `test-cov` and no `coverage-badge`

### Requirement: Release of an extension
The unit `make/typescript` SHALL have a target `release` that, on a new branch from `origin/main`, writes the next version to `package.json` and its section to `CHANGELOG.md` with commitizen and the folder's `.cz.toml`, and commits both. It SHALL push nothing, and stop when there are uncommitted changes.

#### Scenario: Next version
- **WHEN** the last tag is `v1.0.0`, a `fix` was merged since, and the user runs `make release`
- **THEN** a new branch has one commit with the version `1.0.1` and its section in `CHANGELOG.md`
