## MODIFIED Requirements

### Requirement: One open pull request at a time
With `--pr`, when the repository has an open pull request from one of its own `frip/adopt-`, `frip/update-`, `frip/provision-`, `frip/discover-` or `frip/forget-` branches, `frip adopt` SHALL change nothing, print its address and exit with a non-zero status.

#### Scenario: Update still open
- **WHEN** the repository has an open pull request from `frip update --pr` and the user runs `frip adopt make go --pr`
- **THEN** frip prints that pull request's address, and the store has no new version

#### Scenario: Registration still open
- **WHEN** the repository has an open pull request from `frip discover --pr` and the user runs `frip adopt make go --pr`
- **THEN** frip prints that pull request's address, and the store has no new version
