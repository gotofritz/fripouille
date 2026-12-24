# adopt Specification

## Purpose

`frip adopt` lets a repository send an improved item, such as a make target,
back to the store as the new canonical version of its unit, keeping each
unit's history linear.

## Requirements

### Requirement: Adopt a target
`frip adopt <strand> <item>`, run inside an instance, SHALL make the committed text of that item (for `make`, a target), in the component holding the current folder (or `--component <path>`), the next version of its unit. It SHALL save that text and the hub in the store in one store commit, and SHALL record the version in the instance's `.fripouille.yml` under `synced`, leaving that change uncommitted.

#### Scenario: First version
- **WHEN** the user runs `frip adopt make test` at the root of go cli instance `fripouille` and the hub has no `make/go/cli/test`
- **THEN** the hub gets version 1 of `make/go/cli/test` pointing at fripouille's head commit, the store has `units/make/go/cli/test/1` with the committed target text, and `.fripouille.yml` records `version: 1` for component `.`

#### Scenario: Component from the folder
- **WHEN** the user runs `frip adopt make test` inside nutrisho's `extension` folder
- **THEN** the `test` target of component `extension` is adopted, as unit `make/typescript/browser-extension/test`

### Requirement: Only units can be adopted
`frip adopt` SHALL fail with a non-zero exit status, changing nothing, when the strand is not one frip has or has no units, the current folder is not inside an instance, the component has no such item, or the item is not required for the component.

#### Scenario: Unknown strand
- **WHEN** the user runs `frip adopt skill test` and frip has no `skill` strand
- **THEN** frip exits with a non-zero status naming `skill` and the strands it has, and nothing changes

#### Scenario: Local target
- **WHEN** the user runs `frip adopt make seed-db` and `seed-db` is a local target
- **THEN** frip exits with a non-zero status saying `seed-db` is local, and nothing changes

#### Scenario: No such target
- **WHEN** the user runs `frip adopt make deploy` and the component has no `deploy` target
- **THEN** frip exits with a non-zero status naming `deploy`, and nothing changes

### Requirement: Only committed content
`frip adopt` SHALL refuse, changing nothing, when the file holding the target has uncommitted changes or has never been committed.

#### Scenario: Uncommitted edit
- **WHEN** `Makefile`, which holds `test`, differs from its committed version
- **THEN** frip exits with a non-zero status asking the user to commit it first

### Requirement: Linear history
When the unit already has versions, `frip adopt` SHALL proceed only if the component's `synced` version of that unit is the latest one. Otherwise it SHALL refuse, changing nothing, and name the latest version to update to first.

#### Scenario: Behind the hub
- **WHEN** the hub's latest `make/go/cli/test` is version 4 and the component's `synced` version is 3
- **THEN** frip exits with a non-zero status saying to update to version 4 first

#### Scenario: Never synced
- **WHEN** the unit has versions, the component has no `synced` entry for it, and the target's fingerprint differs from the latest version
- **THEN** frip exits with a non-zero status saying to update to the latest version first

### Requirement: Same content is not a new version
When the target's fingerprint equals the latest version's, `frip adopt` SHALL NOT create a version, and SHALL record that version as the component's `synced` version.

#### Scenario: Already canonical
- **WHEN** the `test` target has the same fingerprint as version 4
- **THEN** the hub still ends at version 4 and `.fripouille.yml` records `version: 4`
