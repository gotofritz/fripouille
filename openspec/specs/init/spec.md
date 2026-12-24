# init Specification

## Purpose

`frip init` sets frip up on a machine: it creates the store that holds the
hub, records the root in the hub, and writes a config only when the store
is not in its default place. Every other command needs the store to exist.

## Requirements

### Requirement: Store required
Every command except `init`, `doctor`, `version` and `help` SHALL check, before doing anything else, that the store holds a `hub.yml`. When it does not, the command SHALL fail with a non-zero exit status, naming the store folder it looked in and telling the user to run `frip init`. A missing config file SHALL NOT be an error: frip then looks for the store at its default location.

#### Scenario: Not initialised
- **WHEN** no store exists and the user runs `frip discover`
- **THEN** frip exits with a non-zero status, names the store folder, says to run `frip init`, and writes nothing

#### Scenario: No config, default store
- **WHEN** there is no config file and the default store holds a `hub.yml`
- **THEN** `frip discover` runs with default settings

#### Scenario: Doctor before init
- **WHEN** no store exists and the user runs `frip doctor`
- **THEN** doctor runs and reports the missing store instead of the Store required error

### Requirement: Init asks for the store and the root
On a terminal, `frip init` SHALL ask for the store folder and the root folder, and an empty answer SHALL take the offered value. It SHALL offer as the store the config's `store`, else the default store location; and as the root the chosen store's hub `root`, else an old config's `root`, else the current folder.

#### Scenario: Accepting the suggestions
- **WHEN** the user runs `frip init` in `~/work` on a terminal with no config, and presses enter at both questions
- **THEN** the store is `~/.local/share/fripouille` and the root is `~/work`

### Requirement: Init without a terminal
Without a terminal, `frip init` SHALL NOT ask: `--store` and `--root` give the answers, and `--yes` takes the offered values. Without any of them it SHALL fail with a non-zero exit status before writing anything.

#### Scenario: Without a terminal
- **WHEN** the user runs `frip init --store ~/frip-store --root ~/work` without a terminal
- **THEN** nothing is asked and the store is created at `~/frip-store` with root `~/work`

#### Scenario: Without a terminal or answers
- **WHEN** the user runs `frip init` without a terminal and without `--store`, `--root` or `--yes`
- **THEN** frip exits with a non-zero status naming those flags, and writes nothing

### Requirement: Init creates the store
`frip init` SHALL create the store folder as a git repository holding a `hub.yml` with the chosen `root` and nothing else, committed. When the chosen folder already holds a store (a git repository with `hub.yml`), it SHALL use it, and when that hub's `root` differs from the chosen root it SHALL set it and commit. When the folder exists, is not empty and is not a store, it SHALL fail with a non-zero exit status naming the folder, before writing anything.

#### Scenario: New store
- **WHEN** `frip init` is given a store folder that does not exist and the root `~/work`
- **THEN** that folder is a git repository with one commit adding a `hub.yml` that holds `root: ~/work`

#### Scenario: Existing store
- **WHEN** `frip init` is given a folder that is already a store, such as one cloned from another machine, and the root its hub already has
- **THEN** the store is unchanged

#### Scenario: Existing store, new root
- **WHEN** `frip init` is given an existing store whose hub has `root: ~/work` and the root `~/code`
- **THEN** the hub has `root: ~/code`, committed in the store, and nothing else in it changed

#### Scenario: Folder in use
- **WHEN** `frip init` is given `~/Documents`, which holds other files and no `hub.yml`
- **THEN** frip exits with a non-zero status naming `~/Documents`, and nothing is written

### Requirement: Init writes the config only for a moved store
When no config file exists, `frip init` SHALL create it holding only `store` if the chosen store is not the default location, and SHALL NOT create it otherwise. When a config file exists, `frip init` SHALL NOT change it. Instead it SHALL print the `store:` line to put in it when the chosen store differs from the config's, and say to delete its `root:` line when it has one.

#### Scenario: Default store, no config
- **WHEN** `frip init` runs with no config file and the answers `~/.local/share/fripouille` and `~/work`
- **THEN** no config file is created, and the hub holds `root: ~/work`

#### Scenario: Moved store, no config
- **WHEN** `frip init` runs with no config file and the answers `~/frip-store` and `~/work`
- **THEN** the config file holds exactly `store: ~/frip-store`

#### Scenario: Existing config kept
- **WHEN** a config with `root: ~/work` exists and `frip init` is given a store different from the config's
- **THEN** the config file is unchanged, and frip prints the `store:` line to put in it and says to delete the `root:` line

### Requirement: Init brings an earlier hub
When `hub.yml` exists next to the config file, where earlier versions of frip kept it, and the store is new, `frip init` SHALL put its content in the store's `hub.yml` instead of an empty hub, remove the old file, and say so.

#### Scenario: Hub from an earlier version
- **WHEN** `~/.config/fripouille/hub.yml` lists instance `a` and `frip init` creates a new store
- **THEN** the store's committed `hub.yml` lists `a`, the old file no longer exists, and a message says it was moved
