# Spec Delta

## MODIFIED Requirements

### Requirement: Unit identity
A unit SHALL be a piece of a strand that frip versions as a whole, identified by the strand and the unit's name, written `<strand>/<name>`. The make units SHALL be the shared includes, each held by a component; no other target or Makefile SHALL be a unit. The github units SHALL be `settings`, `pr-title`, `audit-python`, `audit-go`, `audit-javascript`, `release-go` and `retry`, held by component `.` for the whole instance. Neither function nor repository SHALL be part of the key.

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
