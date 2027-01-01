## MODIFIED Requirements

### Requirement: Who writes not_needed
The user SHALL write the `not_needed` entries. frip SHALL add one only when the user unticks a row in the list of `frip update`, on the branch or in the pull request it makes, or leaves a unit out of a repository that `frip new` makes, and SHALL never remove one.

#### Scenario: Unit set up elsewhere
- **WHEN** the user runs `frip update`, `frip provision`, `frip adopt` or `frip status` without unticking a row
- **THEN** no `not_needed` entry changes

#### Scenario: Left out of a new repository
- **WHEN** the user unticks `docs/license` in `frip new`
- **THEN** the new `.fripouille.yml` has `not_needed: { .: [docs/license] }`
