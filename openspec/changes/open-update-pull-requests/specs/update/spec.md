# Spec Delta

## ADDED Requirements

### Requirement: Pull requests start from GitHub's default branch
With `--pr`, `frip update` SHALL fetch each instance's default branch from GitHub and plan the update from that commit, including the instance's `synced` versions, instead of from the instance's head commit. It SHALL NOT change the instance's branches, index or files, and SHALL NOT make a local branch or worktree.

#### Scenario: Local main is behind
- **WHEN** `a`'s local `main` is three commits behind GitHub's and the user runs `frip update --pr`
- **THEN** the pull request's branch starts from GitHub's `main`, and `a`'s local `main` is still three commits behind

#### Scenario: Work in progress on another branch
- **WHEN** `a` has a feature branch checked out, with uncommitted edits
- **THEN** the pull request has only the update, and the checked-out branch and the edits are as they were

#### Scenario: Already updated on GitHub
- **WHEN** `a`'s local `.fripouille.yml` says version 1 and GitHub's `main` says version 2, the latest
- **THEN** there is nothing to update for `a`

### Requirement: Opening the pull requests
With `--pr`, `frip update` SHALL push each instance's update to GitHub as one commit on a new branch `frip/update-<date>-<n>`, never changing a branch that exists there, and SHALL open a pull request from it into the default branch and print its address. frip SHALL NOT merge a pull request or turn on auto-merge.

#### Scenario: One pull request per repository
- **WHEN** `a` and `b` are behind on `github/settings`, and the user runs `frip update --pr` in the root and agrees
- **THEN** each has one new pull request on GitHub from `frip/update-<date>-1`, and frip prints both addresses

#### Scenario: Only conflicts
- **WHEN** every unit `a` is behind on conflicts
- **THEN** the conflicts are reported and nothing is pushed or opened for `a`

### Requirement: What the pull request says
The pull request's title SHALL be the commit's subject. Its description SHALL list the units with their old and new versions, and the units left out because of a conflict. When `github/settings` is among the updated units, it SHALL say that merging applies the settings and that the Terraform plan should be read first.

#### Scenario: Settings in the update
- **WHEN** the update of `a` includes `github/settings` 1 to 2
- **THEN** the description names both versions and says to read the Terraform plan before merging

### Requirement: One question for all pull requests
With `--pr` on a terminal, `frip update` SHALL show every instance's planned changes and then ask once, naming the repositories it will push to. `--yes` SHALL skip the question. When the answer is no, nothing SHALL be pushed or opened.

#### Scenario: Agreeing once
- **WHEN** 13 instances have updates and the user answers yes
- **THEN** 13 pull requests are opened without another question

#### Scenario: Declining
- **WHEN** the user answers no
- **THEN** nothing is pushed and no pull request is opened

### Requirement: One open update at a time
With `--pr`, `frip update` SHALL skip an instance whose GitHub repository has an open pull request from a `frip/update-` branch of that same repository, and SHALL print that pull request's address.

#### Scenario: Run twice
- **WHEN** the user runs `frip update --pr` again before merging `a`'s pull request
- **THEN** `a` is skipped with the address of the open pull request, and no second one is opened

### Requirement: Failures while opening pull requests
With `--pr`, an instance that cannot be fetched, pushed or given a pull request SHALL be reported with the reason while the others continue, and frip SHALL then exit with a non-zero status. When the push succeeded but the pull request could not be opened, frip SHALL print the address where the user can open it.

#### Scenario: One push refused
- **WHEN** GitHub refuses the push for `a` and `b` can be updated
- **THEN** `b` gets its pull request, `a` is reported with the reason, and the exit status is not zero

#### Scenario: Pull request not opened
- **WHEN** the push for `a` succeeds and opening the pull request fails
- **THEN** frip names the pushed branch and prints the address where a pull request can be opened from it

### Requirement: What pull requests need
With `--pr`, frip SHALL stop before planning and say how to fix it when `gh` is missing or not signed in. An instance without a GitHub origin SHALL be skipped with a warning, which does not change the exit status.

#### Scenario: Not signed in
- **WHEN** `gh` has no login
- **THEN** frip says to run `gh auth login`, and nothing is fetched or pushed

#### Scenario: Repository elsewhere
- **WHEN** `c` has no GitHub origin
- **THEN** `c` is skipped with a warning and the others get their pull requests

## MODIFIED Requirements

### Requirement: Changes land on a new branch
Without `--pr`, `frip update` SHALL commit each instance's changes, including its updated `.fripouille.yml`, to a new branch named `frip/update-<date>-<n>` created from the instance's head commit, and SHALL NOT change the branch, index or files the user has checked out. When `root_subpath` is set, it SHALL also add a worktree for that branch next to the instance's folder. Without `--pr`, frip SHALL NOT push or make network requests.

#### Scenario: Plain repository
- **WHEN** instance `a` without `root_subpath` gets one clean update
- **THEN** branch `frip/update-…` exists in `a` with one commit, and `a`'s checked-out branch, index and files are unchanged

#### Scenario: Worktree layout
- **WHEN** `root_subpath` is `main` and instance `p` at `p/main` gets an update
- **THEN** a worktree for the new branch exists at `p/frip-update-…`, and `p/main` is unchanged

#### Scenario: Nothing to update
- **WHEN** every managed unit of instance `a` is at the latest version
- **THEN** no branch is created for `a`

### Requirement: Uncommitted changes
`frip update` SHALL merge from the committed file, not the working file (at the instance's head commit, or with `--pr` at the commit it starts from), and SHALL leave uncommitted changes in the instance as they are. Without `--pr`, for each file it updates whose working copy differs from the head commit, the plan SHALL say that the uncommitted changes are not included.

#### Scenario: Edit in progress
- **WHEN** instance `a` has an uncommitted edit in `mk/go.mk` and a newer version of `make/go` exists
- **THEN** the new branch's `mk/go.mk` is the merge from the committed file, `a`'s working `mk/go.mk` still has the edit, and the plan names `mk/go.mk` as having uncommitted changes not included

### Requirement: Review before writing
On a terminal, `frip update` without `--pr` SHALL show each instance's planned changes as a diff and ask before creating its branch. Without a terminal, with or without `--pr`, it SHALL only print the plan unless `--yes` is given.

#### Scenario: Piped output
- **WHEN** the user runs `frip update | less` without `--yes`
- **THEN** the plan is printed and no branch or file is created
