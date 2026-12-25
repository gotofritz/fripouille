# Spec Delta

## Purpose

`frip setup` gives a repository what a unit needs outside its files. For
`github/settings` that is an HCP Terraform workspace, Actions variables and Actions
secrets.

## ADDED Requirements

### Requirement: Setup command
`frip setup github`, run inside an instance, SHALL add what `github/settings` needs and the repository lacks: the HCP Terraform workspace, the variables `TF_CLOUD_ORGANIZATION` and `TF_WORKSPACE`, and the secrets `TF_API_TOKEN` and `TF_GITHUB_TOKEN`. It SHALL NOT need the unit's files to be there. It SHALL leave alone what exists, except as other requirements say.

#### Scenario: Nothing there
- **WHEN** `miyagi` has none of the four names and the user confirms
- **THEN** the workspace exists in Local mode and `miyagi` has both variables and both secrets

#### Scenario: Partly there
- **WHEN** a repository has everything but `TF_GITHUB_TOKEN`
- **THEN** frip only asks for that token

#### Scenario: All there
- **WHEN** nothing is missing
- **THEN** frip says so, asks nothing and changes nothing

### Requirement: Confirmation
Before it changes anything, `frip setup github` SHALL list every change it will make, naming the repository, organization and workspace, and ask once. Any answer but yes SHALL change nothing.

#### Scenario: Declined
- **WHEN** the user presses Enter at the question
- **THEN** nothing is created or changed

### Requirement: Setup refusals
`frip setup` SHALL change nothing and exit with a non-zero status, saying what to do, when: the strand needs no setup, there is no terminal, the working folder is not in an instance with a GitHub `origin`, the repository is not public, `gh` is missing, signed out or lacks admin access, or there is no HCP Terraform login.

#### Scenario: Private repository
- **WHEN** the repository is private
- **THEN** frip says the settings need a public repository, and creates no workspace

#### Scenario: No login
- **WHEN** no HCP Terraform login is found
- **THEN** frip asks the user to run `terraform login`

#### Scenario: Make
- **WHEN** the user runs `frip setup make`
- **THEN** frip says make needs no setup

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
- **THEN** both secrets are replaced, and the variables and workspace stay as they are

### Requirement: Tokens stay private
frip SHALL NOT print a token, write one to a file or pass one as an argument of a program. It SHALL send the HCP Terraform login to HCP Terraform only, and SHALL NOT receive the GitHub token.

#### Scenario: Saving the HCP token
- **WHEN** frip saves `TF_API_TOKEN`
- **THEN** `gh` gets it on standard input, and it is in no argument, output or error message

### Requirement: Interrupted setup
When a step fails, `frip setup github` SHALL stop, say which steps were done, and exit with a non-zero status. Running it again SHALL do the rest. An HCP Terraform token that could not be saved on GitHub SHALL be deleted.

#### Scenario: Secret refused
- **WHEN** GitHub refuses to save `TF_API_TOKEN`
- **THEN** frip deletes the token it created and stops before the GitHub token

#### Scenario: Run again
- **WHEN** the user stopped at the GitHub token and runs the command again
- **THEN** the list has only that step

### Requirement: Import blocks
On success `frip setup github` SHALL print to standard output, and nothing else there, Terraform `import` blocks for the repository, its default branch, the ruleset called `blocked branches`, and the default branch's ruleset: the one called `main`, else the only one that covers that branch. It SHALL name any other ruleset that covers it in a comment. It SHALL NOT write any file in the repository.

#### Scenario: No rulesets
- **WHEN** `miyagi` has no ruleset
- **THEN** there are two blocks, for `module.miyagi.github_repository.this` and `module.miyagi.github_branch_default.this`

#### Scenario: Ruleset with another name
- **WHEN** `luthor`'s only ruleset is `protect-main`, for its default branch
- **THEN** it is imported as the default branch's ruleset

#### Scenario: Two rulesets
- **WHEN** `crm-jobs` has `main` and `protect-main`, both for its default branch
- **THEN** `main` is imported, and a comment names `protect-main`
