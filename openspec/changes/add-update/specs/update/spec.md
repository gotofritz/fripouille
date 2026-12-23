# Spec Delta

## Purpose

`frip update` brings the repositories frip knows to the hub's latest unit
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
For each instance in scope, `frip update` SHALL update every `managed` unit in its `synced` map whose version is older than the hub's latest. `seeded` and `local` units, and units not in `synced`, SHALL NOT be changed.

#### Scenario: Behind unit
- **WHEN** instance `a` is synced to version 3 of `make/cli/mk/go.mk` in `managed` mode and the latest is 4
- **THEN** `a`'s `mk/go.mk` is updated toward version 4

#### Scenario: Seeded unit
- **WHEN** instance `a` has `docs/readme` in `seeded` mode and a newer version exists
- **THEN** `a`'s README is not changed

### Requirement: Three-way merge
Each update SHALL merge from the instance's synced version (base) to the latest version (theirs) over the file at the instance's head commit (ours). A clean merge SHALL be applied and the unit's `synced` version set to the latest. A merge with conflicts SHALL NOT be applied: the unit SHALL be reported with its conflicting lines' locations and left at its synced version.

#### Scenario: Local edit survives
- **WHEN** instance `a` changed one target in `mk/go.mk` since version 3, and version 4 changed a different target
- **THEN** the updated file has both changes and `synced` records version 4

#### Scenario: Conflict
- **WHEN** instance `a` and version 4 changed the same lines of `mk/go.mk`
- **THEN** `mk/go.mk` is not changed for `a`, the conflict is reported, and `synced` stays at 3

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

### Requirement: Review before writing
On a terminal, `frip update` SHALL show each instance's planned changes as a diff and ask before creating its branch. Without a terminal, it SHALL only print the plan unless `--yes` is given.

#### Scenario: Piped output
- **WHEN** the user runs `frip update | less` without `--yes`
- **THEN** the plan is printed and no branch or file is created

### Requirement: Finding a version's content
frip SHALL read a version's content with `git show <commit>:<path>` from the instance it came from. When that instance's folder is missing, frip SHALL look for a clone of the same GitHub repository under the root. When no copy has the commit, frip SHALL re-point the version in the hub to the newest commit, in any instance, whose file has the same fingerprint, report the repair, and continue; when none exists, it SHALL skip that unit with a warning.

#### Scenario: Moved repository
- **WHEN** version 2 points at instance `old`, whose folder is gone, and a clone of the same repository exists under the root
- **THEN** frip reads version 2 from that clone

#### Scenario: Lost commit
- **WHEN** version 2's commit exists nowhere, but instance `b` has a commit whose file has version 2's fingerprint
- **THEN** the hub's version 2 is re-pointed to `b` and that commit, and a message reports the repair
