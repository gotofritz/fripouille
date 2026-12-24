# Spec Delta

## Purpose

`frip update` brings the repositories frip knows to the store's latest unit
versions with a 3-way merge, on a new branch, so local edits survive and
nothing the user has checked out changes.

## ADDED Requirements

### Requirement: Update scope
Run inside an instance, `frip update` SHALL update that instance only; run anywhere else, it SHALL update every instance under the root. `--here` and `--all` SHALL force either scope. frip SHALL print the scope it chose, with the instances it covers, before doing anything.

#### Scenario: Inside an instance
- **WHEN** the user runs `frip update` inside instance `yarkie`
- **THEN** only `yarkie` is updated and frip first prints that the scope is `yarkie`

#### Scenario: From the root
- **WHEN** the user runs `frip update` in `~/work`, which is not an instance
- **THEN** every instance under the root is considered

### Requirement: Units updated
For each instance in scope, `frip update` SHALL update every `managed` unit in each component's `synced` map whose version is older than the latest in the store. `seeded` and `local` units, and required targets not in `synced`, SHALL NOT be changed.

#### Scenario: Behind unit
- **WHEN** component `a/.` is synced to version 3 of `make/go/cli/test` in `managed` mode and the latest is 4
- **THEN** `a`'s `test` target is updated toward version 4

#### Scenario: Seeded unit
- **WHEN** component `a/.` has `make/go/cli/help` in `seeded` mode and a newer version exists
- **THEN** `a`'s `help` target is not changed

### Requirement: Three-way merge of a target
Each update SHALL merge the unit's text from the component's synced version (base) to the latest version (theirs) over the target's block in the committed file that holds it (ours), and SHALL replace only that block in the file, leaving every other line of the file as it is. A clean merge SHALL be applied and the unit's `synced` version set to the latest. A merge with conflicts SHALL NOT be applied: the unit SHALL be reported with its conflicting lines' locations and left at its synced version.

#### Scenario: Local edit survives
- **WHEN** `a` added a recipe line to its `test` target since version 3, and version 4 changed the comment above `test`
- **THEN** `a`'s `test` target has both changes, its other targets are unchanged, and `synced` records version 4

#### Scenario: Conflict
- **WHEN** `a` and version 4 changed the same recipe line of `test`
- **THEN** `a`'s Makefile is not changed for `test`, the conflict is reported, and `synced` stays at 3

### Requirement: Target removed locally
When the component no longer has a synced unit's target, `frip update` SHALL skip that unit with a warning naming the target, and continue with the others.

#### Scenario: Target removed locally
- **WHEN** `a` is synced to version 3 of `make/go/cli/test` but its Makefiles no longer define `test`
- **THEN** that unit is skipped for `a` with a warning naming `test`, and other units are updated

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
- **WHEN** instance `a` has an uncommitted edit in its `Makefile` and a newer version of `make/go/cli/test` exists
- **THEN** the new branch's `Makefile` is the merge into the committed file, `a`'s working `Makefile` still has the edit, and the plan names `Makefile` as having uncommitted changes not included

### Requirement: Review before writing
On a terminal, `frip update` SHALL show each instance's planned changes as a diff and ask before creating its branch. Without a terminal, it SHALL only print the plan unless `--yes` is given.

#### Scenario: Piped output
- **WHEN** the user runs `frip update | less` without `--yes`
- **THEN** the plan is printed and no branch or file is created

### Requirement: Version content from the store
frip SHALL read the base and latest versions' content from the store, never from the repositories the versions came from. When a version's content is missing from the store, or its fingerprint does not match the hub's entry, frip SHALL skip that unit with a warning naming the unit and version, and continue with the others.

#### Scenario: Source repository gone
- **WHEN** version 3 of `make/go/cli/test` came from instance `old`, whose folder no longer exists, and instance `a` is synced to version 3
- **THEN** `a` is updated using version 3's content from the store

#### Scenario: Damaged store
- **WHEN** the store's `units/make/go/cli/test/3` is missing
- **THEN** that unit is skipped for every instance with a warning naming it and version 3, and other units are updated
