# provision Specification

## Purpose

`frip provision` links a repository to GitHub and HCP Terraform, once: it gives it the
settings unit, its first settings files, and the workspace, variables and tokens that the
unit needs to be applied.

## Requirements

### Requirement: Provision command
`frip provision`, run inside an instance, SHALL give it what it lacks of the unit `github/settings`, the first settings files, and what "Needs outside the repository" lists. It SHALL work on that instance only, leave alone what exists and every other unit, and not update a unit that is recorded. Run outside an instance, it SHALL change nothing and say to run it in one.

#### Scenario: New repository
- **WHEN** `new-tool` was made with `frip new` and is on GitHub, and the user runs `frip provision` in it and agrees
- **THEN** the workspace, both variables and both secrets exist, and a new branch has the unit, `infra/main.tf` and `infra/imports.tf`

#### Scenario: All there
- **WHEN** nothing is missing
- **THEN** frip says so, asks nothing and changes nothing

#### Scenario: In the root
- **WHEN** the user runs `frip provision` in `~/work`, which is not an instance
- **THEN** frip exits with a non-zero status and says to run it in a repository

### Requirement: Where the settings files go
Without `--pr`, `frip provision` SHALL commit the files to a new branch `frip/provision-<date>-<n>` made from the head commit, as `frip update` does, without changing what is checked out. When there are no files to add, it SHALL make no branch and no pull request. It SHALL write the block of `tooling/dependabot` again when it is there and changes.

#### Scenario: Only tokens to renew
- **WHEN** `luthor` has all the files and the user runs `frip provision --renew --pr`
- **THEN** both secrets are replaced and no pull request is opened

#### Scenario: Work in progress
- **WHEN** the user has a feature branch checked out, with uncommitted edits
- **THEN** the branch and the edits are as they were

### Requirement: Settings files as a pull request
With `--pr`, `frip provision` SHALL start from the default branch on GitHub, and open a pull request from a branch `frip/provision-<date>-<n>`, under the same conditions as `frip update --pr`. It SHALL leave it open, and say that merging applies the settings and that the Terraform plan is to be read first.

#### Scenario: Pull request
- **WHEN** the user runs `frip provision --pr` in `worker` and agrees
- **THEN** `worker` has a pull request with the unit and the first settings files, which waits for the user

#### Scenario: Another one is open
- **WHEN** `worker` has an open pull request from `frip update --pr` and the user runs `frip provision --pr`
- **THEN** frip changes nothing, prints its address and exits with a non-zero status

### Requirement: Settings files that are not recorded
When the instance has files of `github/settings` and no `synced` entry for it, `frip provision` SHALL put the store's latest version in their place and record it, naming the files that change in the question.

#### Scenario: Older files
- **WHEN** `miyagi` lacks the unit and has an older `infra/versions.tf`
- **THEN** the branch replaces it, and the question names it

### Requirement: Provision confirmation
Before it changes anything, `frip provision` SHALL list every change it will make, naming the repository, the files it replaces, the organization and the workspace, and ask once. Any answer but yes SHALL change nothing. Without a terminal it SHALL only print the list, unless `--yes` is given; `--yes` without a terminal SHALL be refused when a GitHub token has to be entered.

#### Scenario: Declined
- **WHEN** the user presses Enter at the question
- **THEN** nothing is created or changed

#### Scenario: No terminal
- **WHEN** the user runs `frip provision | less`
- **THEN** the list is printed, and nothing is created or changed

### Requirement: Settings starter
`frip provision` SHALL add `infra/main.tf`, which calls the unit's module with the repository's name and its description, topics, features, default branch and required checks as they are on GitHub (when none is required, see "Required checks of a new settings file"), and `infra/imports.tf`. When either file exists, or a committed Terraform file outside the unit's paths manages a `github_repository`, it SHALL add neither, and SHALL print their content and name the files to merge them with.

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
`frip provision` SHALL add what the repository lacks of: the HCP Terraform workspace, the variables `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`, and the secrets `TF_API_TOKEN` and `TF_GITHUB_TOKEN`. It SHALL do so before making the branch, also when the unit is already there.

#### Scenario: Nothing there
- **WHEN** `miyagi` has none of the four names and the user confirms
- **THEN** the workspace exists in Local mode and `miyagi` has both variables and both secrets

#### Scenario: Partly there
- **WHEN** a repository has the unit and everything but `TF_GITHUB_TOKEN`
- **THEN** frip only asks for that token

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
With `--renew`, `frip provision` SHALL replace both secrets even when they exist, and SHALL say where the old tokens can be deleted.

#### Scenario: Expired token
- **WHEN** `luthor` has all four names and the user runs `frip provision --renew`
- **THEN** both secrets are replaced, and the variables, workspace and files stay as they are

### Requirement: Tokens stay private
frip SHALL NOT print a token, write one to a file or pass one as an argument of a program. It SHALL send the HCP Terraform login to HCP Terraform only, and SHALL NOT receive the GitHub token.

#### Scenario: Saving the HCP token
- **WHEN** frip saves `TF_API_TOKEN`
- **THEN** `gh` gets it on standard input, and it is in no argument, output or error message

### Requirement: Interrupted provision
When a step fails, `frip provision` SHALL stop, say which steps were done, and exit with a non-zero status. Running it again SHALL do the rest. An HCP Terraform token that could not be saved on GitHub SHALL be deleted.

#### Scenario: Secret refused
- **WHEN** GitHub refuses to save `TF_API_TOKEN`
- **THEN** frip deletes the token it created and stops before the GitHub token

#### Scenario: Run again
- **WHEN** the user stopped at the GitHub token and runs the command again
- **THEN** the list has that step and the branch, and nothing else

### Requirement: Required checks of a new settings file
When the default branch requires no check but `Conventional Commit title`, `frip provision` SHALL fill in `required_checks` in `infra/main.tf` from the workflows that run on every pull request, without those that `frip status` never reports or that `not_required` lists. It SHALL name each job that has a plain name and no condition but `always()`. A comment SHALL name the jobs left out of a workflow it used. It SHALL NOT list the title check.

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

### Requirement: Provision refusals
`frip provision` SHALL change nothing, say what to do and exit with a non-zero status when there is no GitHub `origin`, the repository is not public, `gh` is missing, signed out or lacks admin access, there is no HCP Terraform login, the store has no `github/settings`, the instance declares it as not needed, or, without `--pr`, `.fripouille.yml` has uncommitted changes.

#### Scenario: Private repository
- **WHEN** the repository is private
- **THEN** frip says the settings need a public repository and how to declare them as not needed, and creates no workspace

#### Scenario: No login
- **WHEN** no HCP Terraform login is found
- **THEN** frip asks the user to run `terraform login`

#### Scenario: Not needed
- **WHEN** the instance declares `github/settings` under `not_needed`
- **THEN** frip refuses and names that entry
