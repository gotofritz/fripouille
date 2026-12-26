# Spec Delta

## ADDED Requirements

### Requirement: Refusals for the settings
When it is to set up `github/settings`, `frip setup` SHALL also refuse when there is no GitHub `origin`, the repository is not public, `gh` is missing, signed out or lacks admin access, or there is no HCP Terraform login. `--renew`, `--org` and `--workspace` SHALL be refused when the settings are not to be set up.

#### Scenario: Title check in a private repository
- **WHEN** the repository is private and the user runs `frip setup github pr-title`
- **THEN** the title check is added

### Requirement: Files that are not recorded
When the instance has a github unit with no `synced` entry, `frip setup` SHALL put the store's latest version in place of its files and record it, naming the files that change in the question. It SHALL leave alone a unit declared as not needed, and one that is recorded, whatever its version. It SHALL NOT add starters for a unit that was there.

#### Scenario: Own title check
- **WHEN** `griot` has its own `.github/workflows/pr-title.yml`, not recorded, and the user runs `frip setup github pr-title --pr`
- **THEN** the pull request replaces the file with the latest version and records it, and stays open for the user

#### Scenario: Same content
- **WHEN** the file that is there is the same as the latest version
- **THEN** only `.fripouille.yml` changes

#### Scenario: Keeping its own
- **WHEN** the instance declares `github/pr-title` under `not_needed` and has the file
- **THEN** `frip setup github` leaves the file alone

### Requirement: Choosing the repositories
When it covers every instance, on a terminal and without `--all` or `--yes`, `frip setup` SHALL first list all of them, saying for each what it would add or replace, or why there is nothing to do. Those that would get a pull request SHALL have a numbered checkbox, ticked at first, and the others SHALL have none. The prompt SHALL say `(run with --all to skip this step)`.

#### Scenario: Not needed
- **WHEN** `blog` declares `github/pr-title` as not needed
- **THEN** it is in the list as not needed, without a checkbox

#### Scenario: Nothing to choose
- **WHEN** no instance would get a pull request
- **THEN** frip prints the reasons and asks nothing

### Requirement: Ticking and unticking
In the list, entering numbers SHALL tick or untick those repositories, `all` and `none` SHALL set every checkbox, and Enter alone SHALL go on with the ticked and marked ones.

#### Scenario: One unticked
- **WHEN** `anklipper`, `blog` and `yarkie` lack `github/pr-title`, and the user runs `frip setup github pr-title --pr` in the root, enters the number of `blog` and presses Enter
- **THEN** frip shows the changes for `anklipper` and `yarkie` only, and its question names those two

#### Scenario: Ticked again
- **WHEN** the user enters the same number twice
- **THEN** the list is shown again each time, and the repository is ticked in the end

#### Scenario: Only one of many
- **WHEN** the user enters `none`, then `3`, then presses Enter
- **THEN** only the third repository is set up

#### Scenario: Not a number in the list
- **WHEN** the user enters `99` or `blgo`
- **THEN** no checkbox changes, frip says what can be entered, and asks again

#### Scenario: None ticked
- **WHEN** the user presses Enter with nothing ticked or marked, or ends the input
- **THEN** nothing is created or changed

### Requirement: Marking a repository as not needed
In the list, a number with `-` in front SHALL mark that repository as doing without the units it would get, shown as `[-]`, and the same again SHALL unmark it. A marked repository SHALL get a pull request that adds those units to `not_needed` in its `.fripouille.yml` and changes nothing else. The changes and the question SHALL name it like the others. A repository that would get no unit SHALL NOT be markable, and frip SHALL say so.

#### Scenario: One marked
- **WHEN** `anklipper` and `blog` lack `github/pr-title`, and the user runs `frip setup github pr-title --pr` in the root, enters `-2` for `blog`, presses Enter and answers yes
- **THEN** `anklipper` gets a pull request with the workflow, and `blog` one that only adds `github/pr-title` to `not_needed`

#### Scenario: After the merge
- **WHEN** the pull request of `blog` is merged and the user runs `frip setup github pr-title --pr`, with or without `--all`
- **THEN** `blog` is left out as not needed

#### Scenario: Back to a tick
- **WHEN** the user enters `-2` and then `2`
- **THEN** the second repository is ticked, and nothing is recorded as not needed

#### Scenario: Own file
- **WHEN** `griot` has its own `.github/workflows/pr-title.yml`, not recorded, and the user marks it
- **THEN** its pull request leaves the file as it is

#### Scenario: Entries and comments that are there
- **WHEN** `.fripouille.yml` has comments and a `not_needed` entry for another unit
- **THEN** they are kept

### Requirement: Setting up all without choosing
With `--all`, `frip setup` SHALL NOT show the list, and SHALL take every instance that would have a checkbox in it. It SHALL still leave out the ones "Repositories left out" names, and ask the one question of "Setup confirmation" unless `--yes` is given. `--yes` without `--all` SHALL skip the list too.

#### Scenario: Not needed
- **WHEN** `blog` declares `github/pr-title` as not needed and the user runs `frip setup github pr-title --pr --all`
- **THEN** no list is shown, and the question names every instance that lacks the unit but `blog`

### Requirement: Unticking is for one run
frip SHALL NOT record which repositories were unticked: `frip status` SHALL go on listing the unit as missing there, and the next setup SHALL offer it again. Only `not_needed` leaves a repository out for good, which marking it does.

#### Scenario: Next run
- **WHEN** the user unticked `blog` in the last run and runs the same command again
- **THEN** `blog` is in the list, ticked

## MODIFIED Requirements

### Requirement: Setup command
`frip setup <strand> [<unit>]`, run inside an instance (or, with `--pr`, as "Setup of every repository" says), SHALL add the units of that strand, or only the one named, that the instance is missing and the store has, and what `github/settings` needs on GitHub and in HCP Terraform. For make, it SHALL work on the component holding the current folder, or `--component`, and add `make/common` also when the component has no Makefile. It SHALL leave alone what exists, except as other requirements say.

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

#### Scenario: One unit
- **WHEN** a repository lacks both github units and the user runs `frip setup github pr-title`
- **THEN** only `.github/workflows/pr-title.yml` is added, and frip asks for no HCP Terraform login

#### Scenario: Unit the store lacks
- **WHEN** the store has `github/settings` and no `github/pr-title`, and the user runs `frip setup github`
- **THEN** the settings are set up, and a note says how to adopt `github/pr-title`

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

### Requirement: Setup of every repository
With `--pr` and a strand whose units belong to the whole repository, `frip setup` SHALL cover every instance under the root when it is run outside an instance or with `--all`. The user chooses among them as "Choosing the repositories" says. `--all` SHALL be refused without `--pr`, for make, and together with `--renew`, `--org` or `--workspace`.

#### Scenario: Ten lack the unit
- **WHEN** ten of 14 instances lack a unit of the github strand and the user runs `frip setup github --pr` in the root, leaves all ten ticked and agrees
- **THEN** those ten get a pull request, and the others are left alone

#### Scenario: Make
- **WHEN** the user runs `frip setup make --pr --all`
- **THEN** frip refuses and says to run it in one repository

### Requirement: Merging a setup
With `--pr`, frip SHALL set a pull request to be squash-merged once the checks that the default branch requires pass, under the conditions of `frip update --pr`, only when it adds units or `not_needed` entries and nothing else: no starter, no file replaced or removed, nothing left for the user, and not `github/settings`. Otherwise frip SHALL leave it open and say why.

#### Scenario: Only shared files
- **WHEN** a pull request only adds a unit that needs nothing else, and `main` requires the check `qa`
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

### Requirement: Repositories left out
When it covers several instances, `frip setup` SHALL skip one that declares every unit asked for as not needed, and one that setup refuses or that needs a token, a workspace or a choice from the user, naming the reason and, where it helps, the command to run there. A skipped instance SHALL NOT change the exit status.

#### Scenario: One needs a token
- **WHEN** one instance has no `TF_GITHUB_TOKEN`
- **THEN** it is skipped, frip says to run `frip setup github --pr` in it, and the others get their pull requests

#### Scenario: No HCP Terraform login
- **WHEN** the user runs `frip setup github pr-title --pr` in the root with no HCP Terraform login, and one instance is private
- **THEN** every instance that lacks the title check gets a pull request, the private one too
