# Spec Delta

## ADDED Requirements

### Requirement: Unit versions in status
For each required target of each component, `frip status` SHALL report its unit key and a `version` state, with the synced and latest version numbers that apply: `current` (synced to the latest version and unchanged), `behind` (synced to an older version, unchanged), `modified` (changed since its synced version), `unsynced` (the unit has versions, the component no `synced` entry) or `untracked` (the unit has no versions).

#### Scenario: Behind
- **WHEN** component `api/.` is synced to version 3 of `make/go/cli/test`, its `test` target still matches version 3, and the latest version is 4
- **THEN** status reports `test` as `behind` with synced 3 and latest 4

#### Scenario: Modified locally
- **WHEN** component `api/.` is synced to version 4 and its `test` target has since changed
- **THEN** status reports it as `modified` with synced 4

#### Scenario: Not a unit yet
- **WHEN** the hub has no versions of `make/typescript/spa/test`
- **THEN** status reports `yarkie/ui`'s `test` target as `untracked`

### Requirement: Local targets have no unit
`frip status` SHALL report no unit key and no version state for a local target.

#### Scenario: Local target in status
- **WHEN** component `api/.` has the local target `seed-db`
- **THEN** status lists `seed-db` as `local`, with no unit and no version
