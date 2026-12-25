# update Specification

## Purpose

`frip update` brings the repositories frip knows to the store's latest unit
versions with a 3-way merge, on a new branch, so local edits survive and
nothing the user has checked out changes.

## Requirements

### Requirement: Update scope
Run inside an instance, `frip update` SHALL update that instance only; run anywhere else, it SHALL update every instance under the root. `--here` and `--all` SHALL force either scope. frip SHALL print the scope it chose, with the instances it covers, before doing anything.

#### Scenario: Inside an instance
- **WHEN** the user runs `frip update` inside instance `yarkie`
- **THEN** only `yarkie` is updated and frip first prints that the scope is `yarkie`

#### Scenario: From the root
- **WHEN** the user runs `frip update` in `~/work`, which is not an instance
- **THEN** every instance under the root is considered

### Requirement: Units updated
For each instance in scope, `frip update` SHALL update every `managed` unit in each component's `synced` map whose version is older than the latest in the store. `seeded` and `local` units, and shared includes not in `synced`, SHALL NOT be changed.

#### Scenario: Behind unit
- **WHEN** component `a/.` is synced to version 3 of `make/go` in `managed` mode and the latest is 4
- **THEN** `a`'s `mk/go.mk` and its helper files are updated toward version 4

#### Scenario: Seeded unit
- **WHEN** component `a/.` has `make/common` in `seeded` mode and a newer version exists
- **THEN** `a`'s `mk/common.mk` and `mk/common/` are not changed

### Requirement: Three-way merge of a unit
Each update SHALL merge every file of the unit, by its path in the store's version, from the synced version (base) to the latest version (theirs) over the component's committed files (ours). A file changed on one side only SHALL take that side. A file changed on both sides SHALL be merged line by line. A clean unit SHALL be applied as a whole and its `synced` version set to the latest.

#### Scenario: Local edit survives
- **WHEN** `a` changed the `lint` recipe in `mk/go.mk` since version 3, and version 4 changed the comment above `test`
- **THEN** `a`'s `mk/go.mk` has both changes and `synced` records version 4

### Requirement: Helper files added and removed
A helper file that the latest version adds or removes SHALL be added to or removed from the component, unless the component changed it. Files of the component that no version of the unit has SHALL NOT be touched.

#### Scenario: Helper file added and removed
- **WHEN** version 4 adds `go/check-licenses.sh` and removes `go/old.sh`, which `a` has not changed
- **THEN** `a` gets `mk/go/check-licenses.sh` and loses `mk/go/old.sh`

#### Scenario: Local helper file kept
- **WHEN** `a` has `mk/go/local-notes.sh`, which no version of `make/go` has
- **THEN** the update leaves `mk/go/local-notes.sh` as it is

### Requirement: Conflicts leave the unit unchanged
When any file of a unit conflicts (the same lines changed on both sides, a file the component changed and the latest version removed, or a file both sides added with different content), `frip update` SHALL apply none of that unit's files, SHALL report each conflicting file with its conflicting lines' locations, and SHALL leave the unit at its synced version. Other units SHALL still be updated.

#### Scenario: Conflict
- **WHEN** `a` and version 4 changed the same line of `mk/go.mk`, and version 4 also changed `mk/go/check-coverage.sh`
- **THEN** neither file is changed for `a`, the conflict in `mk/go.mk` is reported, and `synced` stays at 3

#### Scenario: Removed file changed locally
- **WHEN** version 4 removes `go/old.sh` and `a` has edited `mk/go/old.sh`
- **THEN** the unit is reported as conflicting on `mk/go/old.sh` and nothing of it is changed

### Requirement: Include removed locally
When a component no longer has the main file of a synced unit (for `make`, `mk/<name>.mk`), `frip update` SHALL skip that unit with a warning naming the file, and continue with the others.

#### Scenario: Include removed locally
- **WHEN** `a/.` is synced to version 3 of `make/go` but `mk/go.mk` was deleted and committed
- **THEN** that unit is skipped for `a` with a warning naming `mk/go.mk`, and other units are updated

### Requirement: Changes land on a new branch
`frip update` SHALL commit each instance's changes, including its updated `.fripouille.yml`, to a new branch named `frip/update-<date>-<n>` created from the instance's head commit, and SHALL NOT change the branch, index or files the user has checked out. When `root_subpath` is set, it SHALL also add a worktree for that branch next to the instance's folder. frip SHALL NOT push or make network requests.

#### Scenario: Plain repository
- **WHEN** instance `a` without `root_subpath` gets one clean update
- **THEN** branch `frip/update-…` exists in `a` with one commit, and `a`'s checked-out branch, index and files are unchanged

#### Scenario: Worktree layout
- **WHEN** `root_subpath` is `main` and instance `p` at `p/main` gets an update
- **THEN** a worktree for the new branch exists at `p/frip-update-…`, and `p/main` is unchanged

#### Scenario: Nothing to update
- **WHEN** every managed unit of instance `a` is at the latest version
- **THEN** no branch is created for `a`

### Requirement: Uncommitted changes
`frip update` SHALL merge from the file at the instance's head commit, not the working file, and SHALL leave uncommitted changes in the instance as they are. For each file it updates whose working copy differs from the head commit, the plan SHALL say that the uncommitted changes are not included.

#### Scenario: Edit in progress
- **WHEN** instance `a` has an uncommitted edit in `mk/go.mk` and a newer version of `make/go` exists
- **THEN** the new branch's `mk/go.mk` is the merge from the committed file, `a`'s working `mk/go.mk` still has the edit, and the plan names `mk/go.mk` as having uncommitted changes not included

### Requirement: Review before writing
On a terminal, `frip update` SHALL show each instance's planned changes as a diff and ask before creating its branch. Without a terminal, it SHALL only print the plan unless `--yes` is given.

#### Scenario: Piped output
- **WHEN** the user runs `frip update | less` without `--yes`
- **THEN** the plan is printed and no branch or file is created

### Requirement: Version content from the store
frip SHALL read the base and latest versions' content from the store, never from the repositories the versions came from. When a version's content is missing from the store, or the fingerprint of its files does not match the hub's entry, frip SHALL skip that unit with a warning naming the unit and version, and continue with the others.

#### Scenario: Source repository gone
- **WHEN** version 3 of `make/go` came from instance `old`, whose folder no longer exists, and instance `a` is synced to version 3
- **THEN** `a` is updated using version 3's content from the store

#### Scenario: Damaged store
- **WHEN** the store's `units/make/go/3/` folder is missing
- **THEN** that unit is skipped for every instance with a warning naming it and version 3, and other units are updated

### Requirement: Update of the settings unit
For `github/settings`, `frip update` SHALL write the unit's files at their paths from the instance's top folder, and SHALL NOT change `infra/main.tf`, `infra/imports.tf` or any other file outside the unit.

#### Scenario: New version of the module and workflow
- **WHEN** instance `a` is synced to version 1, has not edited the unit, and version 2 changes the module and the workflow
- **THEN** the new branch has both changes in one commit, and `a`'s `infra/main.tf` is as it was

#### Scenario: Conflict in the workflow
- **WHEN** `a` and version 2 changed the same line of the workflow, and version 2 also changed the module
- **THEN** neither is changed for `a`, and the conflict in `.github/workflows/terraform.yml` is reported
