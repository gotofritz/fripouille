# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Missing settings unit`
- TO: `### Requirement: Missing github units`

## MODIFIED Requirements

### Requirement: settings unit
The unit `github/settings` SHALL be made of these files of an instance, by path from its top folder: every file under `infra/modules/repository/`, and `infra/versions.tf`, `infra/.terraform.lock.hcl`, `infra/.gitignore`, `infra/README.md` and `.github/workflows/terraform.yml`. An instance SHALL have the unit when it has `infra/modules/repository/main.tf`. Every other Terraform file SHALL be the repository's own.

#### Scenario: Files of the unit
- **WHEN** an instance has the module, `infra/versions.tf`, `infra/main.tf`, `infra/imports.tf` and `.github/workflows/terraform.yml`
- **THEN** the unit holds the module, `infra/versions.tf` and the workflow, and neither `infra/main.tf` nor `infra/imports.tf`

#### Scenario: Module in another folder
- **WHEN** an instance has `terraform/github/modules/repository/main.tf` and nothing in `infra/`
- **THEN** it does not have the unit

### Requirement: Missing github units
`frip status` SHALL list each github unit, `settings` and `pr-title`, as missing from every instance that does not have it, under component `.`, when the hub has a version of that unit, whatever other files of the strand the instance has. An instance that declares a unit under `not_needed` SHALL NOT be reported as missing it.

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
- **WHEN** the hub has versions of both units, and `yarkie` has the settings and no `.github/workflows/pr-title.yml`
- **THEN** `yarkie` is reported as missing `pr-title` only

## ADDED Requirements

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
