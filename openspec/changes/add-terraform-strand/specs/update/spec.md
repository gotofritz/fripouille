# Spec Delta

## ADDED Requirements

### Requirement: Update of the GitHub settings unit
For `terraform/github-settings`, `frip update` SHALL write the unit's files at their paths from the instance's top folder, and SHALL NOT change `infra/main.tf`, `infra/imports.tf` or any other file outside the unit.

#### Scenario: New version of the module and workflow
- **WHEN** instance `a` is synced to version 1, has not edited the unit, and version 2 changes the module and the workflow
- **THEN** the new branch has both changes in one commit, and `a`'s `infra/main.tf` is as it was

#### Scenario: Conflict in the workflow
- **WHEN** `a` and version 2 changed the same line of the workflow, and version 2 also changed the module
- **THEN** neither is changed for `a`, and the conflict in `.github/workflows/terraform.yml` is reported

## MODIFIED Requirements

### Requirement: Three-way merge of a unit
Each update SHALL merge every file of the unit, by its path in the store's version, from the synced version (base) to the latest version (theirs) over the component's committed files (ours). A file changed on one side only SHALL take that side. A file changed on both sides SHALL be merged line by line. A clean unit SHALL be applied as a whole and its `synced` version set to the latest.

#### Scenario: Local edit survives
- **WHEN** `a` changed the `lint` recipe in `mk/go.mk` since version 3, and version 4 changed the comment above `test`
- **THEN** `a`'s `mk/go.mk` has both changes and `synced` records version 4

### Requirement: Include removed locally
When a component no longer has the main file of a synced unit (for `make`, `mk/<name>.mk`), `frip update` SHALL skip that unit with a warning naming the file, and continue with the others.

#### Scenario: Include removed locally
- **WHEN** `a/.` is synced to version 3 of `make/go` but `mk/go.mk` was deleted and committed
- **THEN** that unit is skipped for `a` with a warning naming `mk/go.mk`, and other units are updated
