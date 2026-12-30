## ADDED Requirements

### Requirement: Files of the CI units
The units `github/ci-python`, `github/ci-go`, `github/ci-javascript` and `github/ci-swift` SHALL each be one file, `.github/workflows/<name>.yml` from the instance's top folder. None SHALL need a variable, secret or run that `frip status` checks on GitHub. None SHALL name a repository.

#### Scenario: Next to its own scripts
- **WHEN** an instance has `ci-go.yml`, and `ci-setup.sh` and `code-changed.sh` in `.github/scripts/`
- **THEN** `github/ci-go` holds the workflow only

### Requirement: Who should have a CI unit
An instance SHALL be expected to have the CI unit of each language it has a component in: `ci-python` for Python, `ci-go` for Go, `ci-javascript` for JavaScript or TypeScript, and `ci-swift` for Swift.

#### Scenario: Own workflow
- **WHEN** the hub has a version of `github/ci-python`, and `crm-jobs` has a component in Python and a `ci.yml` of its own
- **THEN** `ci-python` is listed as missing from it

#### Scenario: Keeps its own
- **WHEN** `nutrisho` has components in Python and TypeScript, and declares `not_needed: { .: [github/ci-python, github/ci-javascript] }`
- **THEN** no CI unit is listed as missing from it

### Requirement: What a CI workflow runs
Each CI workflow SHALL be called `CI`, and run for every pull request and every push to `main`. It SHALL run `make qa` in every folder that holds a tracked `uv.lock`, `go.mod`, `pnpm-lock.yaml` or `Package.swift`, by language, with the dependencies the lockfile names. It SHALL fail when one of them fails, when `make qa` changes a tracked file, and when there is no such folder. It SHALL only have permission to read the repository.

#### Scenario: Project in a subfolder
- **WHEN** `ci-python` runs in a repository whose only `uv.lock` is in `tools/`
- **THEN** it runs `make qa` in `tools/`

#### Scenario: Changed file
- **WHEN** `make qa` passes and leaves a tracked file different
- **THEN** the workflow fails and names the file

#### Scenario: Nothing to check
- **WHEN** `ci-go` runs in a repository without a `go.mod`
- **THEN** it fails and says so

### Requirement: What a repository adds to its CI
Before the checks on Linux, and on macOS for Swift, a CI workflow SHALL run the repository's `.github/scripts/ci-setup.sh` when there is one, and fail when it fails. OpenSpec's command SHALL be installed when the repository has a folder `openspec/`.

#### Scenario: Another program
- **WHEN** `ci-setup.sh` installs ffmpeg
- **THEN** the tests in `make qa` find ffmpeg

### Requirement: Skipped CI
For a pull request, a CI workflow SHALL run the repository's `.github/scripts/code-changed.sh <base commit>` when there is one, and skip the checks when it prints `code=false`. A push to `main` SHALL never skip them.

#### Scenario: Only documents
- **WHEN** the script prints `code=false` for a pull request
- **THEN** `make qa` does not run, and the workflow's last check passes

#### Scenario: No script, or a failing one
- **WHEN** the repository has no such script, or the script fails
- **THEN** in the first case every check runs, and in the second the workflow's last check fails

### Requirement: Last check of a CI workflow
Each CI workflow SHALL end with one job that reports whatever happens to the others: `Python checks`, `Go checks`, `JavaScript checks` or `Swift checks`. It SHALL pass only when every other job passed or was skipped.

#### Scenario: Cancelled job
- **WHEN** the tests on Windows are cancelled and every other job passes
- **THEN** `Go checks` fails

### Requirement: Systems of ci-go
`ci-go` SHALL run the tests with the race detector on Linux, and on each other system in `goos` in the repository's GoReleaser configuration: on Windows always, on macOS only for a push to `main`. A configuration that names no system counts as Linux, macOS and Windows. With a configuration it SHALL also build what the release would, without publishing. Without one it SHALL test on Linux only.

#### Scenario: Three systems
- **WHEN** the configuration names `linux`, `darwin` and `windows`
- **THEN** a pull request is tested on Linux and Windows, and the merge on macOS too

#### Scenario: Released for macOS only
- **WHEN** the configuration names `darwin` only
- **THEN** a pull request is tested on Linux, the merge on Linux and macOS, and nothing runs on Windows

#### Scenario: Build that would break the release
- **WHEN** the code does not compile for `windows/arm64`, which the configuration names
- **THEN** `Go checks` fails on the pull request

### Requirement: Systems of ci-swift
`ci-swift` SHALL run `make qa` on macOS with the newest stable Xcode of the major version in `.xcode-version`, and build and test the package on Linux with the versions in `Package.resolved`.

#### Scenario: Code that needs macOS
- **WHEN** a module of the package imports AppKit
- **THEN** the job on Linux fails

### Requirement: pr-template unit
The unit `github/pr-template` SHALL be one file, `.github/PULL_REQUEST_TEMPLATE.md` from the instance's top folder. Every instance SHALL be expected to have it. It SHALL name no repository and no language.

#### Scenario: Template in lower case
- **WHEN** an instance has `.github/pull_request_template.md` only
- **THEN** it does not have the unit, and `pr-template` is listed as missing from it

### Requirement: CI checks required by the settings
The unit `github/settings` SHALL make the default branch require the last check of each CI unit whose file has a job of that name, besides the checks in `infra/main.tf`. A check named in both places SHALL be required once. The unit's workflow SHALL also run when one of these files changes.

#### Scenario: New repository
- **WHEN** a repository has `ci-python.yml` and `pr-title.yml`, and `required_checks = []`
- **THEN** the Terraform plan makes `main` require `Python checks` and `Conventional Commit title`

#### Scenario: No shared CI
- **WHEN** a repository has only a `ci.yml` of its own, and `required_checks = ["qa"]`
- **THEN** `main` requires `qa` and no check of a CI unit

## MODIFIED Requirements

### Requirement: Missing github units
`frip status` SHALL list a github unit as missing, under component `.`, from every instance that should have it and does not, when the hub has a version of it. Every instance should have `settings`, `pr-title` and `pr-template`. "Who should have which github unit", "Who should have a CI unit" and "Missing retry" say which others an instance should have. An instance that declares a unit under `not_needed` SHALL NOT be reported as missing it.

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
