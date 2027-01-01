## MODIFIED Requirements

### Requirement: One open setup at a time
With `--pr`, `frip setup` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/setup-`, `frip/update-`, `frip/adopt-`, `frip/discover-` or `frip/forget-` branch of that same repository, and SHALL print its address.

#### Scenario: Run twice
- **WHEN** the user runs `frip setup github --pr` again before merging `a`'s pull request
- **THEN** `a` is skipped with the address of the open one

#### Scenario: Adopt still open
- **WHEN** `a` has an open pull request from `frip adopt --pr` and the user runs `frip setup github --pr`
- **THEN** `a` is skipped with the address of that pull request

#### Scenario: Registration still open
- **WHEN** `a` has an open pull request from `frip discover --pr` and the user runs `frip setup github --pr`
- **THEN** `a` is skipped with the address of that pull request
