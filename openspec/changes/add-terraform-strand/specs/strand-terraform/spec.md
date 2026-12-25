# Spec Delta

## Purpose

The terraform strand tells frip which files in an instance are Terraform
configuration, and finds the one piece of it that is versioned as a whole: the
repository's settings on GitHub, with the workflow that applies them.

## ADDED Requirements

### Requirement: Terraform strand flag
`frip status --terraform` SHALL report the terraform strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: Terraform only
- **WHEN** the user runs `frip status --terraform`
- **THEN** the report's `strands` is `[terraform]`

### Requirement: Terraform files
The terraform strand SHALL include every file ending in `.tf` or `.tfvars` and every `.terraform.lock.hcl`, anywhere in the instance outside the folders `frip status` skips, and every file of the `github-settings` unit.

#### Scenario: Configuration in infra
- **WHEN** an instance has `infra/main.tf`, `infra/.terraform.lock.hcl` and `.github/workflows/terraform.yml`
- **THEN** its `terraform` strand lists all three files

#### Scenario: Configuration in another folder
- **WHEN** an instance has `terraform/github/main.tf`
- **THEN** its `terraform` strand lists that file

#### Scenario: Other workflows
- **WHEN** an instance has `.github/workflows/ci.yml`
- **THEN** its `terraform` strand does not list that file

### Requirement: Terraform is only read
The terraform strand SHALL read files as plain text. No frip command that uses it SHALL run `terraform`, or contact a Terraform backend or registry.

#### Scenario: Remote state
- **WHEN** an instance's `infra/versions.tf` has a `cloud` block
- **THEN** `frip status` lists the file without making a network request

### Requirement: GitHub settings unit
The terraform strand SHALL have one unit, `terraform/github-settings`, made of these files of an instance, by path from its top folder: every file under `infra/modules/repository/`, and `infra/versions.tf`, `infra/.terraform.lock.hcl`, `infra/.gitignore`, `infra/README.md` and `.github/workflows/terraform.yml`. An instance SHALL have the unit when it has `infra/modules/repository/main.tf`. Every other Terraform file SHALL be the repository's own.

#### Scenario: Files of the unit
- **WHEN** an instance has the module, `infra/versions.tf`, `infra/main.tf`, `infra/imports.tf` and `.github/workflows/terraform.yml`
- **THEN** the unit holds the module, `infra/versions.tf` and the workflow, and neither `infra/main.tf` nor `infra/imports.tf`

#### Scenario: Module in another folder
- **WHEN** an instance has `terraform/github/modules/repository/main.tf` and nothing in `infra/`
- **THEN** it does not have the unit

### Requirement: Missing GitHub settings unit
`frip status` SHALL list `github-settings` as a missing unit of an instance, under component `.`, when the hub has a version of the unit, the instance has a `.tf` file anywhere, and it does not have the unit. An instance with no `.tf` file SHALL NOT be reported as missing it.

#### Scenario: Older single-file setup
- **WHEN** the hub has a version of the unit and `luthor` has `infra/repository.tf` and no `infra/modules/repository/main.tf`
- **THEN** `luthor` is reported as missing `github-settings`

#### Scenario: No Terraform
- **WHEN** the hub has a version of the unit and `yarkie` has no `.tf` file
- **THEN** nothing is reported as missing from `yarkie`'s terraform strand
