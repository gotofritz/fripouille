## ADDED Requirements

### Requirement: Components of a setup
`frip setup make` and `frip setup tooling` SHALL work on every component of an instance, whatever the current folder is, or on `--component` alone, and put everything in one commit. They SHALL start with the outer folders, and SHALL NOT add a unit to a component when a component folder above it gets that unit in the same run.

#### Scenario: Every component
- **WHEN** `nutrisho` has the Python component `server` without `ruff`, and the browser extension `extension` without `eslint`, and the user runs `frip setup tooling` in `server`
- **THEN** one branch adds `ruff` to `server` and `eslint` to `extension`

#### Scenario: Make in every component
- **WHEN** an instance has the components `tools` (Python) and `ui` (TypeScript) without any `Makefile`, and the user runs `frip setup make`
- **THEN** one branch gives each of them its units and a first `Makefile`

#### Scenario: One component only
- **WHEN** the user runs `frip setup tooling --component server` in `nutrisho`
- **THEN** only files in `server` are added

#### Scenario: Component in a component
- **WHEN** an instance has the Python components `.` and `tools`, neither with `ruff`, and the user runs `frip setup tooling`
- **THEN** `.` gets `ruff` and `tools` does not, and `frip status` lists it as missing from neither

### Requirement: Component names in a setup
The list of repositories, the question and the pull request's text SHALL name the component of every unit that is not for `.`.

#### Scenario: Named in the list
- **WHEN** `yarkie` lacks `ruff` in `tools` and the user runs `frip setup tooling --pr` in the root
- **THEN** its row says `adds tooling/ruff in tools`

### Requirement: Not needed in a component
`frip setup` SHALL leave out, with a note, a unit that a component declares under `not_needed`, and still add it to the others. In a repository that is unticked, each unit SHALL be recorded under `not_needed` of the component that lacks it.

#### Scenario: Not needed in one component
- **WHEN** `server` and `tools` lack `ruff`, and `tools` declares `tooling/ruff` as not needed
- **THEN** `server` gets it, and a note says that it is left out of `tools`

#### Scenario: Unticked with two components
- **WHEN** `nutrisho` lacks `ruff` in `server` and `eslint` in `extension`, and the user unticks it
- **THEN** its pull request records `tooling/ruff` as not needed under `server`, and `tooling/eslint` under `extension`

## MODIFIED Requirements

### Requirement: Setup command
`frip setup <strand> [<unit>]`, run inside an instance (or, with `--pr`, as "Setup of every repository" says), SHALL add the units of that strand, or only the one named, that the instance is missing and the store has, and what `github/settings` needs on GitHub and in HCP Terraform. For make, it SHALL add `make/common` also to a component without a `Makefile` that has code in a language the store has an include for, or that `--component` names. It SHALL leave alone what exists, except as other requirements say.

#### Scenario: Make in a Go repository
- **WHEN** the user runs `frip setup make` in a Go instance with no `mk/`, and the store has `make/common` and `make/go`
- **THEN** the new branch has the latest version of both, with their helper files

#### Scenario: One component
- **WHEN** the user runs `frip setup make --component ui` in an instance with components `tools` and `ui`
- **THEN** only files in `ui` are added

#### Scenario: Make without code
- **WHEN** an instance has no code but Terraform in `infra`, no `Makefile`, and the store has no `make/terraform`, and the user runs `frip setup make`
- **THEN** there is nothing to add, and `frip setup make --component .` adds `make/common` and a first `Makefile`

#### Scenario: All there
- **WHEN** nothing is missing
- **THEN** frip says so, asks nothing and changes nothing

#### Scenario: Unit not recorded
- **WHEN** a component has `mk/go.mk` and no `synced` entry for it
- **THEN** frip leaves it alone and says to record it with `frip adopt make go`

#### Scenario: One unit
- **WHEN** a repository lacks both github units and the user runs `frip setup github pr-title`
- **THEN** only `.github/workflows/pr-title.yml` is added, and frip asks for no HCP Terraform login

#### Scenario: Unit the store lacks
- **WHEN** the store has `github/settings` and no `github/pr-title`, and the user runs `frip setup github`
- **THEN** the settings are set up, and a note says how to adopt `github/pr-title`

### Requirement: Makefile starter
When a component has no Makefile, `frip setup make` SHALL add one with an `include` line for each unit and, above them, a commented line for every setting an include cannot do without. When there is a Makefile, it SHALL NOT change it, and SHALL print the lines that are missing. For a component that gets a unit, the lines SHALL include each unit it should have that a folder above it holds, by its path from the component.

#### Scenario: Setting needed
- **WHEN** `mk/go.mk` has `BIN ?= $(error BIN is not set...)` and there is no `Makefile`
- **THEN** the new `Makefile` has a commented `BIN` line above `include mk/go.mk`

#### Scenario: Makefile there
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk`
- **THEN** its `Makefile` is unchanged and frip prints that line

#### Scenario: Include from above
- **WHEN** the top folder has `mk/common.mk`, and the Python component `tools` has no `Makefile` and no `mk/`
- **THEN** the first `Makefile` of `tools` has `include ../mk/common.mk` and `include mk/python.mk`, and `tools` gets no `mk/common.mk`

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
With `--pr`, `frip setup` SHALL cover every instance under the root when it is run outside an instance or with `--all`, with one pull request for each. The user chooses among them as "Choosing the repositories" says. `--all` SHALL be refused without `--pr`, and together with `--component`, `--renew`, `--org` or `--workspace`.

#### Scenario: Ten lack the unit
- **WHEN** ten of 14 instances lack a unit of the github strand and the user runs `frip setup github --pr` in the root, leaves all ten ticked and agrees
- **THEN** those ten get a pull request, and the others are left alone

#### Scenario: Make
- **WHEN** `api` lacks `make/go` and `docs` has no code, and the user runs `frip setup make --pr` in the root
- **THEN** `api` gets a pull request, and there is nothing to add in `docs`

#### Scenario: Tooling everywhere
- **WHEN** `nutrisho` has the components `server` and `extension`, neither block and no tooling unit, and the user runs `frip setup tooling --pr` in the root
- **THEN** it gets one pull request, with the two blocks and the units of `server` and `extension`

#### Scenario: Same answer as status
- **WHEN** `yarkie` lacks nothing in its top folder, and `frip status` lists `ruff` as missing from its component `tools`
- **THEN** `frip setup tooling --pr` in the root offers `tooling/ruff` in `tools`
