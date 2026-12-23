# Spec Delta

## Purpose

The terraform strand tells the survey which files in a project are Terraform
configuration, wherever the project keeps them, so Terraform setups can be
compared across repositories.

## ADDED Requirements

### Requirement: Terraform strand flag
`frip survey --terraform` SHALL survey the terraform strand. Combined with other strand flags, it SHALL survey the strands named.

#### Scenario: Terraform only
- **WHEN** the user runs `frip survey --terraform`
- **THEN** the report's `strands` is `[terraform]`

### Requirement: Terraform files
The terraform strand SHALL include every file ending in `.tf`, `.tf.json` or `.tfvars`, and every `.terraform.lock.hcl`, anywhere in the project outside the directories the survey skips.

#### Scenario: Configuration in infra
- **WHEN** a project has `infra/main.tf`, `infra/versions.tf` and `infra/.terraform.lock.hcl`
- **THEN** its `terraform` strand lists all three files

#### Scenario: Configuration in a nested folder
- **WHEN** a project has `terraform/github/main.tf`
- **THEN** its `terraform` strand lists `terraform/github/main.tf`

#### Scenario: Provider cache is skipped
- **WHEN** a project has `infra/.terraform/modules/x/main.tf`
- **THEN** that file is not listed

### Requirement: Terraform directories
The terraform strand SHALL also report the sorted list of directories, relative to the project root, that directly contain its files.

#### Scenario: Two configurations
- **WHEN** a project has `infra/main.tf` and `infra/modules/repository/main.tf`
- **THEN** its `terraform` strand reports directories `infra` and `infra/modules/repository`

### Requirement: Terraform is only read
The terraform strand SHALL NOT run `terraform` or contact any Terraform backend or registry.

#### Scenario: Remote backend
- **WHEN** a project's Terraform uses an HCP Terraform `cloud` block
- **THEN** the survey lists its files without any network request
