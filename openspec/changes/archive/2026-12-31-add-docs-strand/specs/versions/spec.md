# Spec Delta

## MODIFIED Requirements

### Requirement: Unit identity
A unit SHALL be a piece of a strand that frip versions as a whole, identified by the strand and the unit's name, written `<strand>/<name>`. The make units SHALL be the shared includes, each held by a component, and nothing else of make. The github units SHALL be `settings`, `pr-title`, `audit-python`, `audit-go`, `audit-javascript`, `release-go` and `retry`, and the agents and docs units those that `strand-agents` and `strand-docs` name, all held by component `.`. Neither function nor repository SHALL be part of the key.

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

#### Scenario: Agents unit
- **WHEN** an instance has `.agents/rules/common.md` and a component `server`
- **THEN** `agents/common` is held by component `.`

#### Scenario: Docs unit
- **WHEN** an instance has `CONTRIBUTING.md` and a component `tools`
- **THEN** `docs/contributing` is held by component `.`

### Requirement: Version content in the store
The content of each version SHALL be kept in the store in the folder `units/<unit key>/<number>/`, holding the unit's files byte for byte as adopted: a shared include and its helper files under their paths relative to the component's `mk/` folder, a github or docs unit under its paths from the instance's top folder, and a tooling unit under its path from the component's folder. It SHALL NOT be changed once written, and reading it SHALL NOT depend on the repository it came from.

#### Scenario: Content kept
- **WHEN** version 1 of `make/go` was adopted from fripouille's `mk/go.mk` and `mk/go/check-coverage.sh`
- **THEN** the store has `units/make/go/1/go.mk` and `units/make/go/1/go/check-coverage.sh` with that content, and their fingerprint matches the hub's entry

#### Scenario: Source repository gone
- **WHEN** fripouille, where version 1 came from, has been deleted
- **THEN** version 1's content can still be read from the store

#### Scenario: Unit of the whole repository
- **WHEN** version 1 of `github/settings` was adopted
- **THEN** the store has `units/github/settings/1/infra/versions.tf` and `units/github/settings/1/.github/workflows/terraform.yml`

#### Scenario: Unit in a component's folder
- **WHEN** version 1 of `tooling/ruff` was adopted from `server/ruff.shared.toml`
- **THEN** the store has `units/tooling/ruff/1/ruff.shared.toml`

#### Scenario: Document
- **WHEN** version 1 of `docs/contributing` was adopted
- **THEN** the store has `units/docs/contributing/1/CONTRIBUTING.md`
