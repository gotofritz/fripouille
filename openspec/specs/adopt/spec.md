# adopt Specification

## Purpose

`frip adopt` lets a repository send an improved unit, such as a shared make include,
back to the store as the new canonical version of it, keeping each
unit's history linear.

## Requirements

### Requirement: Only units can be adopted
`frip adopt` SHALL fail with a non-zero exit status, changing nothing, when the strand is not one frip has or has no units, the current folder is not inside an instance, the name is not one a unit of that strand can have, or the component does not hold that unit.

#### Scenario: Unknown strand
- **WHEN** the user runs `frip adopt skill test` and frip has no `skill` strand
- **THEN** frip exits with a non-zero status naming `skill` and the strands it has, and nothing changes

#### Scenario: Local target
- **WHEN** the user runs `frip adopt make seed-db`, naming a target of its `Makefile`
- **THEN** frip exits with a non-zero status saying that `seed-db` is not a shared include and that includes are named `common` or after a language, and nothing changes

#### Scenario: No such target
- **WHEN** the user runs `frip adopt make go` and the component has no `mk/go.mk`
- **THEN** frip exits with a non-zero status naming `mk/go.mk`, and nothing changes

### Requirement: Only committed content
Without `--pr`, `frip adopt` SHALL refuse, changing nothing, when any file of the unit has uncommitted changes, has been deleted without committing, or has never been committed.

#### Scenario: Uncommitted edit
- **WHEN** `mk/go.mk` differs from its committed version
- **THEN** frip exits with a non-zero status asking the user to commit it first

#### Scenario: New helper file
- **WHEN** `mk/go.mk` is committed and `mk/go/new.sh` has never been committed
- **THEN** frip exits with a non-zero status naming `mk/go/new.sh`, and nothing changes

### Requirement: Linear history
When the unit already has versions, `frip adopt` SHALL proceed only if the component's `synced` version of that unit is the latest one. Otherwise it SHALL refuse, changing nothing, and name the latest version to update to first.

#### Scenario: Behind the hub
- **WHEN** the hub's latest `make/go` is version 4 and the component's `synced` version is 3
- **THEN** frip exits with a non-zero status saying to update to version 4 first

#### Scenario: Never synced
- **WHEN** the unit has versions, the component has no `synced` entry for it, and its fingerprint differs from the latest version
- **THEN** frip exits with a non-zero status saying to update to the latest version first

### Requirement: Same content is not a new version
When the unit's fingerprint in the component equals the latest version's, `frip adopt` SHALL NOT create a version, and SHALL record that version as the component's `synced` version.

#### Scenario: Already canonical
- **WHEN** `mk/go.mk` and its helper files have the same fingerprint as version 4
- **THEN** the hub still ends at version 4 and `.fripouille.yml` records `version: 4`

### Requirement: Adopt a shared include
`frip adopt <strand> <name>`, run inside an instance, SHALL make the committed content of that unit (for `make`, a shared include with its helper files), in the component holding the current folder (or `--component <path>`), the unit's next version. It SHALL save that content and the hub in the store in one store commit. Without `--pr` it SHALL record the version in the instance's `.fripouille.yml` under `synced`, leaving that change uncommitted.

#### Scenario: First version
- **WHEN** the user runs `frip adopt make go` at the root of go cli instance `fripouille`, which has `mk/go.mk` and `mk/go/check-coverage.sh`, and the hub has no `make/go`
- **THEN** the hub gets version 1 of `make/go` pointing at fripouille's head commit, the store has both files under `units/make/go/1/`, and `.fripouille.yml` records `version: 1` for component `.`

#### Scenario: Component from the folder
- **WHEN** the user runs `frip adopt make typescript` inside nutrisho's `extension` folder, a component with `mk/typescript.mk`
- **THEN** `extension/mk/typescript.mk` is adopted, as unit `make/typescript`

### Requirement: Adopt a unit of the whole repository
`frip adopt github <name>`, run anywhere inside an instance, SHALL adopt that instance's github unit of that name whichever component holds the current folder, and record it under component `.` in `synced`. `--component` with any other component SHALL be an error that changes nothing. A name that is not a github unit SHALL be an error that lists the units there are.

#### Scenario: From the infra folder
- **WHEN** the user runs `frip adopt github settings` in fripouille's `infra` folder, the hub has no version of the unit, and the unit's files are committed
- **THEN** the hub gets version 1 of `github/settings`, and `.fripouille.yml` records it for component `.`

#### Scenario: Workflow not committed
- **WHEN** `.github/workflows/terraform.yml` has uncommitted changes and the user runs `frip adopt github settings`
- **THEN** frip exits with a non-zero status naming that file, and nothing changes

#### Scenario: Another setup
- **WHEN** the user runs `frip adopt github settings` in an instance whose Terraform is in `terraform/github/`
- **THEN** frip exits with a non-zero status naming `infra/modules/repository/main.tf`, and nothing changes

#### Scenario: Title check
- **WHEN** the user runs `frip adopt github pr-title` in fripouille, which has the workflow committed
- **THEN** the hub gets version 1 of `github/pr-title`, and `github/settings` is as it was

#### Scenario: Not a unit
- **WHEN** the user runs `frip adopt github ci`
- **THEN** frip exits with a non-zero status naming `pr-title` and `settings`, and nothing changes

### Requirement: Several units at once
`frip adopt` SHALL take either a strand and a name, or one or more unit keys written `<strand>/<name>`. With several keys it SHALL check every unit before it writes anything, SHALL adopt none when one is refused, and SHALL save all the new versions in one store commit.

#### Scenario: Two strands
- **WHEN** the user runs `frip adopt make/go github/audit-go` in an instance that has both units committed, and the hub has version 2 of `make/go` and none of `github/audit-go`
- **THEN** the store gets one commit with version 3 of `make/go` and version 1 of `github/audit-go`, and `.fripouille.yml` records both

#### Scenario: One refused
- **WHEN** the user runs `frip adopt make/go github/audit-go` and the instance has no `.github/workflows/audit-go.yml`
- **THEN** frip exits with a non-zero status naming that file, and neither the store nor `.fripouille.yml` changes

#### Scenario: Mixed forms
- **WHEN** the user runs `frip adopt make go github/audit-go`
- **THEN** frip exits with a non-zero status showing both ways to name units, and nothing changes

### Requirement: Adopting from GitHub's default branch
With `--pr`, `frip adopt` SHALL fetch the instance's default branch from GitHub and take from that commit the units' content, the components and the `synced` versions, and SHALL record that commit in the hub. It SHALL NOT change the instance's branches, index or files. The rules for linear history and for content that is not new SHALL apply to what that commit has.

#### Scenario: Another branch checked out
- **WHEN** the user runs `frip adopt make go --pr` with a feature branch checked out that has edits to other files, and `mk/go.mk` is the same there as on GitHub's `main`
- **THEN** the new version has `main`'s `mk/go.mk` and names `main`'s commit, and the checked-out branch and the edits are as they were

#### Scenario: Behind on GitHub
- **WHEN** `.fripouille.yml` on GitHub's `main` says version 1 of `make/go` and the hub's latest is version 2, with other content
- **THEN** frip exits with a non-zero status saying to update to version 2 first, and nothing changes

#### Scenario: Version there but not recorded
- **WHEN** `mk/go.mk` on GitHub's `main` is the same as the latest version, 2, and `.fripouille.yml` there says version 1
- **THEN** no version is created, and the pull request records version 2

#### Scenario: Already recorded
- **WHEN** GitHub's `main` has the content of the latest version and records it
- **THEN** frip says that there is nothing to adopt, opens nothing, and exits with status zero

### Requirement: Local copy that differs
With `--pr`, `frip adopt` SHALL compare the files of each unit in the instance's folder with those on GitHub's default branch. When they differ, it SHALL change nothing and exit with a non-zero status, naming the unit's files that differ and saying to get the edit merged first, or to pull when the folder is behind.

#### Scenario: Edit not pushed
- **WHEN** the user commits an edit to `mk/go.mk` without pushing it, and runs `frip adopt make go --pr`
- **THEN** frip exits with a non-zero status naming `mk/go.mk`, and nothing changes

#### Scenario: Edit not committed
- **WHEN** `mk/go.mk` has uncommitted edits and the user runs `frip adopt make go --pr`
- **THEN** frip exits with a non-zero status naming `mk/go.mk`, and nothing changes

### Requirement: The adopt pull request
With `--pr`, `frip adopt` SHALL save the new versions in the store, and then push one commit that changes only `.fripouille.yml`, on a new branch `frip/adopt-<date>-<n>`, open a pull request from it into the default branch and print its address. The title SHALL be the commit's subject, and the description SHALL list the units with their versions.

#### Scenario: One unit
- **WHEN** the user runs `frip adopt make go --pr` and agrees
- **THEN** the store has the new version, one pull request records it

#### Scenario: Several units
- **WHEN** the user runs `frip adopt make/go github/audit-go --pr` and agrees
- **THEN** one pull request records both versions

### Requirement: Merging an adopt pull request
frip SHALL set the pull request to merge under the same rules as an update's, without waiting for a Terraform plan, SHALL print what becomes of it, and SHALL say to pull once it is merged.

#### Scenario: Required checks
- **WHEN** `main` requires the check `CI passed`
- **THEN** the pull request merges by itself after `CI passed` succeeds, and stays open if it fails

#### Scenario: Settings
- **WHEN** the user runs `frip adopt github settings --pr` and agrees
- **THEN** the pull request changes only `.fripouille.yml`, and no Terraform plan is waited for

#### Scenario: No required checks
- **WHEN** `main` requires no checks
- **THEN** the pull request stays open, and frip says that it is for the user to merge

### Requirement: One question before adopting with a pull request
With `--pr` on a terminal, `frip adopt` SHALL show each unit with its new version and how its content differs from the latest one, and then ask once, before it changes the store. `--yes` SHALL skip the question. When the answer is no, or there is neither a terminal nor `--yes`, nothing SHALL be saved, pushed or opened. Without `--pr`, `frip adopt` SHALL NOT ask.

#### Scenario: Declining
- **WHEN** the user answers no
- **THEN** the store has no new version and no pull request is opened

#### Scenario: No terminal
- **WHEN** a script runs `frip adopt make go --pr` without a terminal and without `--yes`
- **THEN** frip prints the plan, says that nothing was written, and changes nothing

### Requirement: One open pull request at a time
With `--pr`, when the repository has an open pull request from one of its own `frip/adopt-`, `frip/update-`, `frip/provision-`, `frip/discover-` or `frip/forget-` branches, `frip adopt` SHALL change nothing, print its address and exit with a non-zero status.

#### Scenario: Update still open
- **WHEN** the repository has an open pull request from `frip update --pr` and the user runs `frip adopt make go --pr`
- **THEN** frip prints that pull request's address, and the store has no new version

#### Scenario: Registration still open
- **WHEN** the repository has an open pull request from `frip discover --pr` and the user runs `frip adopt make go --pr`
- **THEN** frip prints that pull request's address, and the store has no new version

### Requirement: Failures after the version is saved
With `--pr`, when the push or the pull request fails, `frip adopt` SHALL keep the version in the store, give the reason, say that running the command again opens the pull request, and exit with a non-zero status. When the push succeeded, it SHALL print the address where the user can open the pull request.

#### Scenario: Push refused, then run again
- **WHEN** GitHub refuses the push after version 3 is saved, and the user later runs the same command again
- **THEN** the hub still ends at version 3, and the pull request records version 3

### Requirement: What an adopt pull request needs
With `--pr`, `frip adopt` SHALL change nothing and exit with a non-zero status, saying what to do, when there is no GitHub `origin`, `gh` is missing or signed out, or GitHub's default branch has no `.fripouille.yml`.

#### Scenario: Not signed in
- **WHEN** `gh` has no login
- **THEN** frip says to run `gh auth login`, and the store has no new version

### Requirement: Length of an adopt pull request's title
The title of the pull request that `frip adopt --pr` opens SHALL have at most 72 characters. It SHALL name the units with their versions, and the component when that is not the top folder. When that is longer than 72 characters, it SHALL give the number of units instead.

#### Scenario: Two units
- **WHEN** the pull request records version 1 of `make/go` and of `github/audit-go`
- **THEN** its title is `chore: frip adopt make/go v1, github/audit-go v1`

#### Scenario: Twelve units
- **WHEN** the pull request records twelve units
- **THEN** its title is `chore: frip adopt 12 units`, and its description lists the twelve with their versions
