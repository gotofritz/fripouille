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
- **WHEN** `crm-jobs` has a component in Python, and declares `not_needed: { .: [github/ci-python] }`
- **THEN** no CI unit is listed as missing from it

#### Scenario: Two languages
- **WHEN** the hub has a version of every CI unit, and `nutrisho` has components in Python and TypeScript and no CI unit
- **THEN** `ci-python` and `ci-javascript` are listed as missing from it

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
For a pull request, a CI workflow SHALL run the repository's `.github/scripts/code-changed.sh <base commit> <language>` when there is one, the language being `python`, `go`, `javascript` or `swift`, and skip the checks when it prints `code=false`. A push to `main` SHALL never skip them.

#### Scenario: Only documents
- **WHEN** the script prints `code=false` for a pull request
- **THEN** `make qa` does not run, and the workflow's last check passes

#### Scenario: Another part
- **WHEN** a pull request changes only `extension/`, and the script prints `code=false` for `python` and `code=true` for `javascript`
- **THEN** `ci-python` skips its checks and `ci-javascript` runs them

#### Scenario: No script, or a failing one
- **WHEN** the repository has no such script, or the script fails
- **THEN** in the first case every check runs, and in the second the workflow's last check fails

### Requirement: Last check of a CI workflow
Each CI workflow SHALL end with one job that reports whatever happens to the others: `Python checks`, `Go checks`, `JavaScript checks` or `Swift checks`. It SHALL pass only when every other job passed or was skipped.

#### Scenario: Cancelled job
- **WHEN** the tests on Windows are cancelled and every other job passes
- **THEN** `Go checks` fails

### Requirement: Browser tests in ci-python
In every folder with a tracked `uv.lock` whose Makefile has a target `e2e`, `ci-python` SHALL also run `make e2e`, in a job beside the others, with the Chromium of the project's Playwright. When it fails, the workflow SHALL keep the files in `test-results/`.

#### Scenario: Project with browser tests
- **WHEN** `server/Makefile` has the target `e2e` and one of its tests fails
- **THEN** `Python checks` fails, and the screenshots can be downloaded from the run

#### Scenario: None
- **WHEN** no Makefile has the target
- **THEN** no browser is installed, and `Python checks` passes when `make qa` does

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

### Requirement: Releases wait for every CI
`release-go`, `release-python` and `release-extension` SHALL publish only when every workflow called `CI` that ran for the pushed commit has passed. When one is still running, they SHALL do nothing, since its end starts them again.

#### Scenario: Two parts
- **WHEN** `ci-python` has passed and `ci-javascript` is still running for the commit
- **THEN** nothing is published until `ci-javascript` has passed too

#### Scenario: One fails
- **WHEN** `ci-python` passed and `ci-javascript` failed
- **THEN** nothing is published

### Requirement: Version released under an older tag
`release-python` SHALL publish nothing for a version that has a release under one of commitizen's `legacy_tag_formats`.

#### Scenario: Tag before the second part
- **WHEN** the version is `0.3.0`, `tag_format` is `server-v$version`, `legacy_tag_formats` has `v$version`, and there is a release `v0.3.0`
- **THEN** no release `server-v0.3.0` is published

### Requirement: What release-extension publishes
`release-extension` SHALL look at each folder with a tracked `package.json`, `.cz.toml` and `CHANGELOG.md`. When the version in `package.json` has no release, it SHALL run `make zip` there and publish the release on the commit that passed, with the tag that commitizen's `tag_format` gives, the version's section of the changelog and the zips. A release of a folder below the top SHALL NOT be marked as the repository's latest.

#### Scenario: Clipper in a folder
- **WHEN** `extension/package.json` says `0.4.0`, `extension/.cz.toml` has the tag format `ext-v$version`, and there is no such release
- **THEN** the release `ext-v0.4.0` is published with the zips, and the server's stays the latest

#### Scenario: Nothing new
- **WHEN** the version has its release
- **THEN** nothing is built or published

### Requirement: Signed add-on
When the environment `store-publishing` has the secrets `AMO_API_KEY` and `AMO_API_SECRET`, `release-extension` SHALL have Mozilla sign the Firefox build and add it to the release. When the build's manifest has an `update_url` for a file of the same repository, it SHALL then write the new version there. Without the secrets it SHALL warn and leave the release with its zips.

#### Scenario: Update address
- **WHEN** the manifest names `https://raw.githubusercontent.com/<repository>/ext-updates/updates.json`, and the add-on is signed
- **THEN** `updates.json` on the branch `ext-updates` names the new version and the address of the signed file

#### Scenario: No update address
- **WHEN** the manifest has no `update_url`
- **THEN** no branch is written

### Requirement: CI checks required by the settings
The unit `github/settings` SHALL make the default branch require the last check of each CI unit whose file has a job of that name, besides the checks in `infra/main.tf`. A check named in both places SHALL be required once. The unit's workflow SHALL also run when one of these files changes.

#### Scenario: New repository
- **WHEN** a repository has `ci-python.yml` and `pr-title.yml`, and `required_checks = []`
- **THEN** the Terraform plan makes `main` require `Python checks` and `Conventional Commit title`

#### Scenario: No shared CI
- **WHEN** a repository has only a `ci.yml` of its own, and `required_checks = ["qa"]`
- **THEN** `main` requires `qa` and no check of a CI unit

## MODIFIED Requirements

### Requirement: Files of the release units
Each of these units SHALL be made of the files below, from the instance's top folder, the first of which makes it exist. None SHALL need a variable, secret or run that `frip status` checks on GitHub.

- `release-swift`: `.github/workflows/release-swift.yml` and the folder `.github/scripts/release-swift/`
- `release-python`: `.github/workflows/release-python.yml` and `.github/scripts/release-python.sh`
- `release-extension`: `.github/workflows/release-extension.yml` and `.github/scripts/release-extension.sh`

#### Scenario: Files of release-swift
- **WHEN** an instance has `release-swift.yml`, `.github/scripts/release-swift/next-version.sh` and `.github/scripts/retry-without-runner.sh`
- **THEN** the unit holds the first two

#### Scenario: Release workflow of the repository's own
- **WHEN** an instance in Swift has `.github/workflows/release.yml` and no `release-swift.yml`
- **THEN** it has no release unit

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
