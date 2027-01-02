# Spec Delta

## ADDED Requirements

### Requirement: Store on a remote
When the store has a remote called `origin`, every command run with `--pr` that is not `--unattended` SHALL push the store's checked-out branch there when it has commits that `origin` lacks, those of earlier commands included. It SHALL NOT force the push. Without `origin`, frip SHALL NOT try to push.

#### Scenario: Version adopted
- **WHEN** the store has an `origin` and the user runs `frip adopt make go --pr`
- **THEN** the new version is on `origin` when the command ends

#### Scenario: Registered offline before
- **WHEN** `frip new` added `tool` to the hub, which pushes nothing, and the user then runs `frip update --pr`
- **THEN** the hub on `origin` lists `tool`

#### Scenario: No remote
- **WHEN** the store has no `origin` and the user runs `frip adopt make go --pr`
- **THEN** the version is saved in the store, and frip says nothing about a push

### Requirement: Store push that fails
When the store cannot be pushed, frip SHALL keep its commits, warn with the reason and the command that pushes it, and carry on. The exit status SHALL NOT change because of it.

#### Scenario: Remote is ahead
- **WHEN** `origin` has a commit that the store lacks, and the user runs `frip adopt make go --pr`
- **THEN** the version is saved and its pull request opened, `origin` is as it was, and a warning says that the store was not pushed

## MODIFIED Requirements

### Requirement: Store is a git repository
The store SHALL be a git repository, created by `frip init`. frip SHALL commit every change it makes there with a message naming what changed, and SHALL NOT contact a remote except to push, as "Store on a remote" says.

#### Scenario: Registration committed
- **WHEN** `frip discover` registers project `a`
- **THEN** the store's last commit changes `hub.yml` to list `a`

#### Scenario: Every change committed
- **WHEN** `frip adopt make go` succeeds
- **THEN** the store has no uncommitted changes and its last commit message names the unit and its new version
