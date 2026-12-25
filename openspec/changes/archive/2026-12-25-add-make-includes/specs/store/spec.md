# Spec Delta

## MODIFIED Requirements

### Requirement: Store is a git repository
The store SHALL be a git repository, created by `frip init`. frip SHALL commit every change it makes there with a message naming what changed, and SHALL NOT push or contact any remote.

#### Scenario: Registration committed
- **WHEN** `frip discover` registers project `a`
- **THEN** the store's last commit changes `hub.yml` to list `a`

#### Scenario: Every change committed
- **WHEN** `frip adopt make go` succeeds
- **THEN** the store has no uncommitted changes and its last commit message names the unit and its new version

### Requirement: Clean store before writing
frip SHALL check, before writing to the store, that the store has no uncommitted changes, and when it has, SHALL fail with a non-zero exit status naming the store, before changing anything.

#### Scenario: Hand-edited store
- **WHEN** the user edited `hub.yml` in the store without committing and runs `frip adopt make go`
- **THEN** frip exits with a non-zero status naming the store, and nothing changes
