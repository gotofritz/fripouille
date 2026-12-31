## ADDED Requirements

### Requirement: New command
`frip new <seed> <name>` SHALL make a git repository called `<name>` from a seed, with one commit on the branch `main` and nothing left uncommitted. The commit SHALL hold the seed's files under the new name, the units the repository should have, and its `.fripouille.yml`. frip SHALL print the folder, the seed with the repository and commit it came from, and the units added.

#### Scenario: Python CLI
- **WHEN** instance `seeds` has the seed `python-cli`, and the user runs `frip new python-cli other-tool`
- **THEN** `other-tool` is a git repository with one commit and no changes, and `frip status` lists no unit as missing from it but `github/settings`

#### Scenario: The seed is not touched
- **WHEN** a repository was made from a seed
- **THEN** every file, branch and index of the seed's repository is as it was

### Requirement: Finding seeds
frip SHALL look for seeds in the `.fripouille.yml` of every instance in the hub whose folder exists. A seed SHALL be named by the last part of its folder. When two seeds share a name, frip SHALL refuse it, and SHALL accept `<instance>/<folder>` for each. For an unknown seed it SHALL exit with a non-zero status and name the seeds there are.

#### Scenario: Same name twice
- **WHEN** the instances `seeds` and `lab` both have a seed `go-cli`, and the user runs `frip new go-cli x`
- **THEN** frip makes nothing and says to use `seeds/go-cli` or `lab/go-cli`

#### Scenario: Unknown seed
- **WHEN** the user runs `frip new rails-app x` and the seeds are `go-cli` and `python-cli`
- **THEN** frip exits with a non-zero status and names both

### Requirement: Listing seeds
`frip new` without arguments SHALL print each seed on standard output with its languages, function and instance, sorted by name, and change nothing. When there is none, it SHALL say how to declare one. `frip new <seed>` without a name SHALL exit with a non-zero status and show the whole command.

#### Scenario: Two seeds
- **WHEN** `seeds` has the seeds `python-cli` and `go-cli`, and the user runs `frip new`
- **THEN** standard output has one line for each, `go-cli` first

#### Scenario: No seeds
- **WHEN** no instance declares a seed
- **THEN** frip says to add `seeds` to a repository's `.fripouille.yml`

### Requirement: Committed files only
frip SHALL take the seed from the head commit of its repository's folder. When the seed's folder has changes that are not committed, it SHALL say on standard error that they are left out. It SHALL refuse a seed whose folder is not in that commit.

#### Scenario: Work in progress
- **WHEN** `python-cli/README.md` has an edit that is not committed
- **THEN** the new repository has the committed `README.md`, and a warning says that changes were left out

### Requirement: The seed's name is replaced
In every path and text file of the seed, frip SHALL replace `seed-app` with the new name, and `seed_app`, `SeedApp` and `SEED_APP` with the new name in the same style. A binary file's content SHALL stay as it is. frip SHALL keep links, and which files can be run.

#### Scenario: Every style
- **WHEN** the seed has `src/seed_app/config.py` with `class SeedAppConfig` and the variable `SEED_APP_LOG`, and the name is `other-tool`
- **THEN** the new repository has `src/other_tool/config.py` with `class OtherToolConfig` and `OTHER_TOOL_LOG`

#### Scenario: Go module
- **WHEN** the seed's `go.mod` has `module github.com/me/seed-app` and the name is `other-tool`
- **THEN** the new `go.mod` has `module github.com/me/other-tool`, and the imports match it

#### Scenario: Script
- **WHEN** the seed's `manage.py` can be run
- **THEN** so can the one in the new repository

### Requirement: Names
The name SHALL start with a lower-case letter, have only lower-case letters, digits and single hyphens, and not end with a hyphen. frip SHALL refuse any other, with a non-zero status and the rule, and SHALL also refuse `seed-app`.

#### Scenario: Capital letters
- **WHEN** the user runs `frip new python-cli OtherTool`
- **THEN** nothing is made, and the error gives the rule

### Requirement: Units of a new repository
frip SHALL leave out of the copy the units that the seed's folder holds, and SHALL add the store's latest version of every unit that `frip setup` would add, for every strand, with their first files and their entries under `synced`. It SHALL leave out units that need something on GitHub to work, and name them. A unit that the store lacks SHALL be left out with a note.

#### Scenario: Seed behind the store
- **WHEN** the seed has `make/python` version 1 and the store has version 2
- **THEN** the new repository has version 2, recorded as such

#### Scenario: Settings
- **WHEN** the store has `github/settings` and `github/pr-title`
- **THEN** the new repository has `github/pr-title`, and frip says to run `frip setup github` once the repository is on GitHub

#### Scenario: The seed's own Makefile
- **WHEN** the seed has a `Makefile` with `BIN := seed-app` and `include mk/go.mk`
- **THEN** the new repository has it with the new name, and no other first `Makefile`

#### Scenario: Lines left for the user
- **WHEN** the seed's `README.md` lacks a link to `CONTRIBUTING.md`
- **THEN** frip prints that line, as `frip setup docs` does

### Requirement: What the seed declares
The new `.fripouille.yml` SHALL have what the seed's repository declares under `components` and `not_needed` for the seed's folder and those in it, with paths from the seed's folder. It SHALL NOT have `seeds`, or name the seed.

#### Scenario: Function
- **WHEN** the seed's repository declares `python-cli: {function: cli}`
- **THEN** the new file declares `.: {function: cli}`, and the repository gets `agents/cli`

#### Scenario: Seed with two components
- **WHEN** the seed `clipper` has the components `clipper/server` and `clipper/extension`
- **THEN** the new repository has the components `server` and `extension`

#### Scenario: Not needed
- **WHEN** the seed's repository has `not_needed: { python-cli: [make/test], .: [docs/license] }`
- **THEN** the new file has `not_needed: { .: [make/test] }`

### Requirement: Where the repository goes
frip SHALL make the repository in the folder `<name>` of the hub's `root`, or in `<name>/<root_subpath>` when that is set, and SHALL record it in the hub. It SHALL refuse a folder `<name>` or an instance of that name that exists, and a hub without a `root`.

#### Scenario: Worktree layout
- **WHEN** `root_subpath` is `main` and the root is `~/work`
- **THEN** the repository is `~/work/other-tool/main`

#### Scenario: Folder exists
- **WHEN** `~/work/other-tool` exists, even empty
- **THEN** frip exits with a non-zero status, names it and changes nothing

### Requirement: All or nothing
When `frip new` fails, or is interrupted, before the repository is complete, it SHALL leave no folder with the new name and no entry in the hub. When only the hub cannot be written, the repository SHALL stay, and frip SHALL say to run `frip discover`.

#### Scenario: Store damaged
- **WHEN** a unit's content in the store does not match its fingerprint
- **THEN** frip exits with a non-zero status, and `~/work/other-tool` does not exist

### Requirement: Seeds that stand alone
frip SHALL refuse a seed, and name the file, when a `Makefile` in it includes a file outside the seed's folder, or a link in it leads there.

#### Scenario: Include from above
- **WHEN** `python-cli/Makefile` has `include ../mk/common.mk`
- **THEN** nothing is made, and the error names that file and line

### Requirement: Nothing from the seed is run
`frip new` SHALL run nothing from the seed, install nothing and make no network request. It SHALL end with the commands that put the repository on GitHub.

#### Scenario: Offline
- **WHEN** there is no network
- **THEN** `frip new python-cli other-tool` works, and prints `gh repo create other-tool --public --source . --push` and `frip setup github`
