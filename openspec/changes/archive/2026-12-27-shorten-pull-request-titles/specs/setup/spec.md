# Spec Delta

## ADDED Requirements

### Requirement: Length of a setup's subject
The subject of a commit that `frip setup` makes, with or without `--pr`, SHALL have at most 72 characters. It SHALL name the units it adds, or those it records as not needed, with the component when that is not the top folder. When that is longer than 72 characters, it SHALL give the number of units instead, or of files when it only adds starters.

#### Scenario: Names that fit
- **WHEN** `a` gets version 1 of `make/common` and version 2 of `make/go`
- **THEN** the subject is `chore: frip setup make: add make/common version 1 and make/go version 2`

#### Scenario: Too many to name
- **WHEN** `a` gets seven units of the agents strand with `--pr`
- **THEN** the pull request's title is `chore: frip setup agents: add 7 units`, and its description lists the seven with their versions

#### Scenario: Too many not needed
- **WHEN** a pull request records seven units of the agents strand as not needed
- **THEN** its title is `chore: frip setup agents: do without 7 units`, and its description names the seven
