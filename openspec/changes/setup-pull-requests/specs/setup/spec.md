# Spec Delta

## ADDED Requirements

### Requirement: Setup as a pull request
With `--pr`, `frip setup` SHALL fetch the instance's default branch from GitHub, plan from that commit instead of the local files, push the result as one commit on a new branch `frip/setup-<strand>-<date>-<n>` (`frip/setup-<strand>-<component>-<date>-<n>` for a component other than `.`), and open a pull request into the default branch and print its address. When there is nothing to add to the repository's files, it SHALL open no pull request.

#### Scenario: One repository
- **WHEN** `worker` lacks `make/go` and the user runs `frip setup make --pr` there and agrees
- **THEN** `worker` has a pull request on GitHub that adds the latest version of `make/go`, and frip prints its address

#### Scenario: Local copy is behind
- **WHEN** GitHub's default branch of `a` has the unit already and `a`'s local copy does not
- **THEN** there is nothing to add

#### Scenario: Only tokens to renew
- **WHEN** `luthor` has all the files and the user runs `frip setup github --renew --pr`
- **THEN** both secrets are replaced and no pull request is opened

### Requirement: Local copy untouched
With `--pr`, `frip setup` SHALL NOT change the instance's branches, index or files, make a local branch or worktree, or change a branch that exists on GitHub.

#### Scenario: Work in progress
- **WHEN** `a` has a feature branch checked out, with uncommitted edits, and gets a setup pull request
- **THEN** the pull request has only the setup, and the branch and the edits are as they were

### Requirement: What the setup's pull request says
The pull request's title SHALL be the commit's subject. Its description SHALL list the units with their versions, the starters, the files that are replaced or removed, and everything that is left for the user to do, with the text frip gives for it. When it adds `github/settings`, it SHALL say that merging applies the settings and that the Terraform plan is to be read first.

#### Scenario: Lines for the Makefile
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk` and gets `make/common`
- **THEN** the description says to add that line on the branch before merging

### Requirement: Merging a setup
With `--pr`, frip SHALL set a pull request to be squash-merged once the checks that the default branch requires pass, under the conditions of `frip update --pr`, only when it adds units and nothing else: no starter, no file replaced or removed, nothing left for the user, and not `github/settings`. Otherwise frip SHALL leave it open and say why.

#### Scenario: Only shared files
- **WHEN** a pull request only adds a unit that needs nothing else, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: First Makefile
- **WHEN** the setup adds a first `Makefile`
- **THEN** the pull request stays open, and frip says that the `Makefile` is for the user to look at

#### Scenario: Settings
- **WHEN** the setup adds `github/settings`
- **THEN** the pull request stays open, and frip says to read its Terraform plan

### Requirement: Setup of every repository
With `--pr` and a strand whose units belong to the whole repository, `frip setup` SHALL cover every instance under the root when it is run outside an instance or with `--all`. `--all` SHALL be refused without `--pr`, for make, and together with `--renew`, `--org` or `--workspace`.

#### Scenario: Ten lack the unit
- **WHEN** ten of 14 instances lack a unit of the github strand and the user runs `frip setup github --pr` in the root and agrees
- **THEN** those ten get a pull request, and the others are left alone

#### Scenario: Make
- **WHEN** the user runs `frip setup make --pr --all`
- **THEN** frip refuses and says to run it in one repository

### Requirement: Repositories left out
When it covers several instances, `frip setup` SHALL skip one that declares the unit as not needed, and one that setup refuses or that needs a token, a workspace or a choice from the user, naming the reason and, where it helps, the command to run there. A skipped instance SHALL NOT change the exit status.

#### Scenario: One needs a token
- **WHEN** one instance has no `TF_GITHUB_TOKEN`
- **THEN** it is skipped, frip says to run `frip setup github --pr` in it, and the others get their pull requests

### Requirement: One open setup at a time
With `--pr`, `frip setup` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/setup-` or `frip/update-` branch of that same repository, and SHALL print its address.

#### Scenario: Run twice
- **WHEN** the user runs `frip setup github --pr` again before merging `a`'s pull request
- **THEN** `a` is skipped with the address of the open one

### Requirement: What a setup's pull request needs
With `--pr`, for any strand, `frip setup` SHALL also change nothing and exit with a non-zero status, saying what to do, when there is no GitHub `origin`, `gh` is missing or signed out, or GitHub's default branch has no `.fripouille.yml`. When it covers several instances, a reason that concerns only one SHALL skip that one instead.

#### Scenario: Not registered on GitHub
- **WHEN** `a`'s `.fripouille.yml` was never pushed and the user runs `frip setup github --pr` in `a`
- **THEN** frip says to commit and push `.fripouille.yml` first, and changes nothing

### Requirement: Failures while setting up with pull requests
With `--pr`, an instance that cannot be fetched, pushed or given a pull request SHALL be reported with the reason while the others continue, and frip SHALL then exit with a non-zero status. When the push succeeded but the pull request could not be opened, frip SHALL print the address where the user can open it.

#### Scenario: One push refused
- **WHEN** GitHub refuses the push for `a` and `b` can be set up
- **THEN** `b` gets its pull request, `a` is reported with the reason, and the exit status is not zero

## MODIFIED Requirements

### Requirement: Setup command
`frip setup <strand>`, run inside an instance (or, with `--pr`, as "Setup of every repository" says), SHALL add the units of that strand that the instance is missing and the store has, and, for the github strand, what `github/settings` needs on GitHub and in HCP Terraform. For make, it SHALL work on the component holding the current folder, or `--component`, and add `make/common` also when the component has no Makefile. It SHALL leave alone what exists, except as other requirements say.

#### Scenario: Make in a Go repository
- **WHEN** the user runs `frip setup make` in a Go instance with no `mk/`, and the store has `make/common` and `make/go`
- **THEN** the new branch has the latest version of both, with their helper files

#### Scenario: One component
- **WHEN** the user runs `frip setup make --component ui` in an instance with components `tools` and `ui`
- **THEN** only files in `ui` are added

#### Scenario: All there
- **WHEN** nothing is missing
- **THEN** frip says so, asks nothing and changes nothing

#### Scenario: Unit not recorded
- **WHEN** a component has `mk/go.mk` and no `synced` entry for it
- **THEN** frip leaves it alone and says to record it with `frip adopt make go`

### Requirement: Files land on a new branch
Without `--pr`, `frip setup` SHALL commit the units' files and starters, with the versions recorded under `synced`, to a new branch `frip/setup-<strand>` (`frip/setup-<strand>-<component>` for a component other than `.`) made from the instance's head commit, with a worktree when `root_subpath` is set. It SHALL NOT change what is checked out, push, or run anything from the repository. When the branch exists, it SHALL add no files and name the branch.

#### Scenario: Current after the merge
- **WHEN** the branch is merged
- **THEN** `frip status` reports the units as `current`

#### Scenario: Older files at the unit's paths
- **WHEN** `miyagi` lacks the settings unit and has an older `infra/versions.tf`
- **THEN** the branch replaces it, and the question names it

#### Scenario: Branch exists
- **WHEN** `frip/setup-github` exists and is not merged
- **THEN** no second branch is made, and frip names that one

### Requirement: Setup confirmation
Before it changes anything, `frip setup` SHALL list every change it will make, naming the repository, the files it replaces, the organization and the workspace, and ask once. With `--pr`, it SHALL do so for all the repositories together, and say which pull requests merge by themselves. Any answer but yes SHALL change nothing. Without a terminal it SHALL only print the list, unless `--yes` is given; `--yes` without a terminal SHALL be refused when a GitHub token has to be entered.

#### Scenario: Declined
- **WHEN** the user presses Enter at the question
- **THEN** nothing is created or changed

#### Scenario: No terminal
- **WHEN** the user runs `frip setup make | less`
- **THEN** the list is printed and no branch is made

#### Scenario: Several repositories
- **WHEN** ten repositories lack a unit and the user runs `frip setup github --pr` in the root and answers yes
- **THEN** frip asked one question that named the ten, and opens ten pull requests

### Requirement: Setup refusals
`frip setup` SHALL change nothing and exit with a non-zero status, saying what to do, when the strand is unknown, the working folder is not in an instance and only one can be set up, the instance file has uncommitted changes and `--pr` is not given, the store has no version of the settings unit, or the instance declares it as not needed; and, for github, when there is no GitHub `origin`, the repository is not public, `gh` is missing, signed out or lacks admin access, or there is no HCP Terraform login.

#### Scenario: Private repository
- **WHEN** the repository is private and the user runs `frip setup github`
- **THEN** frip says the settings need a public repository, and creates no workspace

#### Scenario: No login
- **WHEN** no HCP Terraform login is found
- **THEN** frip asks the user to run `terraform login`

#### Scenario: Not needed
- **WHEN** the instance declares `github/settings` under `not_needed`
- **THEN** frip refuses and names that entry
