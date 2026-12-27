# Spec Delta

## ADDED Requirements

### Requirement: Who writes not_needed
The user SHALL write the `not_needed` entries. frip SHALL add one only when the user unticks a repository in the list of `frip setup --pr`, in a pull request, and SHALL never remove one.

#### Scenario: Unit set up elsewhere
- **WHEN** the user runs `frip setup`, `frip update`, `frip adopt` or `frip status` without unticking a repository
- **THEN** no `not_needed` entry changes

## MODIFIED Requirements

### Requirement: Unit identity
A unit SHALL be a piece of a strand that frip versions as a whole, identified by the strand and the unit's name, written `<strand>/<name>`. The make units SHALL be the shared includes, each held by a component; no other target or Makefile SHALL be a unit. The github units SHALL be `github/settings` and `github/pr-title`, held by component `.` for the whole instance. Neither function nor repository SHALL be part of the key.

#### Scenario: Unit key
- **WHEN** go cli component `api/.` and go library component `lib/.` both have `mk/go.mk`
- **THEN** both hold the same unit, `make/go`

#### Scenario: Same target, other group
- **WHEN** a python component and a swift component both have a `help` target from `mk/common.mk`
- **THEN** both hold the same unit, `make/common`, and `help` has no unit of its own

#### Scenario: Local target
- **WHEN** component `api/.` has `mk/release.mk` and a `seed-db` target in its `Makefile`
- **THEN** neither is a unit

#### Scenario: Other workflow
- **WHEN** an instance has `.github/workflows/ci.yml`
- **THEN** it is not a unit

### Requirement: Version content in the store
The content of each version SHALL be kept in the store in the folder `units/<unit key>/<number>/`, holding the unit's files byte for byte as adopted: a shared include and its helper files under their paths relative to the component's `mk/` folder, and a github unit under its paths from the instance's top folder. It SHALL NOT be changed once written, and reading it SHALL NOT depend on the repository it came from.

#### Scenario: Content kept
- **WHEN** version 1 of `make/go` was adopted from fripouille's `mk/go.mk` and `mk/go/check-coverage.sh`
- **THEN** the store has `units/make/go/1/go.mk` and `units/make/go/1/go/check-coverage.sh` with that content, and their fingerprint matches the hub's entry

#### Scenario: Source repository gone
- **WHEN** fripouille, where version 1 came from, has been deleted
- **THEN** version 1's content can still be read from the store

#### Scenario: Unit of the whole repository
- **WHEN** version 1 of `github/settings` was adopted
- **THEN** the store has `units/github/settings/1/infra/versions.tf` and `units/github/settings/1/.github/workflows/terraform.yml`

### Requirement: Units a repository does not need
A repository's `.fripouille.yml` SHALL accept a `not_needed` map from component path to a list of unit keys. It declares that the component does without those units on purpose. A key that is not a unit of any strand SHALL be a warning, and SHALL otherwise be ignored. When the component holds a unit it declares as not needed, `frip status` SHALL warn, naming both, and report the unit as if it were not declared.

#### Scenario: Declared
- **WHEN** `.fripouille.yml` has `not_needed: { .: [github/settings] }`
- **THEN** component `.` is recorded as not needing that unit

#### Scenario: Declared and present
- **WHEN** component `.` declares `make/go` as not needed and has `mk/go.mk`
- **THEN** `frip status` warns that `make/go` is declared as not needed but is there, and reports its version state

#### Scenario: Misspelt unit
- **WHEN** `not_needed` lists `github/setings`
- **THEN** a warning names it as not a unit, and the rest of the file is used

#### Scenario: Changed mind
- **WHEN** the user deletes the entry
- **THEN** the next `frip status` lists the unit as missing again
