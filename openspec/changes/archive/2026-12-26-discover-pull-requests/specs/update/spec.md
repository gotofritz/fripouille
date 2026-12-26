# update Delta

## MODIFIED Requirements

### Requirement: One open update at a time
With `--pr`, `frip update` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/update-`, `frip/setup-`, `frip/adopt-` or `frip/discover-` branch of that same repository, and SHALL print that pull request's address.

#### Scenario: Run twice
- **WHEN** the user runs `frip update --pr` again before merging `a`'s pull request
- **THEN** `a` is skipped with the address of the open pull request, and no second one is opened

#### Scenario: Setup still open
- **WHEN** `a` has an open pull request from `frip setup --pr` and the user runs `frip update --pr`
- **THEN** `a` is skipped with the address of that pull request

#### Scenario: Adopt still open
- **WHEN** `a` has an open pull request from `frip adopt --pr` and the user runs `frip update --pr` in the root
- **THEN** `a` is skipped with the address of that pull request, and the instances that are behind get theirs

#### Scenario: Registration still open
- **WHEN** `a` has an open pull request from `frip discover --pr` and the user runs `frip update --pr`
- **THEN** `a` is skipped with the address of that pull request
