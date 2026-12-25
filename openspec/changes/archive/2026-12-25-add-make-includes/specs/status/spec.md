# Spec Delta

## REMOVED Requirements

### Requirement: Local targets have no unit
**Reason**: No target is a unit any more; units are shared includes.
**Migration**: Read the unit and version state from the component's shared includes.

## MODIFIED Requirements

### Requirement: Unit versions in status
For each shared include of each component, `frip status` SHALL report its unit key, its fingerprint and a `version` state, with the synced and latest version numbers that apply: `current` (synced to the latest version and unchanged), `behind` (synced to an older version, unchanged), `modified` (changed since its synced version), `unsynced` (the unit has versions, the component no `synced` entry) or `untracked` (the unit has no versions). Targets SHALL have no unit key and no version state.

#### Scenario: Behind
- **WHEN** component `api/.` is synced to version 3 of `make/go`, its include and helper files still match version 3, and the latest version is 4
- **THEN** status reports `go` as `behind` with synced 3 and latest 4

#### Scenario: Modified locally
- **WHEN** component `api/.` is synced to version 4 and `mk/go/check-coverage.sh` has since changed
- **THEN** status reports `go` as `modified` with synced 4

#### Scenario: Not a unit yet
- **WHEN** a component has `mk/python.mk` and the hub has no versions of `make/python`
- **THEN** status reports `python` as `untracked`

## ADDED Requirements

### Requirement: Missing shared includes
For each instance that has files in the make strand, `frip status` SHALL list, by component path, the shared includes that component should have and does not: `common` for a component holding a `Makefile`, and for each of a component's languages the include of that name. An include SHALL be expected only when the hub has a version of it, and SHALL count as present when the component or a component folder above it, up to the instance's root, holds it.

#### Scenario: Go project without the include
- **WHEN** the hub has versions of `make/go` and go component `podcast-creator/.` has a `Makefile` and no `mk/go.mk`
- **THEN** status lists `go` as a missing include of `podcast-creator`'s component `.`

#### Scenario: Nobody has written it
- **WHEN** `luthor` has the terraform component `infra` and the hub has no versions of `make/terraform`
- **THEN** no missing include is listed for `infra`

#### Scenario: Include at the root
- **WHEN** the hub has versions of `make/python`, and `nutrisho` has the python component `server` and `mk/python.mk` at its root
- **THEN** `python` is not listed as missing for `server`
