## ADDED Requirements

### Requirement: Required checks of a new settings file
When the default branch requires no check but `Conventional Commit title`, `frip setup github` SHALL fill in `required_checks` in `infra/main.tf` from the workflows that run on every pull request, without those that `frip status` never reports or that `not_required` lists. It SHALL name each job that has a plain name and no condition but `always()`. A comment SHALL name the jobs left out of a workflow it used. It SHALL NOT list the title check.

#### Scenario: Nothing required yet
- **WHEN** `podcast-creator`'s `main` requires no checks, `ci.yml` has the job `Build & Test` and `quality-check.yml` has `Lint` and `Test Coverage`
- **THEN** `required_checks` names the three

#### Scenario: Matrix
- **WHEN** a job is called `Build & Test (${{ matrix.os }})`
- **THEN** it is not in `required_checks`, and the comment names it, to add under the names that a pull request shows

#### Scenario: Some already required
- **WHEN** `main` requires `Lint` on GitHub, and `ci.yml` also has `Build & Test`
- **THEN** `required_checks` is `Lint` only, as on GitHub

#### Scenario: No workflows
- **WHEN** the repository has no workflow but the shared ones
- **THEN** `required_checks` is empty

## MODIFIED Requirements

### Requirement: Settings starter
`frip setup github` SHALL add `infra/main.tf`, which calls the unit's module with the repository's name and its description, topics, features, default branch and required checks as they are on GitHub (when none is required, see "Required checks of a new settings file"), and `infra/imports.tf`. When either file exists, or a committed Terraform file outside the unit's paths manages a `github_repository`, it SHALL add neither, and SHALL print their content and name the files to merge them with.

#### Scenario: No Terraform
- **WHEN** `podcast-creator` has no Terraform file
- **THEN** the branch has both starters, with the description GitHub has now

#### Scenario: Older single file
- **WHEN** `luthor` has `infra/repository.tf` with a `github_repository`
- **THEN** the branch has the unit and no `infra/main.tf`, and frip prints both starters and names `infra/repository.tf`
