## ADDED Requirements

### Requirement: Units of a language
`frip setup github` SHALL leave out, without a note, a unit that belongs to a language none of the instance's components is in. When the unit is the one asked for, frip SHALL say that there is nothing to add. It SHALL never record such a unit as not needed.

#### Scenario: Everything the repository lacks
- **WHEN** a repository in Python only lacks every github unit, the store has them all, and the user runs `frip setup github`
- **THEN** `settings`, `pr-title` and `audit-python` are added, and neither Go unit is mentioned

#### Scenario: Asked for in another language
- **WHEN** the user runs `frip setup github audit-go` in a repository in Python only
- **THEN** frip says there is nothing to add and changes nothing

#### Scenario: In the list of repositories
- **WHEN** `api` is in Go, `shop` is in Python, both lack the unit, and the user runs `frip setup github audit-go --pr` in the root
- **THEN** `api` can be ticked, and `shop` is shown as having nothing to add
