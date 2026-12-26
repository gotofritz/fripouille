# setup Specification

## Purpose

`frip setup` gives a repository a strand: the units it is missing, a first version of
the files that are its own, and what those units need outside the repository.

## Requirements

### Requirement: Setup command
`frip setup <strand>`, run inside an instance, SHALL add the units of that strand that the instance is missing and the store has, and, for the github strand, what `github/settings` needs on GitHub and in HCP Terraform. For make, it SHALL work on the component holding the current folder, or `--component`, and add `make/common` also when the component has no Makefile. It SHALL leave alone what exists, except as other requirements say.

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
`frip setup` SHALL commit the units' files and starters, with the versions recorded under `synced`, to a new branch `frip/setup-<strand>` (`frip/setup-<strand>-<component>` for a component other than `.`) made from the instance's head commit, with a worktree when `root_subpath` is set. It SHALL NOT change what is checked out, push, or run anything from the repository. When the branch exists, it SHALL add no files and name the branch.

#### Scenario: Current after the merge
- **WHEN** the branch is merged
- **THEN** `frip status` reports the units as `current`

#### Scenario: Older files at the unit's paths
- **WHEN** `miyagi` lacks the settings unit and has an older `infra/versions.tf`
- **THEN** the branch replaces it, and the question names it

#### Scenario: Branch exists
- **WHEN** `frip/setup-github` exists and is not merged
- **THEN** no second branch is made, and frip names that one

### Requirement: Makefile starter
When a component has no Makefile, `frip setup make` SHALL add one with an `include` line for each unit and, above them, a commented line for every setting an include cannot do without. When there is a Makefile, it SHALL NOT change it, and SHALL print the lines that are missing.

#### Scenario: Setting needed
- **WHEN** `mk/go.mk` has `BIN ?= $(error BIN is not set...)` and there is no `Makefile`
- **THEN** the new `Makefile` has a commented `BIN` line above `include mk/go.mk`

#### Scenario: Makefile there
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk`
- **THEN** its `Makefile` is unchanged and frip prints that line

### Requirement: Settings starter
`frip setup github` SHALL add `infra/main.tf`, which calls the unit's module with the repository's name and its description, topics, features, default branch and required checks as they are on GitHub, and `infra/imports.tf`. When either file exists, or a committed Terraform file outside the unit's paths manages a `github_repository`, it SHALL add neither, and SHALL print their content and name the files to merge them with.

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
`frip setup github` SHALL add what the repository lacks of: the HCP Terraform workspace, the variables `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`, and the secrets `TF_API_TOKEN` and `TF_GITHUB_TOKEN`. It SHALL do so before making the branch, also when the unit is already there. `frip setup make` SHALL make no network request.

#### Scenario: Nothing there
- **WHEN** `miyagi` has none of the four names and the user confirms
- **THEN** the workspace exists in Local mode and `miyagi` has both variables and both secrets

#### Scenario: Partly there
- **WHEN** a repository has the unit and everything but `TF_GITHUB_TOKEN`
- **THEN** frip only asks for that token

### Requirement: Setup confirmation
Before it changes anything, `frip setup` SHALL list every change it will make, naming the repository, the files it replaces, the organization and the workspace, and ask once. Any answer but yes SHALL change nothing. Without a terminal it SHALL only print the list, unless `--yes` is given; `--yes` without a terminal SHALL be refused when a GitHub token has to be entered.

#### Scenario: Declined
- **WHEN** the user presses Enter at the question
- **THEN** nothing is created or changed

#### Scenario: No terminal
- **WHEN** the user runs `frip setup make | less`
- **THEN** the list is printed and no branch is made

### Requirement: Setup refusals
`frip setup` SHALL change nothing and exit with a non-zero status, saying what to do, when the strand is unknown, the working folder is not in an instance, the instance file has uncommitted changes, the store has no version of the settings unit, or the instance declares it as not needed; and, for github, when there is no GitHub `origin`, the repository is not public, `gh` is missing, signed out or lacks admin access, or there is no HCP Terraform login.

#### Scenario: Private repository
- **WHEN** the repository is private and the user runs `frip setup github`
- **THEN** frip says the settings need a public repository, and creates no workspace

#### Scenario: No login
- **WHEN** no HCP Terraform login is found
- **THEN** frip asks the user to run `terraform login`

#### Scenario: Not needed
- **WHEN** the instance declares `github/settings` under `not_needed`
- **THEN** frip refuses and names that entry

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
frip SHALL create an HCP Terraform user token named after the repository, valid 366 days, for `TF_API_TOKEN`. For `TF_GITHUB_TOKEN` it SHALL open GitHub's form for a fine-grained token, and print its link, with the name, owner, an expiry of 366 days and write access to Administration filled in, say which repository to choose, and let `gh` ask for the token. It SHALL print the date the new tokens expire.

#### Scenario: GitHub token
- **WHEN** frip reaches this step for `gotofritz/miyagi`
- **THEN** the link has `administration=write`, `target_name=gotofritz` and `expires_in=366`, and the text says to choose only `miyagi`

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
