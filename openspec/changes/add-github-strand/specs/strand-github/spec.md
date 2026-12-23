# Spec Delta

## Purpose

The github strand tells the survey which files in a project configure GitHub
automation, so workflows and related settings can be compared across
repositories.

## ADDED Requirements

### Requirement: GitHub strand flag
`frip survey --github` SHALL survey the github strand. Combined with other strand flags, it SHALL survey the strands named.

#### Scenario: GitHub only
- **WHEN** the user runs `frip survey --github`
- **THEN** the report's `strands` is `[github]`

### Requirement: GitHub files
The github strand SHALL include `.github/workflows/*.yml` and `*.yaml`, `action.yml` and `action.yaml` anywhere under `.github/actions/`, `.github/dependabot.yml` or `.yaml`, and pull request templates: `.github/pull_request_template.md` (any letter case) `*.md` files under `.github/PULL_REQUEST_TEMPLATE/` (any letter case), every `.md`, `.yml` or `.yaml` file under `.github/ISSUE_TEMPLATE/` (any letter case), and `.github/CODEOWNERS`.

#### Scenario: Workflows and Dependabot
- **WHEN** a project has `.github/workflows/ci.yml`, `.github/workflows/release.yaml` and `.github/dependabot.yml`
- **THEN** its `github` strand lists all three files

#### Scenario: Local action
- **WHEN** a project has `.github/actions/setup/action.yml`
- **THEN** its `github` strand lists that file

#### Scenario: Pull request templates
- **WHEN** a project has `.github/PULL_REQUEST_TEMPLATE.md` and `.github/pull_request_template/feature.md`
- **THEN** its `github` strand lists both files

#### Scenario: Issue templates and code owners
- **WHEN** a project has `.github/ISSUE_TEMPLATE/bug.yml`, `.github/ISSUE_TEMPLATE/config.yml` and `.github/CODEOWNERS`
- **THEN** its `github` strand lists all three files

#### Scenario: Other files under .github
- **WHEN** a project has `.github/workflows/README.md` and `.github/FUNDING.yml`
- **THEN** neither file is listed under the `github` strand

### Requirement: Only the project's own .github folder
The github strand SHALL only look in the `.github` folder at the project root.

#### Scenario: Vendored repository files
- **WHEN** a project has `third_party/lib/.github/workflows/ci.yml`
- **THEN** that file is not listed
