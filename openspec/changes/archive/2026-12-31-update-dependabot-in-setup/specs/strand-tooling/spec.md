## MODIFIED Requirements

### Requirement: Dependabot block in status
`frip status` SHALL list `dependabot` as missing from a repository without the block that should have one and does not declare it under `not_needed`, whatever the store has, and as `behind` when the block is not what frip would write.

#### Scenario: New shared workflow
- **WHEN** `yarkie` receives another shared workflow in a way other than `frip setup` or `frip update`
- **THEN** `frip status` lists `dependabot` as `behind` until `frip update` has run
