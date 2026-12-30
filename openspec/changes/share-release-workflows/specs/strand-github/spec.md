# strand-github Delta

## MODIFIED Requirements

### Requirement: Missing github units
`frip status` SHALL list a github unit as missing, under component `.`, from every instance that should have it and does not, when the hub has a version of it. Every instance should have `settings` and `pr-title`. "Who should have which github unit" and "Missing retry" say which others an instance should have. An instance that declares a unit under `not_needed` SHALL NOT be reported as missing it.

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

### Requirement: Who should have which github unit
An instance SHALL be expected to have these units when it has a component of the kind:

- `audit-python` and `release-python`: in Python
- `audit-go` and `release-go`: in Go
- `audit-javascript`: in JavaScript or TypeScript
- `release-swift`: in Swift, with the function `app`
- `release-extension`: with the function `browser-extension`

#### Scenario: Mac app
- **WHEN** the hub has a version of `release-swift`, `luthor` has a component in Swift with the function `app`, `kit` has one in Swift with the function `library`, and neither has the unit
- **THEN** `release-swift` is listed as missing from `luthor` and not from `kit`

#### Scenario: Extension
- **WHEN** the hub has versions of every release unit, and `anklipper` has one component, in TypeScript with the function `browser-extension`, and none of the units
- **THEN** `release-extension` is the only release unit listed as missing from it

#### Scenario: Two parts with releases of their own
- **WHEN** `nutrisho` has a component in Python and a browser extension, and declares `not_needed: { .: [github/release-extension, github/release-python] }`
- **THEN** no release unit is listed as missing from it

### Requirement: Files of the release units
Each of these units SHALL be made of the files below, from the instance's top folder, the first of which makes it exist. None SHALL need a variable, secret or run that `frip status` checks on GitHub.

- `release-swift`: `.github/workflows/release-swift.yml` and the folder `.github/scripts/release-swift/`
- `release-python`: `.github/workflows/release-python.yml` and `.github/scripts/release-python.sh`
- `release-extension`: `.github/workflows/release-extension.yml`

#### Scenario: Files of release-swift
- **WHEN** an instance has `release-swift.yml`, `.github/scripts/release-swift/next-version.sh` and `.github/scripts/retry-without-runner.sh`
- **THEN** the unit holds the first two

#### Scenario: Release workflow of the repository's own
- **WHEN** an instance in Swift has `.github/workflows/release.yml` and no `release-swift.yml`
- **THEN** it has no release unit

### Requirement: What release-python publishes
When the workflow `CI` has passed for a push to the default branch, `release-python` SHALL look at each folder with a tracked `pyproject.toml` that sets up commitizen and a `CHANGELOG.md`. When the project's version has no release on GitHub, it SHALL publish one on the commit that passed, with the tag that commitizen's `tag_format` gives and the version's section of the changelog as its text.

#### Scenario: New version
- **WHEN** `pyproject.toml` says `0.2.0`, `tag_format` is `v$version`, `CHANGELOG.md` has a section `v0.2.0`, and there is no such release
- **THEN** the release `v0.2.0` is published with that section

#### Scenario: Version already released
- **WHEN** the release for the version is there
- **THEN** nothing is published, and the run passes

#### Scenario: Project in a subfolder
- **WHEN** the only `pyproject.toml` and `CHANGELOG.md` are in `tools/`
- **THEN** the version in `tools/pyproject.toml` is published

#### Scenario: Never released
- **WHEN** no folder has a `CHANGELOG.md`
- **THEN** nothing is published, and the run passes

#### Scenario: Section missing
- **WHEN** the version has no release and no section in the changelog
- **THEN** nothing is published, and the run fails naming the version and the file
