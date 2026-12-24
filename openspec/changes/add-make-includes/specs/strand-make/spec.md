# Spec Delta

## ADDED Requirements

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

### Requirement: Retired target names
frip SHALL hold, in its code, a table of retired target names, each with the name that replaces it. The first table SHALL replace `check-ci` with `qa`. A component that defines a retired name outside a shared include SHALL be reported with the rename to make, whether or not it also defines the new name. While the retired name is there, the new name SHALL NOT be reported missing.

#### Scenario: Old name only
- **WHEN** go cli component `timbuktu/.` defines `check-ci` and no `qa`
- **THEN** `frip status` reports the rename of `check-ci` to `qa` for it, and does not report `qa` missing

#### Scenario: Alias kept
- **WHEN** a component defines both `qa` and `check-ci`
- **THEN** the rename of `check-ci` to `qa` is still reported

## MODIFIED Requirements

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

### Requirement: Required targets
frip SHALL hold, in its code, a table of required targets. Each row SHALL name a target and the languages and functions it applies to, each list possibly `any`. A component SHALL require every target whose row matches one of its languages and its function. The first table SHALL require `help`, `qa`, `lint` and `test` for any language and function, and `install` for go, rust and swift components of any function. Targets with no matching row SHALL be `local`, unless they come from a shared include.

#### Scenario: Missing required target
- **WHEN** go cli component `api` has `help`, `lint` and `test` but no `qa`, no `check-ci` and no `install`
- **THEN** `frip status` reports `qa` and `install` as missing for `api/.`

#### Scenario: Language-specific target
- **WHEN** typescript spa component `yarkie/ui` has no `install` target
- **THEN** `install` is not reported missing for `yarkie/ui`

#### Scenario: Local target
- **WHEN** component `api` has a `seed-db` target in its `Makefile` that no row names
- **THEN** `seed-db` is listed for `api` as `local`
