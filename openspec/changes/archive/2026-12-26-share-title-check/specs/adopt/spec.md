# Spec Delta

## MODIFIED Requirements

### Requirement: Adopt a unit of the whole repository
`frip adopt github <name>`, run anywhere inside an instance, SHALL adopt that instance's github unit of that name whichever component holds the current folder, and record it under component `.` in `synced`. `--component` with any other component SHALL be an error that changes nothing. A name that is not a github unit SHALL be an error that lists the units there are.

#### Scenario: From the infra folder
- **WHEN** the user runs `frip adopt github settings` in fripouille's `infra` folder, the hub has no version of the unit, and the unit's files are committed
- **THEN** the hub gets version 1 of `github/settings`, and `.fripouille.yml` records it for component `.`

#### Scenario: Workflow not committed
- **WHEN** `.github/workflows/terraform.yml` has uncommitted changes and the user runs `frip adopt github settings`
- **THEN** frip exits with a non-zero status naming that file, and nothing changes

#### Scenario: Another setup
- **WHEN** the user runs `frip adopt github settings` in an instance whose Terraform is in `terraform/github/`
- **THEN** frip exits with a non-zero status naming `infra/modules/repository/main.tf`, and nothing changes

#### Scenario: Title check
- **WHEN** the user runs `frip adopt github pr-title` in fripouille, which has the workflow committed
- **THEN** the hub gets version 1 of `github/pr-title`, and `github/settings` is as it was

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt github ci`
- **THEN** frip exits with a non-zero status naming `pr-title` and `settings`, and nothing changes
