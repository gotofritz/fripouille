# Spec Delta

## MODIFIED Requirements

### Requirement: Version content in the store
The content of each version SHALL be kept in the store in the folder `units/<unit key>/<number>/`, holding the unit's files byte for byte as adopted: a shared include and its helper files under their paths relative to the component's `mk/` folder, a github unit under its paths from the instance's top folder, and a tooling unit under its path from the component's folder. It SHALL NOT be changed once written, and reading it SHALL NOT depend on the repository it came from.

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
