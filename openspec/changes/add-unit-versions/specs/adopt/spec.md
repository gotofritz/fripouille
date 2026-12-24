# Spec Delta

## Purpose

`frip adopt` lets a repository send an improved file back to the store as the
new canonical version of its unit, keeping each unit's history linear.

## ADDED Requirements

### Requirement: Adopt a file
`frip adopt <file>`, run inside an instance, SHALL make the committed content of `<file>` the next version of its unit, saving that content and the hub in the store in one store commit, and SHALL record that version in the instance's `.fripouille.yml` under `synced`, leaving that change uncommitted. It SHALL fail with a non-zero exit status, changing nothing, when the current folder is not inside an instance or the file belongs to no strand.

#### Scenario: First version
- **WHEN** the user runs `frip adopt mk/go.mk` in cli instance `fripouille` and the hub has no `make/cli/mk/go.mk`
- **THEN** the hub gets version 1 of `make/cli/mk/go.mk` pointing at fripouille's head commit, the store has `units/make/cli/mk/go.mk/1` with the committed content, and `.fripouille.yml` records `version: 1`

#### Scenario: Not a strand file
- **WHEN** the user runs `frip adopt README.md` and no strand includes `README.md`
- **THEN** frip exits with a non-zero status naming `README.md`, and nothing changes

### Requirement: Only committed content
`frip adopt` SHALL refuse, changing nothing, when the file has uncommitted changes or has never been committed.

#### Scenario: Uncommitted edit
- **WHEN** `mk/go.mk` differs from its committed version
- **THEN** frip exits with a non-zero status asking the user to commit it first

### Requirement: Linear history
When the unit already has versions, `frip adopt` SHALL proceed only if the instance's `synced` version of that unit is the latest one. Otherwise it SHALL refuse, changing nothing, and name the latest version to update to first.

#### Scenario: Behind the hub
- **WHEN** the hub's latest `make/cli/mk/go.mk` is version 4 and the instance's `synced` version is 3
- **THEN** frip exits with a non-zero status saying to update to version 4 first

#### Scenario: Never synced
- **WHEN** the unit has versions and the instance has no `synced` entry for it, and the file's fingerprint differs from the latest version
- **THEN** frip exits with a non-zero status saying to update to the latest version first

### Requirement: Same content is not a new version
When the file's fingerprint equals the latest version's, `frip adopt` SHALL NOT create a version, and SHALL record that version as the instance's `synced` version.

#### Scenario: Already canonical
- **WHEN** `mk/go.mk` has the same fingerprint as version 4
- **THEN** the hub still ends at version 4 and `.fripouille.yml` records `version: 4`
