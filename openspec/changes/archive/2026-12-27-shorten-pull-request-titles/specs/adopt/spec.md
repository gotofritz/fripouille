# Spec Delta

## ADDED Requirements

### Requirement: Length of an adopt pull request's title
The title of the pull request that `frip adopt --pr` opens SHALL have at most 72 characters. It SHALL name the units with their versions, and the component when that is not the top folder. When that is longer than 72 characters, it SHALL give the number of units instead.

#### Scenario: Two units
- **WHEN** the pull request records version 1 of `make/go` and of `github/audit-go`
- **THEN** its title is `chore: frip adopt make/go v1, github/audit-go v1`

#### Scenario: Twelve units
- **WHEN** the pull request records twelve units
- **THEN** its title is `chore: frip adopt 12 units`, and its description lists the twelve with their versions
