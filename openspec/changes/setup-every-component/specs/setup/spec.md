## ADDED Requirements

### Requirement: Components of a tooling setup
`frip setup tooling` SHALL work on every component of an instance, whatever the current folder is, or on `--component` alone. It SHALL start with the outer folders, and SHALL NOT add a unit to a component when a component folder above it gets that unit in the same run. It SHALL put everything in one commit.

#### Scenario: Every component
- **WHEN** `nutrisho` has the Python component `server` without `ruff`, and the browser extension `extension` without `eslint`, and the user runs `frip setup tooling` in `server`
- **THEN** one branch adds `ruff` to `server` and `eslint` to `extension`

#### Scenario: One component only
- **WHEN** the user runs `frip setup tooling --component server` in that instance
- **THEN** only files in `server` are added

#### Scenario: Component in a component
- **WHEN** an instance has the Python components `.` and `tools`, neither with `ruff`, and the user runs `frip setup tooling`
- **THEN** `.` gets `ruff` and `tools` does not, and `frip status` lists it as missing from neither

### Requirement: Component names in a tooling setup
The list of repositories, the question and the pull request's text SHALL name the component of every tooling unit that is not for `.`.

#### Scenario: Named in the list
- **WHEN** `yarkie` lacks `ruff` in `tools` and the user runs `frip setup tooling --pr` in the root
- **THEN** its row says `adds tooling/ruff in tools`

### Requirement: Tooling not needed in a component
`frip setup tooling` SHALL leave out, with a note, a unit that a component declares under `not_needed`, and still add it to the others. In a repository that is unticked, each unit SHALL be recorded under `not_needed` of the component that lacks it.

#### Scenario: Not needed in one component
- **WHEN** `server` and `tools` lack `ruff`, and `tools` declares `tooling/ruff` as not needed
- **THEN** `server` gets it, and a note says that it is left out of `tools`

#### Scenario: Unticked with two components
- **WHEN** `nutrisho` lacks `ruff` in `server` and `eslint` in `extension`, and the user unticks it
- **THEN** its pull request records `tooling/ruff` as not needed under `server`, and `tooling/eslint` under `extension`

## MODIFIED Requirements

### Requirement: Files land on a new branch
Without `--pr`, `frip setup` SHALL commit the units' files and starters, with the versions recorded under `synced`, to a new branch `frip/setup-<strand>` (`frip/setup-<strand>-<component>` when it works on one component other than `.`) made from the instance's head commit, with a worktree when `root_subpath` is set. It SHALL NOT change what is checked out, push, or run anything from the repository. When the branch exists, it SHALL add no files and name the branch.

#### Scenario: Current after the merge
- **WHEN** the branch is merged
- **THEN** `frip status` reports the units as `current`

#### Scenario: Older files at the unit's paths
- **WHEN** `miyagi` lacks the settings unit and has an older `infra/versions.tf`
- **THEN** the branch replaces it, and the question names it

#### Scenario: Branch exists
- **WHEN** `frip/setup-github` exists and is not merged
- **THEN** no second branch is made, and frip names that one

#### Scenario: Branch for several components
- **WHEN** the user runs `frip setup tooling` in `nutrisho`, and `server` and `extension` lack units
- **THEN** the branch is `frip/setup-tooling`

### Requirement: Setup as a pull request
With `--pr`, `frip setup` SHALL fetch the instance's default branch from GitHub, plan from that commit instead of the local files, push the result as one commit on a new branch `frip/setup-<strand>-<date>-<n>` (`frip/setup-<strand>-<component>-<date>-<n>` when it works on one component other than `.`), and open a pull request into the default branch and print its address. When there is nothing to add to the repository's files, it SHALL open no pull request.

#### Scenario: One repository
- **WHEN** `worker` lacks `make/go` and the user runs `frip setup make --pr` there and agrees
- **THEN** `worker` has a pull request on GitHub that adds the latest version of `make/go`, and frip prints its address

#### Scenario: Local copy is behind
- **WHEN** GitHub's default branch of `a` has the unit already and `a`'s local copy does not
- **THEN** there is nothing to add

#### Scenario: Only tokens to renew
- **WHEN** `luthor` has all the files and the user runs `frip setup github --renew --pr`
- **THEN** both secrets are replaced and no pull request is opened

### Requirement: Setup of every repository
With `--pr` and a strand that has units belonging to the whole repository, `frip setup` SHALL cover every instance under the root when it is run outside an instance or with `--all`. For tooling, that SHALL be every component of each, in one pull request. The user chooses among them as "Choosing the repositories" says. `--all` SHALL be refused without `--pr`, for make, and together with `--component`, `--renew`, `--org` or `--workspace`.

#### Scenario: Ten lack the unit
- **WHEN** ten of 14 instances lack a unit of the github strand and the user runs `frip setup github --pr` in the root, leaves all ten ticked and agrees
- **THEN** those ten get a pull request, and the others are left alone

#### Scenario: Make
- **WHEN** the user runs `frip setup make --pr --all`
- **THEN** frip refuses and says to run it in one repository

#### Scenario: Tooling everywhere
- **WHEN** `nutrisho` has the components `server` and `extension`, neither block and no tooling unit, and the user runs `frip setup tooling --pr` in the root
- **THEN** it gets one pull request, with the two blocks and the units of `server` and `extension`

#### Scenario: Same answer as status
- **WHEN** `yarkie` lacks nothing in its top folder, and `frip status` lists `ruff` as missing from its component `tools`
- **THEN** `frip setup tooling --pr` in the root offers `tooling/ruff` in `tools`
