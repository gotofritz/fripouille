## MODIFIED Requirements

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

### Requirement: Review before writing
On a terminal, `frip update` without `--pr` SHALL show, for each instance, the units and first files it adds, by name, the files it replaces, and the other changes as a diff, and ask before creating its branch. Without a terminal, with or without `--pr`, it SHALL only print the plan unless `--yes` is given.

#### Scenario: Piped output
- **WHEN** the user runs `frip update | less` without `--yes`
- **THEN** the plan is printed and no branch or file is created

#### Scenario: Unit to add
- **WHEN** `a` lacks `agents/tdd`
- **THEN** the plan names the unit and its version, and does not print the whole of its files

### Requirement: What the pull request says
The pull request's title SHALL be the commit's subject. Its description SHALL list the updated units with their old and new versions, the added ones with their version, the first files, the files that are replaced or removed, the units recorded as not needed, those left out because of a conflict, and everything that is left for the user to do.

#### Scenario: Settings in the update
- **WHEN** the update of `a` includes `github/settings` 1 to 2
- **THEN** the description names both versions and says to read the Terraform plan before merging if it shows changes

#### Scenario: Lines for the Makefile
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk` and gets `make/common`
- **THEN** the description says to add that line on the branch before merging

### Requirement: One question for all pull requests
With `--pr` on a terminal, `frip update` SHALL show every instance's planned changes and then ask once, naming the repositories it will push to and saying which pull requests merge by themselves when their checks pass. `--yes` SHALL skip the question. When the answer is no, nothing SHALL be pushed, opened or merged.

#### Scenario: Agreeing once
- **WHEN** 13 instances have updates and the user answers yes
- **THEN** 13 pull requests are opened without another question

#### Scenario: Declining
- **WHEN** the user answers no
- **THEN** nothing is pushed and no pull request is opened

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

## ADDED Requirements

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
With a unit it adds, `frip update` SHALL add a first version of each file of the repository's own that the unit works through and that is not there, and never change one that is, but SHALL print the lines it lacks. A first `Makefile` SHALL have an `include` line for each unit, also those in a folder above, and above them a commented line for every setting an include cannot do without.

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
With `--pr`, frip SHALL leave a pull request open, and say why, when it adds a first file, puts a block in a file without one, replaces or removes a file that was not recorded, or leaves something for the user to do. Adding units or `not_needed` entries and writing the block of `tooling/dependabot` again SHALL NOT keep it open.

#### Scenario: Only shared files
- **WHEN** a pull request updates one unit and adds another that needs nothing else, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: First Makefile
- **WHEN** an update adds a first `Makefile`
- **THEN** the pull request stays open, and frip says that the `Makefile` is for the user to look at

#### Scenario: First block
- **WHEN** an update puts the block of `tooling/gitignore` in a `.gitignore` without it
- **THEN** the pull request stays open, as the user may have the same lines above or below

### Requirement: Settings in a pull request
When `github/settings` is among the updated units, the pull request's description SHALL say that merging applies the settings, and that the Terraform plan is to be read first if it shows changes.

#### Scenario: New version of the settings
- **WHEN** the update of `a` includes `github/settings` 1 to 2
- **THEN** the description says to read the Terraform plan before merging if it shows changes

## REMOVED Requirements

### Requirement: One open update at a time
**Reason**: There are no `frip/setup-` branches any more.
**Migration**: "One open pull request at a time", which has the new names.
