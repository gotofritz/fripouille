# setup Specification

## Purpose

`frip setup` gives a repository a strand: the units it is missing, a first version of
the files that are its own, and what those units need outside the repository.

## Requirements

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

### Requirement: Settings starter
`frip setup github` SHALL add `infra/main.tf`, which calls the unit's module with the repository's name and its description, topics, features, default branch and required checks as they are on GitHub (when none is required, see "Required checks of a new settings file"), and `infra/imports.tf`. When either file exists, or a committed Terraform file outside the unit's paths manages a `github_repository`, it SHALL add neither, and SHALL print their content and name the files to merge them with.

#### Scenario: No Terraform
- **WHEN** `podcast-creator` has no Terraform file
- **THEN** the branch has both starters, with the description GitHub has now

#### Scenario: Older single file
- **WHEN** `luthor` has `infra/repository.tf` with a `github_repository`
- **THEN** the branch has the unit and no `infra/main.tf`, and frip prints both starters and names `infra/repository.tf`

### Requirement: Import blocks
`infra/imports.tf` SHALL have Terraform `import` blocks for the repository, its default branch, the ruleset called `blocked branches`, and the default branch's ruleset: the one called `main`, else the only one that covers that branch. It SHALL name any other ruleset that covers it in a comment.

#### Scenario: No rulesets
- **WHEN** `miyagi` has no ruleset
- **THEN** there are two blocks, for `module.miyagi.github_repository.this` and `module.miyagi.github_branch_default.this`

#### Scenario: Ruleset with another name
- **WHEN** `luthor`'s only ruleset is `protect-main`, for its default branch
- **THEN** it is imported as the default branch's ruleset

#### Scenario: Two rulesets
- **WHEN** `crm-jobs` has `main` and `protect-main`, both for its default branch
- **THEN** `main` is imported, and a comment names `protect-main`

### Requirement: Needs outside the repository
When it sets up `github/settings`, `frip setup` SHALL add what the repository lacks of: the HCP Terraform workspace, the variables `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`, and the secrets `TF_API_TOKEN` and `TF_GITHUB_TOKEN`. It SHALL do so before making the branch, also when the unit is already there. Without `--pr`, setting up only other units SHALL make no network request.

#### Scenario: Nothing there
- **WHEN** `miyagi` has none of the four names and the user confirms
- **THEN** the workspace exists in Local mode and `miyagi` has both variables and both secrets

#### Scenario: Partly there
- **WHEN** a repository has the unit and everything but `TF_GITHUB_TOKEN`
- **THEN** frip only asks for that token

#### Scenario: Settings not needed
- **WHEN** a repository declares `github/settings` as not needed and lacks `github/pr-title`
- **THEN** `frip setup github` adds the workflow, and no workspace, variable, secret or file in `infra/`

### Requirement: Setup confirmation
Before it changes anything, `frip setup` SHALL list every change it will make, naming the repository, the files it replaces, the organization and the workspace, and ask once. With `--pr`, it SHALL do so for all the chosen repositories together, and say which pull requests merge by themselves. Any answer but yes SHALL change nothing. Without a terminal it SHALL only print the list, unless `--yes` is given; `--yes` without a terminal SHALL be refused when a GitHub token has to be entered.

#### Scenario: Declined
- **WHEN** the user presses Enter at the question
- **THEN** nothing is created or changed

#### Scenario: No terminal
- **WHEN** the user runs `frip setup make | less`
- **THEN** the list is printed and no branch is made

#### Scenario: Several repositories
- **WHEN** ten repositories lack a unit and the user runs `frip setup github --pr --all` in the root and answers yes
- **THEN** frip asked one question that named the ten, and opens ten pull requests

### Requirement: Setup refusals
`frip setup` SHALL change nothing, say what to do and exit with a non-zero status when the strand or unit is unknown, the working folder is not in an instance and only one can be set up, the instance file has uncommitted changes (without `--pr`), the store has none of the units asked for, or the instance declares all that the store has as not needed. A unit of several that is not needed SHALL be left out with a note. The settings SHALL be refused as "Refusals for the settings" says.

#### Scenario: Private repository
- **WHEN** the repository is private and the user runs `frip setup github`
- **THEN** frip says the settings need a public repository and how to declare them as not needed, and creates no workspace

#### Scenario: No login
- **WHEN** no HCP Terraform login is found and the user runs `frip setup github`
- **THEN** frip asks the user to run `terraform login`

#### Scenario: Not needed
- **WHEN** the instance declares `github/settings` under `not_needed` and the user runs `frip setup github settings`
- **THEN** frip refuses and names that entry

#### Scenario: Unknown unit
- **WHEN** the user runs `frip setup github ci`
- **THEN** frip refuses and names the units there are

### Requirement: Workspace
The organization SHALL be the value of `TF_CLOUD_ORGANIZATION`, else `--org`, else the user's only one, else the one the user picks. The workspace SHALL be the value of `TF_WORKSPACE`, else `--workspace`, else `<repository>-workspace` with dots as dashes. frip SHALL create it in Local mode, or change it to Local mode. It SHALL refuse a flag that contradicts its variable, and an existing workspace that holds resources and that `TF_WORKSPACE` does not name.

#### Scenario: Name with dots
- **WHEN** the repository is `gotofritz.github.io`
- **THEN** the workspace is `gotofritz-github-io-workspace`

#### Scenario: Another repository's workspace
- **WHEN** `--workspace griot-workspace` is given in `miyagi`, and that workspace holds resources
- **THEN** frip refuses it and changes nothing

#### Scenario: Remote mode
- **WHEN** `TF_WORKSPACE` names a workspace in Remote mode
- **THEN** the change to Local mode is in the list the user confirms

### Requirement: New tokens
frip SHALL create an HCP Terraform user token named after the repository, valid 360 days, for `TF_API_TOKEN`. For `TF_GITHUB_TOKEN` it SHALL open GitHub's form for a fine-grained token, and print its link, with the name, owner, an expiry of 360 days and write access to Administration filled in, say which repository to choose, and let `gh` ask for the token. It SHALL print the date the new tokens expire.

#### Scenario: GitHub token
- **WHEN** frip reaches this step for `gotofritz/miyagi`
- **THEN** the link has `administration=write`, `target_name=gotofritz` and `expires_in=360`, and the text says to choose only `miyagi`

#### Scenario: No browser
- **WHEN** the form cannot be opened
- **THEN** the printed link is enough to go on

### Requirement: Renewing tokens
With `--renew`, `frip setup github` SHALL replace both secrets even when they exist, and SHALL say where the old tokens can be deleted.

#### Scenario: Expired token
- **WHEN** `luthor` has all four names and the user runs `frip setup github --renew`
- **THEN** both secrets are replaced, and the variables, workspace and files stay as they are

### Requirement: Tokens stay private
frip SHALL NOT print a token, write one to a file or pass one as an argument of a program. It SHALL send the HCP Terraform login to HCP Terraform only, and SHALL NOT receive the GitHub token.

#### Scenario: Saving the HCP token
- **WHEN** frip saves `TF_API_TOKEN`
- **THEN** `gh` gets it on standard input, and it is in no argument, output or error message

### Requirement: Interrupted setup
When a step fails, `frip setup` SHALL stop, say which steps were done, and exit with a non-zero status. Running it again SHALL do the rest. An HCP Terraform token that could not be saved on GitHub SHALL be deleted.

#### Scenario: Secret refused
- **WHEN** GitHub refuses to save `TF_API_TOKEN`
- **THEN** frip deletes the token it created and stops before the GitHub token

#### Scenario: Run again
- **WHEN** the user stopped at the GitHub token and runs the command again
- **THEN** the list has that step and the branch, and nothing else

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
With `--pr`, frip SHALL set a pull request to be squash-merged once the checks that the default branch requires pass, under the conditions of `frip update --pr`, only when it adds units or `not_needed` entries and nothing else: no starter, no file replaced or removed, nothing left for the user, and not `github/settings`. The block of `tooling/dependabot`, written again where it was already, SHALL NOT keep it open. Otherwise frip SHALL leave it open and say why.

#### Scenario: Only shared files
- **WHEN** a pull request only adds a unit that needs nothing else, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: Shared workflow and Dependabot's block
- **WHEN** a pull request adds `github/retry` and writes the block of `tooling/dependabot` again, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: Not needed
- **WHEN** a pull request only adds a `not_needed` entry, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: First Makefile
- **WHEN** the setup adds a first `Makefile`
- **THEN** the pull request stays open, and frip says that the `Makefile` is for the user to look at

#### Scenario: Settings
- **WHEN** the setup adds `github/settings`
- **THEN** the pull request stays open, and frip says to read its Terraform plan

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

### Requirement: Choosing the repositories
When it covers every instance, on a terminal and without `--all` or `--yes`, `frip setup` SHALL first list all of them, saying for each what it would add or replace, or why there is nothing to do. Those that would get a pull request SHALL have a numbered checkbox, ticked at first, and the others SHALL have none. The prompt SHALL say `(run with --all to skip this step)`.

#### Scenario: Not needed
- **WHEN** `blog` declares `github/pr-title` as not needed
- **THEN** it is in the list as not needed, without a checkbox

#### Scenario: Nothing to choose
- **WHEN** no instance would get a pull request
- **THEN** frip prints the reasons and asks nothing

### Requirement: Ticking and unticking
In the list, entering numbers SHALL tick or untick those repositories, `all` and `none` SHALL set every checkbox, and Enter alone SHALL go on. Each row SHALL say what happens to its repository as it stands.

#### Scenario: One unticked
- **WHEN** `anklipper`, `blog` and `yarkie` lack `github/pr-title`, and the user runs `frip setup github pr-title --pr` in the root, enters the number of `blog` and presses Enter
- **THEN** frip shows that `anklipper` and `yarkie` get the unit and that `blog` is recorded as not needing it, and its question names the two groups apart

#### Scenario: Ticked again
- **WHEN** the user enters the same number twice
- **THEN** the list is shown again each time, and the repository is ticked in the end

#### Scenario: Only one of many
- **WHEN** the user enters `none`, then `3`, then presses Enter
- **THEN** only the third repository is set up, and the others are recorded as not needing the unit

#### Scenario: Not a number in the list
- **WHEN** the user enters `99` or `blgo`
- **THEN** no checkbox changes, frip says what can be entered, and asks again

#### Scenario: Changed mind
- **WHEN** the user ends the input in the list, or answers no to the question
- **THEN** nothing is created, changed or recorded

### Requirement: Unticked means not needed
An unticked repository SHALL get a pull request that adds the units it lacks to `not_needed` in its `.fripouille.yml` and changes nothing else. When it lacks no unit, there is nothing to record: frip SHALL say so in its row and leave it alone.

#### Scenario: One unticked
- **WHEN** the user unticks `blog`, which lacks `github/pr-title`, goes on and answers yes
- **THEN** `blog` gets a pull request that only adds `github/pr-title` to `not_needed`

#### Scenario: After the merge
- **WHEN** the pull request of `blog` is merged and the user runs `frip setup github pr-title --pr`, with or without `--all`
- **THEN** `blog` is left out as not needed

#### Scenario: Own file
- **WHEN** `griot` has its own `.github/workflows/pr-title.yml`, not recorded, and the user unticks it
- **THEN** its pull request leaves the file as it is

#### Scenario: Entries and comments that are there
- **WHEN** `.fripouille.yml` has comments and a `not_needed` entry for another unit
- **THEN** they are kept

#### Scenario: Only a first file is missing
- **WHEN** a repository has the settings recorded but no `infra/main.tf`, and the user unticks it
- **THEN** it gets no pull request, and nothing is recorded

### Requirement: Setting up all without choosing
With `--all`, `frip setup` SHALL NOT show the list, and SHALL take every instance that would have a checkbox in it. It SHALL still leave out the ones "Repositories left out" names, and ask the one question of "Setup confirmation" unless `--yes` is given. `--yes` without `--all` SHALL skip the list too.

#### Scenario: Not needed
- **WHEN** `blog` declares `github/pr-title` as not needed and the user runs `frip setup github pr-title --pr --all`
- **THEN** no list is shown, and the question names every instance that lacks the unit but `blog`

### Requirement: Repositories left out
When it covers several instances, `frip setup` SHALL skip one that declares every unit asked for as not needed, and one that setup refuses or that needs a token, a workspace or a choice from the user, naming the reason and, where it helps, the command to run there. A skipped instance SHALL NOT change the exit status.

#### Scenario: One needs a token
- **WHEN** one instance has no `TF_GITHUB_TOKEN`
- **THEN** it is skipped, frip says to run `frip setup github --pr` in it, and the others get their pull requests

#### Scenario: No HCP Terraform login
- **WHEN** the user runs `frip setup github pr-title --pr` in the root with no HCP Terraform login, and one instance is private
- **THEN** every instance that lacks the title check gets a pull request, the private one too

### Requirement: One open setup at a time
With `--pr`, `frip setup` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/setup-`, `frip/update-`, `frip/adopt-`, `frip/discover-` or `frip/forget-` branch of that same repository, and SHALL print its address.

#### Scenario: Run twice
- **WHEN** the user runs `frip setup github --pr` again before merging `a`'s pull request
- **THEN** `a` is skipped with the address of the open one

#### Scenario: Adopt still open
- **WHEN** `a` has an open pull request from `frip adopt --pr` and the user runs `frip setup github --pr`
- **THEN** `a` is skipped with the address of that pull request

#### Scenario: Registration still open
- **WHEN** `a` has an open pull request from `frip discover --pr` and the user runs `frip setup github --pr`
- **THEN** `a` is skipped with the address of that pull request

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

### Requirement: Refusals for the settings
When it is to set up `github/settings`, `frip setup` SHALL also refuse when there is no GitHub `origin`, the repository is not public, `gh` is missing, signed out or lacks admin access, or there is no HCP Terraform login. `--renew`, `--org` and `--workspace` SHALL be refused when the settings are not to be set up.

#### Scenario: Title check in a private repository
- **WHEN** the repository is private and the user runs `frip setup github pr-title`
- **THEN** the title check is added

### Requirement: Files that are not recorded
When the instance has a github or tooling unit, or `docs/contributing`, with no `synced` entry, `frip setup` SHALL put the store's latest version in place of its files and record it, naming the files that change in the question. It SHALL leave alone a unit declared as not needed, and one that is recorded, whatever its version. It SHALL leave alone a licence that is not recorded. It SHALL NOT add starters for a unit that was there.

#### Scenario: Own title check
- **WHEN** `griot` has its own `.github/workflows/pr-title.yml`, not recorded, and the user runs `frip setup github pr-title --pr`
- **THEN** the pull request replaces the file with the latest version and records it, and stays open for the user

#### Scenario: Same content
- **WHEN** the file that is there is the same as the latest version
- **THEN** only `.fripouille.yml` changes

#### Scenario: Keeping its own
- **WHEN** the instance declares `github/pr-title` under `not_needed` and has the file
- **THEN** `frip setup github` leaves the file alone

#### Scenario: Own linter settings
- **WHEN** `podcast-creator` has its own `.golangci.yml`, not recorded, and the user runs `frip setup tooling --pr`
- **THEN** the pull request replaces the file with the latest version and records it, and stays open for the user

#### Scenario: Own contributing guide
- **WHEN** `timbuktu` has its own `CONTRIBUTING.md`, not recorded, and the user runs `frip setup docs --pr`
- **THEN** the pull request replaces the file with the latest version and records it, says to move what only that repository needs to `docs/developer-guide.md`, and stays open for the user

### Requirement: Reporting each setup's pull request
With `--pr`, `frip setup` SHALL print, for each repository in turn, the address of the pull request it opened and, on the next line, `✅ merges when its checks pass`, or that it is left open and why.

#### Scenario: Several repositories
- **WHEN** `a`'s `main` requires a check, `b`'s requires none, and both get a pull request
- **THEN** the line under `a`'s address is `✅ merges when its checks pass`, and the line under `b`'s, before anything about another repository, that it is for the user to merge

### Requirement: Units of a language
`frip setup github` SHALL leave out, without a note, a unit that belongs to a language none of the instance's components is in. When the unit is the one asked for, frip SHALL say that there is nothing to add. It SHALL never record such a unit as not needed.

#### Scenario: Everything the repository lacks
- **WHEN** a repository in Python only lacks every github unit, the store has them all, and the user runs `frip setup github`
- **THEN** `settings`, `pr-title` and `audit-python` are added, and neither Go unit is mentioned

#### Scenario: Asked for in another language
- **WHEN** the user runs `frip setup github audit-go` in a repository in Python only
- **THEN** frip says there is nothing to add and changes nothing

#### Scenario: In the list of repositories
- **WHEN** `api` is in Go, `shop` is in Python, both lack the unit, and the user runs `frip setup github audit-go --pr` in the root
- **THEN** `api` can be ticked, and `shop` is shown as having nothing to add

### Requirement: Required checks of a new settings file
When the default branch requires no check but `Conventional Commit title`, `frip setup github` SHALL fill in `required_checks` in `infra/main.tf` from the workflows that run on every pull request, without those that `frip status` never reports or that `not_required` lists. It SHALL name each job that has a plain name and no condition but `always()`. A comment SHALL name the jobs left out of a workflow it used. It SHALL NOT list the title check.

#### Scenario: Nothing required yet
- **WHEN** `podcast-creator`'s `main` requires no checks, `ci.yml` has the job `Build & Test` and `quality-check.yml` has `Lint` and `Test Coverage`
- **THEN** `required_checks` names the three

#### Scenario: Matrix
- **WHEN** a job is called `Build & Test (${{ matrix.os }})`
- **THEN** it is not in `required_checks`, and the comment names it, to add under the names that a pull request shows

#### Scenario: Some already required
- **WHEN** `main` requires `Lint` on GitHub, and `ci.yml` also has `Build & Test`
- **THEN** `required_checks` is `Lint` only, as on GitHub

#### Scenario: No workflows
- **WHEN** the repository has no workflow but the shared ones
- **THEN** `required_checks` is empty

### Requirement: Setting up the retry
`frip setup github` SHALL add `github/retry` to an instance with a macOS job, and SHALL leave it out, without a note, of one with none. With `--pr` it SHALL look at the workflows of GitHub's default branch. When the unit is the one asked for and there is no macOS job, frip SHALL say that there is nothing to add. It SHALL never record the unit as not needed for that reason.

#### Scenario: Retry without a macOS job
- **WHEN** `yarkie` has no macOS job and lacks `retry`, and the user runs `frip setup github --pr` in the root
- **THEN** `yarkie` gets no `retry`, and nothing is said about it

#### Scenario: Copy that is not recorded
- **WHEN** `luthor` has its own `retry.yml`, not recorded, and the user runs `frip setup github retry --pr` in it
- **THEN** the pull request replaces it, adds the script, and stays open

#### Scenario: Asked for by name
- **WHEN** the user runs `frip setup github retry` in a repository with no macOS job
- **THEN** frip says there is nothing to add and changes nothing, as for a unit of another language

### Requirement: Length of a setup's subject
The subject of a commit that `frip setup` makes, with or without `--pr`, SHALL have at most 72 characters. It SHALL name the units it adds, or those it records as not needed, with the component when that is not the top folder. When that is longer than 72 characters, it SHALL give the number of units instead, or of files when it only adds starters.

#### Scenario: Names that fit
- **WHEN** `a` gets version 1 of `make/common` and version 2 of `make/go`
- **THEN** the subject is `chore: frip setup make: add make/common version 1 and make/go version 2`

#### Scenario: Too many to name
- **WHEN** `a` gets seven units of the agents strand with `--pr`
- **THEN** the pull request's title is `chore: frip setup agents: add 7 units`, and its description lists the seven with their versions

#### Scenario: Too many not needed
- **WHEN** a pull request records seven units of the agents strand as not needed
- **THEN** its title is `chore: frip setup agents: do without 7 units`, and its description names the seven

### Requirement: Setting up tooling in one component
`frip setup tooling`, run inside an instance, SHALL work on the component holding the current folder, or `--component`, as for make. A unit that is a block belongs to component `.`: named, as in `frip setup tooling gitignore`, it SHALL be set up from any folder of the instance.

#### Scenario: Tooling of one component
- **WHEN** `nutrisho` has the components `server`, in Python, and `extension`, in TypeScript, and the user runs `frip setup tooling` in `server`
- **THEN** `server/ruff.shared.toml` is added, and nothing outside `server` but `.fripouille.yml` changes

#### Scenario: Block from inside a component
- **WHEN** the user runs `frip setup tooling gitignore` in `server`
- **THEN** the block goes in the repository's top `.gitignore`, and is recorded under `.`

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

### Requirement: Dependabot's block after a setup
When `frip setup`, for any strand, puts files on a branch and the instance has the block of `tooling/dependabot`, it SHALL work the block out for the repository as it will be on that branch, and write it in the same commit when it is different. It SHALL change nothing outside the block, and SHALL name it in the question and in the pull request's description.

#### Scenario: Another shared workflow
- **WHEN** `podcast-creator` has the block and lacks `github/retry`, which started in another repository, and the user runs `frip setup github --pr`
- **THEN** the pull request adds `retry.yml` and puts it under `exclude-paths` in the block, and after the merge `frip status` does not list `dependabot` as `behind`

#### Scenario: Block that stays the same
- **WHEN** `anklipper` has the block, up to date, and gets `agents/browser-extension`
- **THEN** the branch does not change `.github/dependabot.yml`

### Requirement: When a setup leaves the block alone
`frip setup` SHALL NOT write the block of `tooling/dependabot` again when it adds nothing else, nor in a pull request that only adds `not_needed` entries. Only `frip setup tooling` SHALL add the block to an instance without it.

#### Scenario: No block to write again
- **WHEN** a repository has no `.github/dependabot.yml` and the user runs `frip setup github`
- **THEN** the branch does not add one

#### Scenario: Nothing else to add
- **WHEN** the block is `behind` and the repository lacks no unit of the github strand, and the user runs `frip setup github`
- **THEN** frip says there is nothing to add and makes no branch

### Requirement: Setup of every strand
`frip setup` without a strand SHALL add what the instance is missing of every strand, as setting up each of them would, in one commit on the branch `frip/setup`, with one list and one question. With `--pr` it SHALL open one pull request for each repository, from a branch `frip/setup-<date>-<n>`, which merges by itself only under the conditions of "Merging a setup". It SHALL refuse `--component`, `--org`, `--workspace` and `--renew`.

#### Scenario: New to frip
- **WHEN** a Go instance has only code, the store has every unit, and the user runs `frip setup` and agrees
- **THEN** the branch `frip/setup` has one commit with the units of all strands, recorded under `synced`, and `frip status` reports only `github/settings` as missing once it is merged

#### Scenario: One strand is complete
- **WHEN** the instance lacks units of make only
- **THEN** the commit has those, and nothing of the other strands changes

#### Scenario: Flag for one strand
- **WHEN** the user runs `frip setup --component ui` or `frip setup --renew`
- **THEN** frip exits with a non-zero status, names the command that takes the flag and changes nothing

### Requirement: Units left out of every strand
`frip setup` without a strand SHALL leave out units that need something on GitHub to work, and name the command for them.

#### Scenario: Settings left out
- **WHEN** the instance lacks `github/settings`
- **THEN** frip asks for no HCP Terraform login, and says to run `frip setup github`

### Requirement: Units that other units call for
When a unit that frip adds to a repository makes another one missing, as a workflow with a job on macOS does with `github/retry`, frip SHALL add that one in the same commit, unless it is declared as not needed.

#### Scenario: Job on macOS
- **WHEN** the store has `github/release-go`, whose workflow has a job on macOS, and `github/retry`, and a Go command line has neither
- **THEN** setting up the strand or making the repository adds both
