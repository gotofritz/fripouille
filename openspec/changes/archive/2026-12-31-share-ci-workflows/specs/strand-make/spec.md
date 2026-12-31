## ADDED Requirements

### Requirement: Version of golangci-lint
The unit `make/go` SHALL hold the version of golangci-lint that `make lint` installs. It SHALL read no version from a file outside the unit.

#### Scenario: No workflow of its own
- **WHEN** a Go repository has `mk/go.mk` with its helper files and no `.github/workflows/quality-check.yml`
- **THEN** `make lint` installs the unit's version and runs it

### Requirement: No badge target
The unit `make/python` SHALL have no target that writes a coverage badge, and `make qa` SHALL leave no file for one.

#### Scenario: Help
- **WHEN** the user runs `make help` in a Python repository
- **THEN** it lists `test-cov` and no `coverage-badge`

### Requirement: Release of an extension
The unit `make/typescript` SHALL have a target `release` that, on a new branch from `origin/main`, writes the next version to `package.json` and its section to `CHANGELOG.md` with commitizen and the folder's `.cz.toml`, and commits both. It SHALL push nothing, and stop when there are uncommitted changes.

#### Scenario: Next version
- **WHEN** the last tag is `v1.0.0`, a `fix` was merged since, and the user runs `make release`
- **THEN** a new branch has one commit with the version `1.0.1` and its section in `CHANGELOG.md`
