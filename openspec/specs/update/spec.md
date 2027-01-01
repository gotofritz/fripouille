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
For each instance in scope, `frip update` SHALL update every `managed` unit in each component's `synced` map whose version is older than the latest in the store, and add the units that are missing, as "Units added" says. `seeded` and `local` units, and shared includes not in `synced`, SHALL NOT be changed.

#### Scenario: Behind unit
- **WHEN** component `a/.` is synced to version 3 of `make/go` in `managed` mode and the latest is 4
- **THEN** `a`'s `mk/go.mk` and its helper files are updated toward version 4

#### Scenario: Seeded unit
- **WHEN** component `a/.` has `make/common` in `seeded` mode and a newer version exists
- **THEN** `a`'s `mk/common.mk` and `mk/common/` are not changed

#### Scenario: Both in one commit
- **WHEN** `a` is behind on `make/go` and lacks `tooling/golangci-lint`, and the user runs `frip update --pr` in it and agrees
- **THEN** `a` gets one pull request with one commit, which updates the one and adds the other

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
Without `--pr`, `frip update` SHALL commit each instance's changes, including its updated `.fripouille.yml`, to a new branch named `frip/update-<date>-<n>` created from the instance's head commit, and SHALL NOT change the branch, index or files the user has checked out. When `root_subpath` is set, it SHALL also add a worktree for that branch next to the instance's folder. Without `--pr`, frip SHALL NOT push or make network requests.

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
`frip update` SHALL merge from the committed file, not the working file (at the instance's head commit, or with `--pr` at the commit it starts from), and SHALL leave uncommitted changes in the instance as they are. Without `--pr`, for each file it updates whose working copy differs from the head commit, the plan SHALL say that the uncommitted changes are not included.

#### Scenario: Edit in progress
- **WHEN** instance `a` has an uncommitted edit in `mk/go.mk` and a newer version of `make/go` exists
- **THEN** the new branch's `mk/go.mk` is the merge from the committed file, `a`'s working `mk/go.mk` still has the edit, and the plan names `mk/go.mk` as having uncommitted changes not included

### Requirement: Review before writing
On a terminal, `frip update` without `--pr` SHALL show, for each instance, the units and first files it adds, by name, the files it replaces, and the other changes as a diff, and ask before creating its branch. Without a terminal, with or without `--pr`, it SHALL only print the plan unless `--yes` is given.

#### Scenario: Piped output
- **WHEN** the user runs `frip update | less` without `--yes`
- **THEN** the plan is printed and no branch or file is created

#### Scenario: Unit to add
- **WHEN** `a` lacks `agents/tdd`
- **THEN** the plan names the unit and its version, and does not print the whole of its files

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

### Requirement: Pull requests start from GitHub's default branch
With `--pr`, `frip update` SHALL fetch each instance's default branch from GitHub and plan the update from that commit, including the instance's `synced` versions, instead of from the instance's head commit. It SHALL NOT change the instance's branches, index or files, and SHALL NOT make a local branch or worktree.

#### Scenario: Local main is behind
- **WHEN** `a`'s local `main` is three commits behind GitHub's and the user runs `frip update --pr`
- **THEN** the pull request's branch starts from GitHub's `main`, and `a`'s local `main` is still three commits behind

#### Scenario: Work in progress on another branch
- **WHEN** `a` has a feature branch checked out, with uncommitted edits
- **THEN** the pull request has only the update, and the checked-out branch and the edits are as they were

#### Scenario: Already updated on GitHub
- **WHEN** `a`'s local `.fripouille.yml` says version 1 and GitHub's `main` says version 2, the latest
- **THEN** there is nothing to update for `a`

### Requirement: Opening the pull requests
With `--pr`, `frip update` SHALL push each instance's update to GitHub as one commit on a new branch `frip/update-<date>-<n>`, never changing a branch that exists there, and SHALL open a pull request from it into the default branch and print its address.

#### Scenario: One pull request per repository
- **WHEN** `a` and `b` are behind on `github/settings`, and the user runs `frip update --pr` in the root and agrees
- **THEN** each has one new pull request on GitHub from `frip/update-<date>-1`, and frip prints both addresses

#### Scenario: Only conflicts
- **WHEN** every unit `a` is behind on conflicts
- **THEN** the conflicts are reported and nothing is pushed or opened for `a`

### Requirement: What the pull request says
The pull request's title SHALL be the commit's subject. Its description SHALL list the updated units with their old and new versions, the added ones with their version, the first files, the files that are replaced or removed, the units recorded as not needed, those left out because of a conflict, and everything that is left for the user to do.

#### Scenario: Settings in the update
- **WHEN** the update of `a` includes `github/settings` 1 to 2
- **THEN** the description names both versions and says to read the Terraform plan before merging if it shows changes

#### Scenario: Lines for the Makefile
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk` and gets `make/common`
- **THEN** the description says to add that line on the branch before merging

### Requirement: Merging when the checks pass
With `--pr`, frip SHALL set each pull request it opened to be squash-merged once the checks that the default branch requires pass, provided its latest commit is still the one frip pushed. When the default branch requires no checks, or GitHub refuses, frip SHALL leave the pull request open and say why. frip SHALL NOT wait for those checks, and SHALL NOT get around a rule of the repository.

#### Scenario: Required checks
- **WHEN** `a`'s update is of `make/go` and `a`'s `main` requires the check `CI passed`
- **THEN** the pull request merges by itself after `CI passed` succeeds, and stays open if it fails

#### Scenario: No required checks
- **WHEN** `b`'s `main` requires no checks
- **THEN** `b`'s pull request stays open, and frip says that it is for the user to merge

### Requirement: Merging a settings update
When a pull request changes files of `github/settings`, frip SHALL first wait for its Terraform plan, for at most five minutes in all, and SHALL set it to merge only when the plan succeeded and says that there are no changes. When reading a plan fails, frip SHALL try again, up to three times in a row. In every other case, including a plan frip still cannot read, frip SHALL leave the pull request open, say why, and print the address of the plan when there is one.

#### Scenario: Plan without changes
- **WHEN** the plan of `a`'s pull request says `No changes`
- **THEN** the pull request is set to merge when `a`'s required checks pass

#### Scenario: Plan with changes
- **WHEN** the plan of `b`'s pull request would change a ruleset
- **THEN** the pull request stays open, and frip prints the address of the plan

#### Scenario: Plan not finished
- **WHEN** five minutes pass and `c`'s plan is still waiting to run
- **THEN** `c`'s pull request stays open and frip says that its plan has not finished

#### Scenario: Plan out of reach at first
- **WHEN** reading the finished plan of `e`'s pull request fails twice, and the third time it says `No changes`
- **THEN** the pull request is set to merge when `e`'s required checks pass

#### Scenario: Only the version number changes
- **WHEN** `d` already has the content of version 2, so the update only records the version in `.fripouille.yml`
- **THEN** no plan is waited for, and the pull request is treated as one without settings

### Requirement: One question for all pull requests
With `--pr` on a terminal, `frip update` SHALL show every instance's planned changes and then ask once, naming the repositories it will push to and saying which pull requests merge by themselves when their checks pass. `--yes` SHALL skip the question. When the answer is no, nothing SHALL be pushed, opened or merged.

#### Scenario: Agreeing once
- **WHEN** 13 instances have updates and the user answers yes
- **THEN** 13 pull requests are opened without another question

#### Scenario: Declining
- **WHEN** the user answers no
- **THEN** nothing is pushed and no pull request is opened

### Requirement: Failures while opening pull requests
With `--pr`, an instance that cannot be fetched, pushed or given a pull request SHALL be reported with the reason while the others continue, and frip SHALL then exit with a non-zero status. When the push succeeded but the pull request could not be opened, frip SHALL print the address where the user can open it.

#### Scenario: One push refused
- **WHEN** GitHub refuses the push for `a` and `b` can be updated
- **THEN** `b` gets its pull request, `a` is reported with the reason, and the exit status is not zero

#### Scenario: Pull request not opened
- **WHEN** the push for `a` succeeds and opening the pull request fails
- **THEN** frip names the pushed branch and prints the address where a pull request can be opened from it

### Requirement: What pull requests need
With `--pr`, frip SHALL stop before planning and say how to fix it when `gh` is missing or not signed in. An instance without a GitHub origin, or whose default branch on GitHub has no `.fripouille.yml`, SHALL be skipped with a warning, which does not change the exit status.

#### Scenario: Not signed in
- **WHEN** `gh` has no login
- **THEN** frip says to run `gh auth login`, and nothing is fetched or pushed

#### Scenario: Repository elsewhere
- **WHEN** `c` has no GitHub origin
- **THEN** `c` is skipped with a warning and the others get their pull requests

#### Scenario: Not registered on GitHub
- **WHEN** `a`'s `.fripouille.yml` was never pushed
- **THEN** `a` is skipped, and frip says to commit and push `.fripouille.yml` first

### Requirement: Reporting each pull request
With `--pr`, `frip update` SHALL print, for each repository in turn, the address of the pull request it opened and, on the next line, `✅ merges when its checks pass`, or that it is left open and why. For one that has to wait for its Terraform plan, that line SHALL say so, and frip SHALL report the result, naming the repository, after it has opened all of them.

#### Scenario: Several repositories
- **WHEN** `a`'s `main` requires a check, `b`'s requires none, and both get a pull request
- **THEN** the line under `a`'s address is `✅ merges when its checks pass`, and the line under `b`'s, before anything about another repository, that it is for the user to merge

#### Scenario: Waiting for a plan
- **WHEN** the updates of `a` and `b` change `github/settings`
- **THEN** both are opened before frip waits for a plan, and each result names its repository

#### Scenario: One fails
- **WHEN** `a`'s pull request cannot be opened and `b`'s can
- **THEN** `a`'s line gives the reason, and `b`'s address and outcome follow

### Requirement: Length of an update's subject
The subject of a commit that `frip update` makes, with or without `--pr`, SHALL have at most 72 characters. It SHALL name the units with their new versions, the added ones apart from the updated ones, and the component when that is not the top folder, or the units it records as not needed when it does nothing else. When that is longer than 72 characters, it SHALL give the numbers of units instead, or of files when it only adds first files.

#### Scenario: One unit updated
- **WHEN** `a` is updated from version 3 to 4 of `make/go`
- **THEN** the subject is `chore: frip update make/go to v4`

#### Scenario: Too many updates to name
- **WHEN** nine units of `a` are updated with `--pr`, and a tenth has a conflict
- **THEN** the pull request's title is `chore: frip update 9 units`, and its description lists the nine with their old and new versions, and the one left out

#### Scenario: One unit added
- **WHEN** `a` only gets version 2 of `make/go`
- **THEN** the subject is `chore: frip update: add make/go v2`

#### Scenario: Some of each
- **WHEN** `a` gets seven new units and five are updated
- **THEN** the subject is `chore: frip update: add 7 units, update 5`

### Requirement: Update of a computed block
`frip update` SHALL write the block of `tooling/dependabot` again when it is not what frip works out for the repository as the update leaves it, after the other units, and add it where it is missing. When limited to another strand or to a unit, it SHALL only write a block that is there, and only when it changes other files. It SHALL change nothing outside the block, and show the difference before it writes. It SHALL NOT merge edits made inside the block.

#### Scenario: New component
- **WHEN** a repository with the block gets a component `ui` with a `package.json`, and the user runs `frip update`
- **THEN** the block on the new branch has an entry for `npm` in `/ui`, and the rest of the file is as it was

#### Scenario: Edited block
- **WHEN** the user changed `weekly` to `daily` inside the block, and runs `frip update`
- **THEN** the difference shows `daily` going back to `weekly` before frip asks

#### Scenario: Up to date
- **WHEN** the block is what frip works out
- **THEN** `frip update` does not list it

#### Scenario: Another shared workflow
- **WHEN** `podcast-creator` has the block and lacks `github/retry`, and the user runs `frip update github --pr`
- **THEN** the pull request adds `retry.yml` and puts it under `exclude-paths` in the block

#### Scenario: Another strand, nothing to do
- **WHEN** the block is behind, and the user runs `frip update make` where no include is missing or behind
- **THEN** there is nothing to update

### Requirement: One open pull request at a time
With `--pr`, `frip update` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/update-`, `frip/provision-`, `frip/adopt-`, `frip/discover-` or `frip/forget-` branch of that same repository, and SHALL print that pull request's address.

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

### Requirement: Units added
`frip update` SHALL add, in the store's latest version, every unit that `frip status` reports as missing from a component and the store has, with the first files of "First files", and record it under `synced`. It SHALL leave alone a unit declared as not needed, and say nothing about one that the store lacks. When a unit it adds or updates makes another one missing, it SHALL add that one in the same commit.

#### Scenario: New to frip
- **WHEN** a Go instance has only code, the store has every unit, and the user runs `frip update` and agrees
- **THEN** one branch has the units of all strands, and once it is merged `frip status` reports only `github/settings` as missing

#### Scenario: Unit adopted today
- **WHEN** `tooling/ruff` is new in the store, three of 14 instances are in Python, and the user runs `frip update --pr` in the root and agrees
- **THEN** the three get a pull request that adds it, and nothing says that the others lack it

#### Scenario: Job on macOS
- **WHEN** an update gives a repository its first workflow with a job on macOS, and the store has `github/retry`
- **THEN** the same commit adds `github/retry`

#### Scenario: Not needed in one component
- **WHEN** `server` and `tools` lack `tooling/ruff`, and `tools` declares it as not needed
- **THEN** only `server` gets it

### Requirement: Part of an update
`frip update <strand> [<unit>]` SHALL update and add only the units of that strand, or only the one named, and `--component` only those of one component. A unit that is a block belongs to component `.`, whatever folder the user is in. `--component` SHALL be refused when the scope is every instance.

#### Scenario: One strand
- **WHEN** `a` lacks `agents/tdd` and is behind on `make/go`, and the user runs `frip update agents`
- **THEN** only `agents/tdd` is added

#### Scenario: One unit everywhere
- **WHEN** some instances lack `github/pr-title` and others have an older version, and the user runs `frip update github pr-title --pr` in the root and agrees
- **THEN** each of them gets a pull request for that unit only

#### Scenario: One component
- **WHEN** the user runs `frip update tooling --component server` in `nutrisho`
- **THEN** only units of `server` are added or updated

#### Scenario: Another language
- **WHEN** the user runs `frip update github audit-go` in a repository in Python only
- **THEN** frip says there is nothing to update and changes nothing

### Requirement: Repositories without the settings
`frip update` SHALL NOT add `github/settings` or its first files, and SHALL NOT look for an HCP Terraform login. When an instance lacks the unit and does not declare it as not needed, frip SHALL say once, naming each such repository, to run `frip provision` in it. That SHALL NOT change the exit status. Once the unit is recorded, it is updated like any other.

#### Scenario: Not provisioned yet
- **WHEN** `new-tool` lacks `github/settings` and two other units, and the user runs `frip update --pr` in it
- **THEN** the pull request adds the two, and frip says to run `frip provision` for the settings

#### Scenario: Asked for by name
- **WHEN** the user runs `frip update github settings` in `new-tool`
- **THEN** frip changes nothing, and says to run `frip provision`

### Requirement: Refused updates
`frip update` SHALL change nothing, say what to do and exit with a non-zero status when the strand, unit or component is unknown, the store has no version of the unit named, or the one instance in scope declares that unit as not needed.

#### Scenario: Unknown unit
- **WHEN** the user runs `frip update github ci`
- **THEN** frip refuses and names the units there are

#### Scenario: Declared as not needed
- **WHEN** `a` declares `github/retry` under `not_needed` and the user runs `frip update github retry` in it
- **THEN** frip refuses and names that entry

### Requirement: Order of the components
`frip update` SHALL start with the outer folders, and SHALL NOT add a unit to a component when a component folder above it has that unit or gets it in the same run. It SHALL add `make/common` to a component without a `Makefile` only when it has code in a language the store has an include for, or when `--component` names it. Wherever frip names a unit that is not for component `.`, it SHALL name the component.

#### Scenario: Component in a component
- **WHEN** an instance has the Python components `.` and `tools`, neither with `tooling/ruff`, and the user runs `frip update`
- **THEN** `.` gets it, `tools` does not, and `frip status` lists it as missing from neither

#### Scenario: Make without code
- **WHEN** an instance has no code but Terraform in `infra`, no `Makefile`, and the store has no `make/terraform`
- **THEN** `frip update make` has nothing to add, and `frip update make --component .` adds `make/common` and a first `Makefile`

### Requirement: First files
With a unit it adds, `frip update` SHALL add a first version of each file of the repository's own that the unit works through and that is not there, and never change one that is, but SHALL print the lines it lacks. The imports of an `AGENTS.md` are the exception: `frip update` adds them, as the agents strand says. A first `Makefile` SHALL have an `include` line for each unit, also those in a folder above, and above them a commented line for every setting an include cannot do without.

#### Scenario: Setting needed
- **WHEN** `mk/go.mk` has `BIN ?= $(error BIN is not set...)` and there is no `Makefile`
- **THEN** the new `Makefile` has a commented `BIN` line above `include mk/go.mk`

#### Scenario: Makefile there
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk` and gets `make/common`
- **THEN** its `Makefile` is unchanged and frip prints that line

#### Scenario: Include from above
- **WHEN** the top folder has `mk/common.mk`, and the Python component `tools` has no `Makefile` and no `mk/`
- **THEN** the first `Makefile` of `tools` has `include ../mk/common.mk` and `include mk/python.mk`, and `tools` gets no `mk/common.mk`

### Requirement: Files that are there and not recorded
When an instance has the files of a github, agents, docs or tooling unit with no `synced` entry, `frip update` SHALL put the store's latest version in their place and record it, naming the files that change before it asks. It SHALL leave alone a shared include that is not recorded, and say how to record it with `frip adopt`, and a licence. `github/settings` is for `frip provision`.

#### Scenario: Own title check
- **WHEN** `griot` has its own `.github/workflows/pr-title.yml`, not recorded, and the user runs `frip update --pr` in it
- **THEN** the pull request replaces the file and records the unit, and stays open for the user

#### Scenario: Same content
- **WHEN** the files that are there are the same as the latest version
- **THEN** only `.fripouille.yml` changes

#### Scenario: Keeping its own
- **WHEN** `griot` declares `github/pr-title` under `not_needed`
- **THEN** its own file is left alone

#### Scenario: Include not recorded
- **WHEN** a component has `mk/go.mk` and no `synced` entry for it
- **THEN** frip leaves it alone and says to record it with `frip adopt make go`

### Requirement: Choosing what is added
On a terminal and without `--yes`, when there is something to add, `frip update` SHALL first list every instance in scope, with what it updates, what it adds, or why there is nothing to do. Each unit or document to add SHALL have a numbered checkbox, ticked at first, and nothing else SHALL have one. The prompt SHALL say `(run with --yes to skip this step)`. When there is nothing to add, there SHALL be no list.

#### Scenario: Updates and additions
- **WHEN** `a` is behind on `make/go` and lacks `github/retry`, and `b` is only behind on `make/go`
- **THEN** the list has one checkbox, for `github/retry` in `a`, and shows the updates of both without one

#### Scenario: One repository
- **WHEN** the user runs `frip update` in `a`, which lacks two units
- **THEN** the list has the two, and frip asks about the branch after it

#### Scenario: Only updates
- **WHEN** no instance in scope lacks anything
- **THEN** there is no list, and frip goes on to the plan

### Requirement: Ticking and unticking
In the list, entering numbers SHALL tick or untick those rows, the name of a repository all of its rows, and `all` and `none` every one. Enter alone SHALL go on. After each change frip SHALL show the list again, where an unticked row says that the unit is recorded as not needed. Ending the input SHALL change nothing.

#### Scenario: One unticked
- **WHEN** the user enters the number of `github/retry` in `a`
- **THEN** its row says that `a` will record it as not needed

#### Scenario: A whole repository
- **WHEN** `blog` lacks five units and the user enters `blog`
- **THEN** the five are unticked

#### Scenario: Not in the list
- **WHEN** the user enters `99` or `blgo`
- **THEN** no checkbox changes, frip says what can be entered, and asks again

### Requirement: Unticked means not needed
For an unticked row, `frip update` SHALL add the unit or document to `not_needed` of the component that lacks it, in the same commit as the instance's other changes, and keep the comments and entries that are there. It SHALL leave any files of that unit as they are. An instance with nothing else to change SHALL get a commit with only that.

#### Scenario: Update and not needed
- **WHEN** `a` is behind on `make/go`, and the user unticks `github/retry` and agrees
- **THEN** `a` gets one commit that updates `make/go` and records `github/retry` as not needed

#### Scenario: Next time
- **WHEN** that commit is merged and the user runs `frip update` again
- **THEN** `github/retry` is not in the list

#### Scenario: Two components
- **WHEN** `nutrisho` lacks `tooling/ruff` in `server` and `tooling/eslint` in `extension`, and the user unticks both
- **THEN** the first is recorded under `server`, and the second under `extension`

### Requirement: Merging an update that adds
With `--pr`, frip SHALL leave a pull request open, and say why, when it adds a first file, puts a block in a file without one, replaces or removes a file that was not recorded, or leaves something for the user to do. Adding units, `not_needed` entries or imports in `AGENTS.md`, and writing the block of `tooling/dependabot` again SHALL NOT keep it open.

#### Scenario: Only shared files
- **WHEN** a pull request updates one unit and adds another that needs nothing else, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: First Makefile
- **WHEN** an update adds a first `Makefile`
- **THEN** the pull request stays open, and frip says that the `Makefile` is for the user to look at

#### Scenario: First block
- **WHEN** an update puts the block of `tooling/gitignore` in a `.gitignore` without it
- **THEN** the pull request stays open, as the user may have the same lines above or below

#### Scenario: Import in AGENTS.md
- **WHEN** an update adds `agents/cli` and its import in `AGENTS.md`, nothing else is left to do, and `main` requires the check `qa`
- **THEN** the pull request merges by itself after `qa` succeeds

### Requirement: Settings in a pull request
When `github/settings` is among the updated units, the pull request's description SHALL say that merging applies the settings, and that the Terraform plan is to be read first if it shows changes.

#### Scenario: New version of the settings
- **WHEN** the update of `a` includes `github/settings` 1 to 2
- **THEN** the description says to read the Terraform plan before merging if it shows changes
