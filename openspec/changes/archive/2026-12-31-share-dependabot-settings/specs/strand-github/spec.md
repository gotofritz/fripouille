# strand-github Delta

## MODIFIED Requirements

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
