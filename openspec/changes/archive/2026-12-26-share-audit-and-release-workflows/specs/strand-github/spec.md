## MODIFIED Requirements

### Requirement: Missing github units
`frip status` SHALL list a github unit as missing, under component `.`, from every instance that should have it and does not, when the hub has a version of it. Every instance should have `settings` and `pr-title`. An instance should have `audit-python` when one of its components is in Python, `audit-go` and `release-go` when one is in Go, and `audit-javascript` when one is in JavaScript or TypeScript. An instance that declares a unit under `not_needed` SHALL NOT be reported as missing it.

#### Scenario: Older single-file setup
- **WHEN** the hub has a version of `github/settings` and `luthor` has `infra/repository.tf` and no `infra/modules/repository/main.tf`
- **THEN** `luthor` is reported as missing `settings`

#### Scenario: No Terraform
- **WHEN** the hub has a version of `github/settings` and `yarkie` has no file of the github strand and no `not_needed` entry
- **THEN** `yarkie` is reported as missing `settings`

#### Scenario: Private repository
- **WHEN** the hub has a version of `github/settings` and `events-calendar`'s `.fripouille.yml` has `not_needed: { .: [github/settings] }`
- **THEN** `settings` is not listed as missing from `events-calendar`

#### Scenario: One unit there, one missing
- **WHEN** the hub has versions of `settings` and `pr-title`, and `yarkie` has the settings and no `.github/workflows/pr-title.yml`
- **THEN** `yarkie` is reported as missing `pr-title` only

#### Scenario: Languages in subfolders
- **WHEN** the hub has versions of the three audit units, and `nutrisho` has a Python component `server`, a TypeScript component `extension` and none of them
- **THEN** `nutrisho` is reported as missing `audit-javascript` and `audit-python`, under component `.`, and not `audit-go`

#### Scenario: No component in the language
- **WHEN** the hub has a version of `audit-python`, and `luthor` is in Swift only
- **THEN** `audit-python` is not listed as missing from `luthor`

## ADDED Requirements

### Requirement: Audit units
The units `github/audit-python`, `github/audit-go` and `github/audit-javascript` SHALL each be one file, `.github/workflows/<name>.yml` from the instance's top folder. None SHALL need a variable, secret or run on GitHub. Each workflow SHALL run `make audit` in every folder of the repository that holds a tracked `uv.lock`, `go.mod` or `pnpm-lock.yaml`, by language. It SHALL fail when one of them fails, and when there is no such folder.

#### Scenario: Project in a subfolder
- **WHEN** the Python workflow runs in a repository whose only `uv.lock` is in `server/`
- **THEN** it runs `make audit` in `server/`

#### Scenario: Two projects
- **WHEN** a repository has two folders with a `uv.lock`, and the audit of the first fails
- **THEN** the second is audited too, and the check fails

#### Scenario: Nothing to audit
- **WHEN** the Go workflow runs in a repository with no tracked `go.mod`
- **THEN** the check fails, and says that nothing was audited

### Requirement: release-go unit
The unit `github/release-go` SHALL be the files `.github/workflows/auto-release.yml` and `.github/workflows/release.yml` from the instance's top folder. An instance SHALL have the unit when it has the first. The unit SHALL need no variable, secret or run on GitHub.

#### Scenario: Both files
- **WHEN** an instance has `auto-release.yml`, `release.yml` and `ci.yml` in `.github/workflows/`
- **THEN** the unit holds the first two

#### Scenario: Release workflow of its own
- **WHEN** `podcast-creator` has `release.yml` and no `auto-release.yml`
- **THEN** it does not have the unit
