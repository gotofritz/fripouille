# Spec Delta

## MODIFIED Requirements

### Requirement: Files are only read
The github strand SHALL read files as plain text. No frip command SHALL run `terraform` or contact a Terraform registry, and only `frip setup github` SHALL contact HCP Terraform, never to read or change state.

#### Scenario: Remote state
- **WHEN** an instance's `infra/versions.tf` has a `cloud` block
- **THEN** `frip status` lists the file without contacting HCP Terraform
