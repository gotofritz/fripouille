## ADDED Requirements

### Requirement: Forget command
`frip forget <name>` SHALL remove the instance `<name>` from the hub and, when its folder exists, add the folder's path to the hub's `ignored` list, in one commit of the store. It SHALL print what it did and how to take the repository back. It SHALL ask nothing.

#### Scenario: Known repository
- **WHEN** the hub has instance `docs` at `/home/me/work/docs` and the user runs `frip forget docs`
- **THEN** the hub has no instance `docs`, `ignored` has `/home/me/work/docs`, the store has one new commit, and neither `frip status` nor `frip discover` in the root reports `docs`

#### Scenario: Folder is gone
- **WHEN** the hub has instance `old` whose folder does not exist, and the user runs `frip forget old`
- **THEN** the hub has no instance `old`, `ignored` is unchanged, and `frip status` no longer lists `old` under `missing`

#### Scenario: Unknown name
- **WHEN** the user runs `frip forget dosc` and the hub has no such instance
- **THEN** frip exits with a non-zero status, names the instances there are, and changes nothing

### Requirement: Forget the current repository
Without a name, `frip forget` SHALL forget the instance that holds the working folder. When none does, it SHALL exit with a non-zero status, change nothing, and name `frip forget <name>` and `frip discover`.

#### Scenario: In a folder of the repository
- **WHEN** the user runs `frip forget` in `~/work/docs/content`
- **THEN** `docs` is forgotten

#### Scenario: Not a known repository
- **WHEN** the user runs `frip forget` in a repository that the hub does not have
- **THEN** nothing changes, and the error says how to ignore one that frip does not know

### Requirement: What forget leaves alone
`frip forget` SHALL change nothing in the repository and make no network request. Versions of units that came from it SHALL stay in the store. When the instance waits for a pull request, frip SHALL print its address and leave it open.

#### Scenario: Unsaved changes
- **WHEN** `docs` has uncommitted changes and the user runs `frip forget docs`
- **THEN** it is forgotten, and its files, its branches and `git status` there are as before

#### Scenario: Taken back
- **WHEN** `docs` was forgotten, and the user runs `frip discover` in it on a terminal and answers yes
- **THEN** `docs` is a known instance again, with the versions under `synced` it had before

### Requirement: Commands in an ignored repository
`frip status`, `frip setup`, `frip update` and `frip adopt`, run in a repository that an entry of `ignored` matches, SHALL exit with a non-zero status, change nothing, name the entry, and say to run `frip discover` there to take the repository back.

#### Scenario: Update after forgetting
- **WHEN** `docs` was forgotten and the user runs `frip update` in it
- **THEN** there is no new branch, and the error names `/home/me/work/docs` and `frip discover`
