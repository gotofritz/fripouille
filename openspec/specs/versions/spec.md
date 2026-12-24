# versions Specification

## Purpose

Unit versions give every syncable piece of configuration a canonical,
numbered history in the store, and record in each repository which version
it last received, so drift and updates can be stated exactly.

## Requirements

### Requirement: Unit identity
A unit SHALL be a required item of a strand, identified by the strand, the holding component's group (`<languages>/<function>`, as in `frip status`) and the item's name, written `<strand>/<languages>/<function>/<name>`. For the make strand, units SHALL be the required targets. A local target, and a Makefile as a whole file, SHALL NOT be units.

#### Scenario: Unit key
- **WHEN** go cli component `api/.` has a `test` target
- **THEN** its unit key is `make/go/cli/test`

#### Scenario: Same target, other group
- **WHEN** typescript browser-extension component `nutrisho/extension` has a `test` target
- **THEN** its unit key is `make/typescript/browser-extension/test`, a different unit from `make/go/cli/test`

#### Scenario: Local target
- **WHEN** component `api/.` has a `seed-db` target that no required-targets row names
- **THEN** `seed-db` is not a unit

### Requirement: Canonical versions in the hub
The hub SHALL hold a `units` map from unit key to numbered versions. Each version SHALL record the instance it came from, the commit, the path of the file that held the item in that repository, and the item's fingerprint. Numbers SHALL start at 1 and increase by 1 per adopted version of that unit.

#### Scenario: Version entry
- **WHEN** fripouille's `test` target in `Makefile` at commit `a939817` is adopted as the first version of `make/go/cli/test`
- **THEN** the hub has `make/go/cli/test` version 1 with `from: fripouille`, `commit: a939817`, `path: Makefile` and the target's fingerprint

### Requirement: Version content in the store
The content of each version SHALL be kept in the store at `units/<unit key>/<number>`: the item's text (for a make target, its comments, rule line and recipe), byte for byte as adopted. It SHALL NOT be changed once written, and reading it SHALL NOT depend on the repository it came from.

#### Scenario: Content kept
- **WHEN** version 1 of `make/go/cli/test` was adopted from fripouille
- **THEN** the store has `units/make/go/cli/test/1` holding that target's text, whose fingerprint matches the hub's entry

#### Scenario: Source repository gone
- **WHEN** fripouille, where version 1 came from, has been deleted
- **THEN** version 1's content can still be read from the store

### Requirement: Synced provenance
A repository's `.fripouille.yml` SHALL accept a `synced` map from component path to a map from unit key to the `version` it last received or adopted, the `path` of the file holding the item, and a `mode` of `managed`, `seeded` or `local` (default `managed`). An unknown key or mode SHALL be a warning, as for the rest of the file.

#### Scenario: Synced entry
- **WHEN** `.fripouille.yml` has `synced: { .: { make/go/cli/test: { version: 3, path: Makefile } } }`
- **THEN** component `.` is recorded as having version 3 of that unit, in `managed` mode
