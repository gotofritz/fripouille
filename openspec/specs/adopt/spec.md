# adopt Specification

## Purpose

`frip adopt` lets a repository send an improved unit, such as a shared make include,
back to the store as the new canonical version of it, keeping each
unit's history linear.

## Requirements

### Requirement: Only units can be adopted
`frip adopt` SHALL fail with a non-zero exit status, changing nothing, when the strand is not one frip has or has no units, the current folder is not inside an instance, the name is not one a unit of that strand can have, or the component does not hold that unit.

#### Scenario: Unknown strand
- **WHEN** the user runs `frip adopt skill test` and frip has no `skill` strand
- **THEN** frip exits with a non-zero status naming `skill` and the strands it has, and nothing changes

#### Scenario: Local target
- **WHEN** the user runs `frip adopt make seed-db`, naming a target of its `Makefile`
- **THEN** frip exits with a non-zero status saying that `seed-db` is not a shared include and that includes are named `common` or after a language, and nothing changes

#### Scenario: No such target
- **WHEN** the user runs `frip adopt make go` and the component has no `mk/go.mk`
- **THEN** frip exits with a non-zero status naming `mk/go.mk`, and nothing changes

### Requirement: Only committed content
`frip adopt` SHALL refuse, changing nothing, when any file of the unit has uncommitted changes, has been deleted without committing, or has never been committed.

#### Scenario: Uncommitted edit
- **WHEN** `mk/go.mk` differs from its committed version
- **THEN** frip exits with a non-zero status asking the user to commit it first

#### Scenario: New helper file
- **WHEN** `mk/go.mk` is committed and `mk/go/new.sh` has never been committed
- **THEN** frip exits with a non-zero status naming `mk/go/new.sh`, and nothing changes

### Requirement: Linear history
When the unit already has versions, `frip adopt` SHALL proceed only if the component's `synced` version of that unit is the latest one. Otherwise it SHALL refuse, changing nothing, and name the latest version to update to first.

#### Scenario: Behind the hub
- **WHEN** the hub's latest `make/go` is version 4 and the component's `synced` version is 3
- **THEN** frip exits with a non-zero status saying to update to version 4 first

#### Scenario: Never synced
- **WHEN** the unit has versions, the component has no `synced` entry for it, and its fingerprint differs from the latest version
- **THEN** frip exits with a non-zero status saying to update to the latest version first

### Requirement: Same content is not a new version
When the unit's fingerprint in the component equals the latest version's, `frip adopt` SHALL NOT create a version, and SHALL record that version as the component's `synced` version.

#### Scenario: Already canonical
- **WHEN** `mk/go.mk` and its helper files have the same fingerprint as version 4
- **THEN** the hub still ends at version 4 and `.fripouille.yml` records `version: 4`

### Requirement: Adopt a shared include
`frip adopt <strand> <name>`, run inside an instance, SHALL make the committed content of that unit (for `make`, a shared include with its helper files), in the component holding the current folder (or `--component <path>`), the unit's next version. It SHALL save that content and the hub in the store in one store commit, and SHALL record the version in the instance's `.fripouille.yml` under `synced`, leaving that change uncommitted.

#### Scenario: First version
- **WHEN** the user runs `frip adopt make go` at the root of go cli instance `fripouille`, which has `mk/go.mk` and `mk/go/check-coverage.sh`, and the hub has no `make/go`
- **THEN** the hub gets version 1 of `make/go` pointing at fripouille's head commit, the store has both files under `units/make/go/1/`, and `.fripouille.yml` records `version: 1` for component `.`

#### Scenario: Component from the folder
- **WHEN** the user runs `frip adopt make typescript` inside nutrisho's `extension` folder, a component with `mk/typescript.mk`
- **THEN** `extension/mk/typescript.mk` is adopted, as unit `make/typescript`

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
