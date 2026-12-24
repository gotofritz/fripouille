# Spec Delta

## Purpose

`frip init` sets frip up on a machine: it creates the store that holds the
hub, and a config naming the store and the root. Every other command needs
the store to exist.

## ADDED Requirements

### Requirement: Store required
Every command except `init`, `version` and `help` SHALL check, before doing anything else, that the store holds a `hub.yml`. When it does not, the command SHALL fail with a non-zero exit status, naming the store folder it looked in and telling the user to run `frip init`. A missing config file SHALL NOT be an error: frip then looks for the store at its default location.

#### Scenario: Not initialised
- **WHEN** no store exists and the user runs `frip discover`
- **THEN** frip exits with a non-zero status, names the store folder, says to run `frip init`, and writes nothing

#### Scenario: No config, default store
- **WHEN** there is no config file and the default store holds a `hub.yml`
- **THEN** `frip discover` runs with default settings

### Requirement: Init asks for the store and the root
On a terminal, `frip init` SHALL ask for the store folder and the root folder, offering for each the current config's value if there is one, otherwise the default store location and the current folder. An empty answer SHALL take the offered value. Without a terminal it SHALL NOT ask: `--store` and `--root` give the answers, `--yes` takes the offered values, and without them it SHALL fail with a non-zero exit status before writing anything.

#### Scenario: Accepting the suggestions
- **WHEN** the user runs `frip init` in `~/work` on a terminal with no config, and presses enter at both questions
- **THEN** the store is `~/.local/share/fripouille` and the root is `~/work`

#### Scenario: Without a terminal
- **WHEN** the user runs `frip init --store ~/frip-store --root ~/work` without a terminal
- **THEN** nothing is asked and the store is created at `~/frip-store` with root `~/work`

#### Scenario: Without a terminal or answers
- **WHEN** the user runs `frip init` without a terminal and without `--store`, `--root` or `--yes`
- **THEN** frip exits with a non-zero status naming those flags, and writes nothing

### Requirement: Init creates the store
`frip init` SHALL create the store folder as a git repository holding an empty `hub.yml`, committed. When the chosen folder already holds a store (a git repository with `hub.yml`), it SHALL use it unchanged. When the folder exists, is not empty and is not a store, it SHALL fail with a non-zero exit status naming the folder, before writing anything.

#### Scenario: New store
- **WHEN** `frip init` is given a store folder that does not exist
- **THEN** that folder is a git repository with one commit adding an empty `hub.yml`

#### Scenario: Existing store
- **WHEN** `frip init` is given a folder that is already a store, such as one cloned from another machine
- **THEN** the store is unchanged and the config points at it

#### Scenario: Folder in use
- **WHEN** `frip init` is given `~/Documents`, which holds other files and no `hub.yml`
- **THEN** frip exits with a non-zero status naming `~/Documents`, and nothing is written

### Requirement: Init writes the config
When no config file exists, `frip init` SHALL create it holding only `store` and `root`. When one exists, it SHALL NOT change it: if the chosen store or root differ from the config's, it SHALL print the lines to change.

#### Scenario: First config
- **WHEN** `frip init` runs with no config file and the answers `~/frip-store` and `~/work`
- **THEN** the config file holds exactly `store: ~/frip-store` and `root: ~/work`

#### Scenario: Existing config kept
- **WHEN** a config with `ignore: [archive/]` exists and `frip init` is given a store different from the config's
- **THEN** the config file is unchanged and frip prints the `store:` line to put in it

### Requirement: Init brings an earlier hub
When `hub.yml` exists next to the config file, where earlier versions of frip kept it, and the store is new, `frip init` SHALL put its content in the store's `hub.yml` instead of an empty hub, remove the old file, and say so.

#### Scenario: Hub from an earlier version
- **WHEN** `~/.config/fripouille/hub.yml` lists instance `a` and `frip init` creates a new store
- **THEN** the store's committed `hub.yml` lists `a`, the old file no longer exists, and a message says it was moved
