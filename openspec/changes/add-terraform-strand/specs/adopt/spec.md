# Spec Delta

## ADDED Requirements

### Requirement: Adopt a unit of the whole repository
`frip adopt terraform github-settings`, run anywhere inside an instance, SHALL adopt that instance's unit whichever component holds the current folder, and record it under component `.` in `synced`. `--component` with any other component SHALL be an error that changes nothing.

#### Scenario: From the infra folder
- **WHEN** the user runs `frip adopt terraform github-settings` in fripouille's `infra` folder, the hub has no version of the unit, and the unit's files are committed
- **THEN** the hub gets version 1 of `terraform/github-settings`, and `.fripouille.yml` records it for component `.`

#### Scenario: Workflow not committed
- **WHEN** `.github/workflows/terraform.yml` has uncommitted changes
- **THEN** frip exits with a non-zero status naming that file, and nothing changes

#### Scenario: Another setup
- **WHEN** the user runs it in an instance whose Terraform is in `terraform/github/`
- **THEN** frip exits with a non-zero status naming `infra/modules/repository/main.tf`, and nothing changes

## MODIFIED Requirements

### Requirement: Only committed content
`frip adopt` SHALL refuse, changing nothing, when any file of the unit has uncommitted changes, has been deleted without committing, or has never been committed.

#### Scenario: Uncommitted edit
- **WHEN** `mk/go.mk` differs from its committed version
- **THEN** frip exits with a non-zero status asking the user to commit it first

#### Scenario: New helper file
- **WHEN** `mk/go.mk` is committed and `mk/go/new.sh` has never been committed
- **THEN** frip exits with a non-zero status naming `mk/go/new.sh`, and nothing changes
