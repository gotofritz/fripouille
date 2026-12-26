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

### Requirement: Repositories left out
When it covers several instances, `frip setup` SHALL skip one that declares every unit asked for as not needed, and one that setup refuses or that needs a token, a workspace or a choice from the user, naming the reason and, where it helps, the command to run there. A skipped instance SHALL NOT change the exit status.

#### Scenario: One needs a token
- **WHEN** one instance has no `TF_GITHUB_TOKEN`
- **THEN** it is skipped, frip says to run `frip setup github --pr` in it, and the others get their pull requests

#### Scenario: No HCP Terraform login
- **WHEN** the user runs `frip setup github pr-title --pr` in the root with no HCP Terraform login, and one instance is private
- **THEN** every instance that lacks the title check gets a pull request, the private one too
