# Spec Delta

## ADDED Requirements

### Requirement: Store setting
The config SHALL accept an optional top-level `store` folder, where `~/` and relative paths are expanded as for `root`.

#### Scenario: Store with home folder
- **WHEN** the config contains `store: ~/frip-store`
- **THEN** frip uses the folder `frip-store` in the user's home folder as the store

## MODIFIED Requirements

### Requirement: Shared settings
The config SHALL accept, at the top level so that every command can use them, an optional `root` folder, an optional `ignore` list of gitignore-style patterns, an optional `root_subpath` folder name, and an optional `max_depth` integer of 0 or more that defaults to 2. frip SHALL only read this file, except that `frip init` creates it when it does not exist.

#### Scenario: Defaults
- **WHEN** the config file is absent or empty
- **THEN** `root` is unset, `ignore` is empty, `root_subpath` is unset and `max_depth` is 2

#### Scenario: All settings given
- **WHEN** the config contains `{ root: /home/me/work, ignore: [archive/], root_subpath: main, max_depth: 3 }`
- **THEN** discovery uses those four values

#### Scenario: Ignoring a repository leaves the config alone
- **WHEN** the user tells `frip discover` to ignore a new repository
- **THEN** the config file is unchanged
