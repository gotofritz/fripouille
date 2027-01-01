# forget Specification

## Purpose

`frip forget` takes a repository out of frip in one step: out of the hub, and its
`.fripouille.yml` out of the repository. What frip copied there stays, and belongs to
the repository from then on.

## Requirements

### Requirement: Forget command
`frip forget [<name>]` SHALL remove an instance from the hub, add its folder's path to the hub's `ignored` list, in one commit of the store, and delete the `.fripouille.yml` at the top of its folder, without committing that. It SHALL print what is left to do and how to take the repository back.

#### Scenario: Known repository
- **WHEN** the hub has instance `docs` at `/home/me/work/docs`, and the user runs `frip forget docs` and agrees
- **THEN** the hub has no instance `docs`, `ignored` has `/home/me/work/docs`, the store has one new commit, and `git status` in `docs` shows `.fripouille.yml` as deleted and nothing else

#### Scenario: No longer seen
- **WHEN** `docs` was forgotten
- **THEN** neither `frip status` nor `frip discover` in the root reports it

#### Scenario: File already deleted
- **WHEN** `docs` is in the hub and its folder has no `.fripouille.yml`
- **THEN** `frip forget docs` changes only the hub

### Requirement: Which repository to forget
Without a name, `frip forget` SHALL take the instance that holds the working folder, or the repository around it that has a `.fripouille.yml` and is not in the hub yet. When there is none, or when the hub has no instance of the given name, it SHALL exit with a non-zero status, change nothing, and name the instances there are.

#### Scenario: In a folder of the repository
- **WHEN** the user runs `frip forget` in `~/work/docs/content` and agrees
- **THEN** `docs` is forgotten

#### Scenario: Not in the hub yet
- **WHEN** a colleague's `docs` has a `.fripouille.yml`, the hub does not have it, and the user runs `frip forget` in it and agrees
- **THEN** the file is deleted and `ignored` has its path

#### Scenario: In the root
- **WHEN** the user runs `frip forget` in `~/work`
- **THEN** nothing changes, and the error shows `frip forget <name>` with the instances

### Requirement: Forget asks first
`frip forget` SHALL say what it will delete and ask once, unless `--yes` is given. Any answer but yes SHALL change nothing. Without a terminal and without `--yes`, it SHALL exit with a non-zero status, change nothing, and name `--yes`.

#### Scenario: No terminal
- **WHEN** an agent runs `frip forget docs` without a terminal
- **THEN** nothing changes, and the error names `--yes`

### Requirement: Unsaved instance file
Without `--pr`, `frip forget` SHALL refuse, changing nothing, when `.fripouille.yml` has changes that are not committed, or git does not have the file, and say so. Changes in other files SHALL NOT matter.

#### Scenario: Changed file
- **WHEN** `.fripouille.yml` in `docs` has a change that is not committed
- **THEN** `frip forget docs --yes` exits with a non-zero status, and the file and the hub are as before

#### Scenario: Other work
- **WHEN** `docs` has changes in `README.md` only
- **THEN** `docs` is forgotten, and the changes are still there

### Requirement: Forget with a pull request
With `--pr`, frip SHALL delete `.fripouille.yml` in a pull request from a branch `frip/forget-<date>-<n>`, made from the default branch on GitHub, and SHALL change nothing in the folder. It SHALL change the hub only once the pull request is open. The pull request SHALL merge by itself under the conditions of `frip update --pr`, and otherwise stay open with the reason. When the default branch has no `.fripouille.yml`, frip SHALL open none and change only the hub.

#### Scenario: Pull request
- **WHEN** `main` of `docs` requires the check `qa`, and the user runs `frip forget docs --pr` and agrees
- **THEN** a pull request deletes `.fripouille.yml` and nothing else, it merges by itself after `qa` succeeds, and `docs` is out of the hub and ignored

#### Scenario: Archived on GitHub
- **WHEN** GitHub refuses the push because `docs` is archived
- **THEN** the hub is as before, and the error suggests `frip forget docs` without `--pr`

### Requirement: Open pull requests of frip
With `--pr`, when the repository has an open pull request from one of frip's own branches, `frip forget` SHALL change nothing, print its address and exit with a non-zero status. Without `--pr`, when the hub says that the instance waits for the pull request that registers it, `frip forget` SHALL say to close that one.

#### Scenario: Update still open
- **WHEN** `docs` has an open pull request from `frip update --pr`, and the user runs `frip forget docs --pr`
- **THEN** the hub is as before, and the error has that pull request's address

#### Scenario: Registration still open
- **WHEN** `docs` waits for the pull request of `frip discover --pr`, and the user runs `frip forget docs` and agrees
- **THEN** `docs` is forgotten, and frip says to close that pull request

### Requirement: Folder that is gone
When the instance's folder does not exist, `frip forget <name>` SHALL remove the instance from the hub and change nothing else, also with `--pr`.

#### Scenario: Deleted repository
- **WHEN** the hub has instance `old` whose folder does not exist, and the user runs `frip forget old` and agrees
- **THEN** the hub has no instance `old`, `ignored` is unchanged, and `frip status` no longer lists `old` under `missing`

### Requirement: What forget leaves alone
`frip forget` SHALL keep every other file of the repository, the shared ones included, and the versions in the store that came from it. Without `--pr` it SHALL make no network request.

#### Scenario: Shared files
- **WHEN** `docs` has `mk/common.mk` and is forgotten
- **THEN** `mk/common.mk` is as before, and `make help` works

#### Scenario: Source of a version
- **WHEN** version 2 of `make/common` came from `docs`, and `docs` is forgotten
- **THEN** `frip update` brings version 2 to the other repositories as before
