# Spec Delta

## ADDED Requirements

### Requirement: Units not needed in status
The verbose report SHALL list under `not_needed`, by strand and component path, the units an instance declares as not needed and does not have, and SHALL NOT list them under `missing_units`. The summary SHALL NOT raise an issue for them.

#### Scenario: Missing and not needed told apart
- **WHEN** the hub has a version of `github/settings`, neither `yarkie` nor `events-calendar` has the unit, and only `events-calendar` declares it as not needed
- **THEN** the summary has an issue for `yarkie` only, and the verbose report lists `settings` under `missing_units` for `yarkie` and under `not_needed` for `events-calendar`

## MODIFIED Requirements

### Requirement: Unit versions in status
For each unit of each component, `frip status` SHALL report, under `units` by the unit's name, its unit key, its fingerprint and a `version` state, with the synced and latest version numbers that apply: `current` (unchanged, latest), `behind` (unchanged, older), `modified` (changed since its synced version), `unsynced` (has versions, no `synced` entry) or `untracked` (no versions). Targets SHALL have neither.

#### Scenario: Behind
- **WHEN** component `api/.` is synced to version 3 of `make/go`, its include and helper files still match version 3, and the latest version is 4
- **THEN** status reports `go` as `behind` with synced 3 and latest 4

#### Scenario: Modified locally
- **WHEN** component `api/.` is synced to version 4 and `mk/go/check-coverage.sh` has since changed
- **THEN** status reports `go` as `modified` with synced 4

#### Scenario: Not a unit yet
- **WHEN** a component has `mk/python.mk` and the hub has no versions of `make/python`
- **THEN** status reports `python` as `untracked`

#### Scenario: Unit of the whole repository
- **WHEN** instance `a` is synced to version 1 of `github/settings`, the latest, and has since edited `.github/workflows/terraform.yml`
- **THEN** status reports `settings` as `modified` with synced 1, under `a`'s component `.`

### Requirement: Missing shared includes
In the verbose report, for each instance that has files in the make strand, `frip status` SHALL list under `missing_units`, by component path, the shared includes that component should have and does not: `common` for a component holding a `Makefile`, and for each of a component's languages the include of that name. An include SHALL be expected only when the hub has a version of it, and SHALL count as present when the component or a component folder above it, up to the instance's root, holds it.

#### Scenario: Go project without the include
- **WHEN** the hub has versions of `make/go` and go component `podcast-creator/.` has a `Makefile` and no `mk/go.mk`
- **THEN** status lists `go` as a missing include of `podcast-creator`'s component `.`

#### Scenario: Nobody has written it
- **WHEN** `luthor` has the terraform component `infra` and the hub has no versions of `make/terraform`
- **THEN** no missing include is listed for `infra`

#### Scenario: Include at the root
- **WHEN** the hub has versions of `make/python`, and `nutrisho` has the python component `server` and `mk/python.mk` at its root
- **THEN** `python` is not listed as missing for `server`

#### Scenario: Include not needed
- **WHEN** the hub has versions of `make/go`, go component `tools` has a `Makefile` and no `mk/go.mk`, and `.fripouille.yml` has `not_needed: { tools: [make/go] }`
- **THEN** `go` is not listed as missing for `tools`, and is listed under `not_needed` for it

### Requirement: Issues in the summary
In the summary, each instance SHALL have an `issues` list with one entry per problem, naming the strand and component: required targets it is missing, units it is missing, and units whose version state is `behind`, `modified` or `unsynced`, with the synced and latest versions. An instance with no problem SHALL have no `issues`.

#### Scenario: Issues
- **WHEN** component `worker/.` lacks `help`, `install` and `qa`, and its `mk/go.mk` is `unsynced` with latest version 1
- **THEN** `worker`'s `issues` has one entry naming the missing targets `help`, `install` and `qa` and one saying unit `go` is unsynced with latest 1

#### Scenario: Nothing wrong
- **WHEN** every component of `api` has its required targets and current includes
- **THEN** `api` has no `issues`
