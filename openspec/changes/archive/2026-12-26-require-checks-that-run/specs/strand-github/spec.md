## ADDED Requirements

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
