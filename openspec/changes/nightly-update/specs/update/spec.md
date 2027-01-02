# Spec Delta

## ADDED Requirements

### Requirement: Unattended update
`frip update --unattended` SHALL do what `frip update --pr --yes` does for every instance in the hub, whatever folder it runs in, and never ask, also on a terminal. It SHALL NOT change the store. It SHALL be refused together with `--here` or `--component`.

#### Scenario: In a job
- **WHEN** `a` and `b` are behind on `make/go`, and a job runs `frip update --unattended`
- **THEN** each gets a pull request, and those that may merge by themselves are set to

#### Scenario: One unit
- **WHEN** a job runs `frip update agents htmx --unattended`
- **THEN** only `agents/htmx` is updated or added

#### Scenario: One repository only
- **WHEN** the user runs `frip update --here --unattended`
- **THEN** frip refuses and changes nothing

### Requirement: Unattended update without local folders
With `--unattended`, frip SHALL find each instance by its GitHub name in the hub and work on a clone that it makes for the run and deletes at the end. It SHALL NOT read or need the folders in the hub. An instance without a GitHub name SHALL be skipped with a warning, which does not change the exit status.

#### Scenario: Another machine
- **WHEN** the hub says that `a` is `me/a` at `/Users/me/work/a`, and the job's machine has no such folder
- **THEN** `a` gets its pull request, and no clone is left when frip ends

#### Scenario: Not on GitHub
- **WHEN** the hub has no GitHub name for `notes`
- **THEN** `notes` is skipped with a warning, and the others are updated

#### Scenario: Clone refused
- **WHEN** the job's login may not read `me/b`
- **THEN** `b` is reported with the reason, the others are updated, and the exit status is not zero

### Requirement: Conflicts in an unattended update
With `--unattended`, frip SHALL exit with a non-zero status when a unit conflicts, after it has dealt with every instance.

#### Scenario: Conflict at night
- **WHEN** `make/go` conflicts in `a`, and `b` can be updated
- **THEN** `b` gets its pull request, the conflict in `a` is reported, and the exit status is not zero

### Requirement: Outdated pull requests are replaced
With `--unattended`, when the repository's open pull request is from a `frip/update-` branch, frip SHALL leave it when it still offers the same units at the same versions. Otherwise it SHALL open a new one, then close the old one with a comment naming the new, and delete its branch. When nothing is left to update, it SHALL only close and delete. One that is set to merge SHALL also be replaced when the default branch has moved since.

#### Scenario: Newer version
- **WHEN** `a` has an open pull request for version 4 of `make/go`, and the latest is 5
- **THEN** `a` has one open pull request, for version 5, and the old one names it in a comment

#### Scenario: Waiting for the user
- **WHEN** `a`'s open pull request adds a first `Makefile`, offers what frip would offer now, and `a`'s `main` has moved
- **THEN** it stays as it is

#### Scenario: Stuck behind main
- **WHEN** `a`'s open pull request is set to merge, and `a`'s `main` has moved since
- **THEN** it is replaced by one that starts from the new `main`

#### Scenario: Updated by other means
- **WHEN** the user has updated `a` to the latest versions in a pull request of their own
- **THEN** frip closes the open one and opens none

#### Scenario: New one fails
- **WHEN** the new pull request cannot be opened
- **THEN** the old one stays open, and the exit status is not zero

### Requirement: Pull requests the user has added to
With `--unattended`, frip SHALL leave an open pull request whose branch has any commit besides the one frip made, and SHALL print its address and say why.

#### Scenario: Lines added by hand
- **WHEN** the user added the `include` line to the `Makefile` on the branch of `a`'s open pull request, and a newer version exists
- **THEN** the pull request and its branch stay as they are

### Requirement: Closed pull requests are not offered again
With `--unattended`, when the newest pull request from a `frip/update-` branch of a repository was closed without being merged, and it offered the same units at the same versions as frip would now, frip SHALL open none, and say how to get it with `frip update --pr`. Without `--unattended`, a closed pull request SHALL NOT matter.

#### Scenario: Declined
- **WHEN** the user closed `a`'s pull request for version 4 of `make/go` yesterday, and 4 is still the latest
- **THEN** the job opens none for `a`

#### Scenario: Next version
- **WHEN** version 5 is there the day after
- **THEN** the job opens a pull request for it

#### Scenario: Asked for
- **WHEN** the user runs `frip update --pr` in `a` after closing it
- **THEN** a new pull request is opened

## MODIFIED Requirements

### Requirement: One open pull request at a time
With `--pr`, `frip update` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/update-`, `frip/provision-`, `frip/adopt-`, `frip/discover-` or `frip/forget-` branch of that same repository, and SHALL print that pull request's address. With `--unattended`, one from a `frip/update-` branch is dealt with as "Outdated pull requests are replaced" says instead.

#### Scenario: Run twice
- **WHEN** the user runs `frip update --pr` again before merging `a`'s pull request
- **THEN** `a` is skipped with the address of the open pull request, and no second one is opened

#### Scenario: Provision still open
- **WHEN** `a` has an open pull request from `frip provision --pr` and the user runs `frip update --pr`
- **THEN** `a` is skipped with the address of that pull request

#### Scenario: Adopt still open
- **WHEN** `a` has an open pull request from `frip adopt --pr` and the user runs `frip update --pr` in the root
- **THEN** `a` is skipped with the address of that pull request, and the instances that are behind get theirs

#### Scenario: Registration still open
- **WHEN** `a` has an open pull request from `frip discover --pr` and the user runs `frip update --pr`
- **THEN** `a` is skipped with the address of that pull request
