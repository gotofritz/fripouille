# Spec Delta

## MODIFIED Requirements

### Requirement: Units a repository does not need
A repository's `.fripouille.yml` SHALL accept a `not_needed` map from component path to a list of unit keys and required targets. It declares that the component does without those units on purpose. A key that is neither a unit nor a required target of any strand SHALL be a warning, and SHALL otherwise be ignored. When the component holds a unit it declares as not needed, `frip status` SHALL warn, naming both, and report the unit as if it were not declared.

#### Scenario: Declared
- **WHEN** `.fripouille.yml` has `not_needed: { .: [github/settings] }`
- **THEN** component `.` is recorded as not needing that unit

#### Scenario: Declared and present
- **WHEN** component `.` declares `make/go` as not needed and has `mk/go.mk`
- **THEN** `frip status` warns that `make/go` is declared as not needed but is there, and reports its version state

#### Scenario: Misspelt unit
- **WHEN** `not_needed` lists `github/setings`
- **THEN** a warning names it as neither a unit nor a required target, and the rest of the file is used

#### Scenario: Changed mind
- **WHEN** the user deletes the entry
- **THEN** the next `frip status` lists the unit as missing again

## ADDED Requirements

### Requirement: Required targets a component does not need
Under `not_needed`, a required target SHALL be written `<strand>/<target>`, such as `make/test`. It declares that the component does without the target on purpose. When the component has a target it declares as not needed, `frip status` SHALL warn, naming both, and report the target as if it were not declared.

#### Scenario: Required target declared
- **WHEN** `.fripouille.yml` has `not_needed: { .: [make/test] }`
- **THEN** no warning says that `make/test` is not a unit

#### Scenario: Target that is not required
- **WHEN** `not_needed` lists `make/deploy`
- **THEN** a warning names it as neither a unit nor a required target

#### Scenario: Declared target that is there
- **WHEN** component `.` declares `make/test` as not needed and its `Makefile` defines `test`
- **THEN** `frip status` warns that `make/test` is declared as not needed but is there, and lists the target as usual
