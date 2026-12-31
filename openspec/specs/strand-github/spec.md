# strand-github Specification

## Purpose

The github strand tells frip which files in an instance configure GitHub:
its workflows and other `.github/` files, and the repository settings kept as
Terraform. It finds the pieces that are versioned as a whole: the settings with the
workflow that applies them, and each shared workflow.

## Requirements

### Requirement: GitHub strand flag
`frip status --github` SHALL report the github strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: GitHub only
- **WHEN** the user runs `frip status --github`
- **THEN** the report's `strands` is `[github]`

### Requirement: GitHub files
The github strand SHALL include, from the instance's top folder only: `.yml` and `.yaml` files directly in `.github/workflows/`, `action.yml` and `action.yaml` under `.github/actions/`, `.github/CODEOWNERS`, and pull request and issue templates in `.github/`, in any letter case.

#### Scenario: Workflows and Dependabot
- **WHEN** an instance has `.github/workflows/ci.yml` and `.github/dependabot.yml`
- **THEN** its `github` strand lists the first, and its `tooling` strand the second

#### Scenario: Templates and code owners
- **WHEN** an instance has `.github/PULL_REQUEST_TEMPLATE.md`, `.github/ISSUE_TEMPLATE/bug.yml` and `.github/CODEOWNERS`
- **THEN** its `github` strand lists all three files

#### Scenario: Other files under .github
- **WHEN** an instance has `.github/workflows/README.md` and `.github/scripts/touches.sh`
- **THEN** its `github` strand lists neither

#### Scenario: Vendored repository files
- **WHEN** an instance has `third_party/lib/.github/workflows/ci.yml`
- **THEN** that file is not listed

### Requirement: Terraform files
The github strand SHALL include every file ending in `.tf` or `.tfvars` and every `.terraform.lock.hcl`, anywhere in the instance outside the folders `frip status` skips, and every file at a path of the `settings` unit.

#### Scenario: Configuration in infra
- **WHEN** an instance has `infra/main.tf` and `infra/.terraform.lock.hcl`
- **THEN** its `github` strand lists both files

#### Scenario: Configuration in another folder
- **WHEN** an instance has `terraform/github/main.tf`
- **THEN** its `github` strand lists that file

### Requirement: Files are only read
The github strand SHALL read files as plain text. No frip command SHALL run `terraform` or contact a Terraform registry, and only `frip setup github` SHALL contact HCP Terraform, never to read or change state.

#### Scenario: Remote state
- **WHEN** an instance's `infra/versions.tf` has a `cloud` block
- **THEN** `frip status` lists the file without contacting HCP Terraform

### Requirement: settings unit
The unit `github/settings` SHALL be made of these files of an instance, by path from its top folder: every file under `infra/modules/repository/`, and `infra/versions.tf`, `infra/.terraform.lock.hcl`, `infra/.gitignore`, `infra/README.md` and `.github/workflows/terraform.yml`. An instance SHALL have the unit when it has `infra/modules/repository/main.tf`. Every other Terraform file SHALL be the repository's own.

#### Scenario: Files of the unit
- **WHEN** an instance has the module, `infra/versions.tf`, `infra/main.tf`, `infra/imports.tf` and `.github/workflows/terraform.yml`
- **THEN** the unit holds the module, `infra/versions.tf` and the workflow, and neither `infra/main.tf` nor `infra/imports.tf`

#### Scenario: Module in another folder
- **WHEN** an instance has `terraform/github/modules/repository/main.tf` and nothing in `infra/`
- **THEN** it does not have the unit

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

### Requirement: What the settings unit needs on GitHub
The github strand SHALL state what `github/settings` needs on GitHub to work: the Actions variables `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`, the Actions secrets `TF_API_TOKEN` and `TF_GITHUB_TOKEN`, all on the repository, and a successful run of `terraform.yml` started by a push.

#### Scenario: Names used by the workflow
- **WHEN** the unit's `.github/workflows/terraform.yml` is read
- **THEN** the variables and secrets it uses are the four the strand states

### Requirement: pr-title unit
The unit `github/pr-title` SHALL be one file, `.github/workflows/pr-title.yml` from the instance's top folder. An instance SHALL have the unit when it has that file. The unit SHALL need no variable, secret or run on GitHub, so `frip status` SHALL NOT report a GitHub setup for it.

#### Scenario: Next to other workflows
- **WHEN** an instance has `.github/workflows/pr-title.yml` and `.github/workflows/ci.yml`
- **THEN** the unit holds the first file only

#### Scenario: Repository without the settings
- **WHEN** an instance has `pr-title` and not `settings`
- **THEN** `frip status` reports the version of `pr-title` and asks GitHub nothing about that instance

#### Scenario: Update
- **WHEN** `a` is on version 1 of `github/pr-title`, the latest is 2, and the user runs `frip update --pr`
- **THEN** the pull request of `a` waits for no Terraform plan, and merges when its required checks pass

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

### Requirement: Title check required by the settings
The unit `github/settings` SHALL make the default branch require the check `Conventional Commit title` when the repository's `.github/workflows/pr-title.yml` has a job of that name, besides the checks in `infra/main.tf`. Without that job it SHALL NOT require it. A check named in both places SHALL be required once. The unit's workflow SHALL also run when `pr-title.yml` changes.

#### Scenario: Title check there
- **WHEN** `griot` has the shared `pr-title.yml` and `required_checks = []`
- **THEN** the Terraform plan makes `main` require `Conventional Commit title`

#### Scenario: Already required
- **WHEN** `luthor`'s `required_checks` names `Conventional Commit title` and `make check-ci`, and `main` requires both
- **THEN** the Terraform plan has no changes

#### Scenario: No title check
- **WHEN** the blog has no `pr-title.yml` and `required_checks = []`
- **THEN** `main` requires no checks, and the Terraform plan has no changes

#### Scenario: Another check in that file
- **WHEN** a repository's own `pr-title.yml` has one job, called `lint-title`
- **THEN** `Conventional Commit title` is not required, since it would never report

#### Scenario: Title check added later
- **WHEN** a repository with the settings merges a pull request that only adds the shared `pr-title.yml`
- **THEN** Terraform runs on `main`, which requires the title check from then on

### Requirement: retry unit
The unit `github/retry` SHALL be the files `.github/workflows/retry.yml` and `.github/scripts/retry-without-runner.sh` from the instance's top folder. An instance SHALL have the unit when it has the first. The unit SHALL need no variable, secret or run on GitHub.

#### Scenario: Next to other scripts
- **WHEN** an instance has `retry.yml`, `ci.yml`, and in `.github/scripts/` both `retry-without-runner.sh` and `code-changed.sh`
- **THEN** the unit holds `retry.yml` and `retry-without-runner.sh` only

### Requirement: Repositories with a macOS job
An instance SHALL have a macOS job when a job in one of its workflows has a `runs-on` label that starts with `macos-` or `xcode-`, or a `runs-on` that takes its label from the job's matrix when a value in it starts so. frip SHALL look at no other text for this. A workflow it cannot read counts as having none.

#### Scenario: Label
- **WHEN** a job has `runs-on: macos-latest`, `runs-on: xcode-27`, or `runs-on: [self-hosted, macos-26]`
- **THEN** the instance has a macOS job

#### Scenario: Matrix
- **WHEN** a job has `runs-on: ${{ matrix.os }}` and the matrix `os: [ubuntu-latest, macos-latest]`
- **THEN** the instance has a macOS job

#### Scenario: Name in another place
- **WHEN** `macos-latest` is only in a comment, a job's name or a step, and every job runs on `ubuntu-latest`
- **THEN** the instance has no macOS job

### Requirement: Missing retry
`frip status` SHALL list `retry` as missing from every instance that has a macOS job and not the unit, when the hub has a version of it. An instance without a macOS job, or with `github/retry` under `not_needed`, SHALL NOT be reported as missing it.

#### Scenario: Some repositories
- **WHEN** the hub has a version of `github/retry`, `timbuktu` tests on macOS, `yarkie` does not, and neither has the unit
- **THEN** `timbuktu` is reported as missing `retry`, and `yarkie` is not

#### Scenario: No macOS job any more
- **WHEN** an instance has the unit, and its last macOS job is removed
- **THEN** the unit's version is reported as before, with no issue about the job

### Requirement: What the retry workflow does
The unit's workflow SHALL start when a run of the workflow `CI` or `Release` fails. When a job of it was cancelled without ever having had a runner, and no job failed but those that GitHub made only after that one had ended, it SHALL run the failed jobs again, three times at most, waiting for each to end. It SHALL leave alone a run that a newer one of the same branch replaced. It SHALL name no repository.

#### Scenario: Runner on the second try
- **WHEN** the macOS job of `CI` got no runner, and gets one after the first retry
- **THEN** the run ends as passed, after one retry

#### Scenario: A check that failed
- **WHEN** one job of the run failed, and another got no runner
- **THEN** nothing is run again

#### Scenario: A last job that sums up the others
- **WHEN** the macOS job got no runner, and the last job of `CI`, which waits for the others, failed because of it
- **THEN** the failed jobs are run again

#### Scenario: Stopped by hand
- **WHEN** a job was cancelled while it was on its runner
- **THEN** nothing is run again

#### Scenario: Never a runner
- **WHEN** the job gets no runner in three retries
- **THEN** the workflow fails, and says to run the jobs again later

### Requirement: What the title check refuses
The workflow of `github/pr-title` SHALL fail when the pull request's title is not a Conventional Commit, or has more than 72 characters. It SHALL NOT limit the length when Dependabot opened the pull request. It SHALL check again when the title is edited.

#### Scenario: Longest title allowed
- **WHEN** a title is a Conventional Commit of 72 characters
- **THEN** the check passes

#### Scenario: Title too long
- **WHEN** a title is a Conventional Commit of 73 characters
- **THEN** the check fails, and says the limit and the title's length

#### Scenario: Title of Dependabot
- **WHEN** Dependabot opened the pull request, and its title is a Conventional Commit of 90 characters
- **THEN** the check passes

#### Scenario: Not a Conventional Commit
- **WHEN** Dependabot opened the pull request, and its title is `Bump cobra`
- **THEN** the check fails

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
A release unit SHALL hold the files below, and exist when the first is there. `frip status` SHALL check nothing on GitHub for one.

- `release-swift`: `.github/workflows/release-swift.yml` and the folder `.github/scripts/release-swift/`
- `release-python`: `.github/workflows/release-python.yml` and `.github/scripts/release-python.sh`
- `release-extension`: `.github/workflows/release-extension.yml` and `.github/scripts/release-extension.sh`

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
