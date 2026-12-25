# versions Specification

## Purpose

Unit versions give every syncable piece of configuration a canonical,
numbered history in the store, and record in each repository which version
it last received, so drift and updates can be stated exactly.

## Requirements

### Requirement: Unit identity
A unit SHALL be a piece of a strand that frip versions as a whole, identified by the strand and the unit's name, written `<strand>/<name>`. For the make strand, the units SHALL be the shared includes. Neither the component's function nor the repository SHALL be part of the key. A single target, a `Makefile`, and a `.mk` file that is not a shared include SHALL NOT be units.

#### Scenario: Unit key
- **WHEN** go cli component `api/.` and go library component `lib/.` both have `mk/go.mk`
- **THEN** both hold the same unit, `make/go`

#### Scenario: Same target, other group
- **WHEN** a python component and a swift component both have a `help` target from `mk/common.mk`
- **THEN** both hold the same unit, `make/common`, and `help` has no unit of its own

#### Scenario: Local target
- **WHEN** component `api/.` has `mk/release.mk` and a `seed-db` target in its `Makefile`
- **THEN** neither is a unit

### Requirement: Canonical versions in the hub
The hub SHALL hold a `units` map from unit key to numbered versions. Each version SHALL record the instance it came from, the commit, the path of the include in that repository, and the unit's fingerprint. Numbers SHALL start at 1 and increase by 1 per adopted version of that unit.

#### Scenario: Version entry
- **WHEN** fripouille's `mk/go.mk` at commit `a939817` is adopted as the first version of `make/go`
- **THEN** the hub has `make/go` version 1 with `from: fripouille`, `commit: a939817`, `path: mk/go.mk` and the unit's fingerprint

### Requirement: Version content in the store
The content of each version SHALL be kept in the store in the folder `units/<unit key>/<number>/`, holding the include and its helper files under their paths relative to the component's `mk/` folder, byte for byte as adopted. It SHALL NOT be changed once written, and reading it SHALL NOT depend on the repository it came from.

#### Scenario: Content kept
- **WHEN** version 1 of `make/go` was adopted from fripouille's `mk/go.mk` and `mk/go/check-coverage.sh`
- **THEN** the store has `units/make/go/1/go.mk` and `units/make/go/1/go/check-coverage.sh` with that content, and their fingerprint matches the hub's entry

#### Scenario: Source repository gone
- **WHEN** fripouille, where version 1 came from, has been deleted
- **THEN** version 1's content can still be read from the store

### Requirement: Synced provenance
A repository's `.fripouille.yml` SHALL accept a `synced` map from component path to a map from unit key to the `version` it last received or adopted, the `path` of the include, and a `mode` of `managed`, `seeded` or `local` (default `managed`). An unknown key, mode, or unit key that is not a unit of any strand SHALL be a warning, as for the rest of the file, and SHALL otherwise be ignored.

#### Scenario: Synced entry
- **WHEN** `.fripouille.yml` has `synced: { .: { make/go: { version: 3, path: mk/go.mk } } }`
- **THEN** component `.` is recorded as having version 3 of that unit, in `managed` mode

#### Scenario: Entry for a single target
- **WHEN** `.fripouille.yml` has a `synced` entry for `make/go/cli/test`, written before units were includes
- **THEN** a warning names it as not a unit, and the rest of the file is used

### Requirement: Unit fingerprint
A unit SHALL have one fingerprint, over the relative path and content of the include and all its helper files, with CRLF and LF line endings treated as equal. Adding, removing, renaming or changing a helper file SHALL change it.

#### Scenario: Helper file changed
- **WHEN** two components have the same `mk/go.mk` but different `mk/go/check-coverage.sh`
- **THEN** their `make/go` fingerprints differ

#### Scenario: Same unit in two repositories
- **WHEN** two components have the same include and helper files, one with CRLF line endings
- **THEN** their `make/go` fingerprints are equal
