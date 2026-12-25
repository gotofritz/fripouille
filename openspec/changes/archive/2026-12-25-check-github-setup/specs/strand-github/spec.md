# Spec Delta

## ADDED Requirements

### Requirement: What the settings unit needs on GitHub
The github strand SHALL state what `github/settings` needs on GitHub to work: the Actions variables `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`, the Actions secrets `TF_API_TOKEN` and `TF_GITHUB_TOKEN`, all on the repository, and a successful run of `terraform.yml` started by a push.

#### Scenario: Names used by the workflow
- **WHEN** the unit's `.github/workflows/terraform.yml` is read
- **THEN** the variables and secrets it uses are the four the strand states

## MODIFIED Requirements

### Requirement: Files are only read
The github strand SHALL read files as plain text. No frip command that uses it SHALL run `terraform`, or contact a Terraform backend or registry.

#### Scenario: Remote state
- **WHEN** an instance's `infra/versions.tf` has a `cloud` block
- **THEN** `frip status` lists the file without contacting HCP Terraform
