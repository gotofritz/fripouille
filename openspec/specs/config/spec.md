# config Specification

## Purpose

Defines where frip finds its optional user config file, how a missing or
invalid file is handled, and the settings the discover command reads from it.

## Requirements

### Requirement: Default config location
frip SHALL read its config from `$XDG_CONFIG_HOME/fripouille/fripouille.yml`, or from `~/.config/fripouille/fripouille.yml` when `XDG_CONFIG_HOME` is unset or empty.

#### Scenario: XDG_CONFIG_HOME is set
- **WHEN** `XDG_CONFIG_HOME` is `/tmp/cfg` and `/tmp/cfg/fripouille/fripouille.yml` exists
- **THEN** frip uses the settings from that file

#### Scenario: XDG_CONFIG_HOME is unset
- **WHEN** `XDG_CONFIG_HOME` is unset and `~/.config/fripouille/fripouille.yml` exists
- **THEN** frip uses the settings from that file

### Requirement: Missing default config is not an error
When the config file does not exist, frip SHALL run with default settings and SHALL NOT report an error.

#### Scenario: No config file anywhere
- **WHEN** the user runs `frip discover` and the config file does not exist
- **THEN** discovery runs with default settings and exits with status 0

### Requirement: Invalid config is rejected
frip SHALL fail with a non-zero exit status, before discovering anything, when the config file is not valid YAML, has an unknown key, or has a value of the wrong type or range. The error SHALL name the file and the offending key.

#### Scenario: Unknown key
- **WHEN** the config contains `max_deph: 3`
- **THEN** frip exits with a non-zero status and the error names `max_deph`

#### Scenario: Negative depth
- **WHEN** the config contains `max_depth: -1`
- **THEN** frip exits with a non-zero status and the error names `max_depth`

### Requirement: Shared settings
The config SHALL accept, at the top level so that every command can use them, an optional `store` folder, an optional `root_subpath` folder name, and an optional `max_depth` integer of 0 or more that defaults to 2. frip SHALL only read this file, except that `frip init` creates it when it does not exist and the store is not in its default place. An `ignore` setting SHALL be rejected with an error naming the file and saying that the ignore list is now the hub's `ignored` list.

#### Scenario: Defaults
- **WHEN** the config file is absent or empty
- **THEN** `store` is unset, `root_subpath` is unset and `max_depth` is 2

#### Scenario: All settings given
- **WHEN** the config contains `{ store: ~/frip-store, root_subpath: main, max_depth: 3 }`
- **THEN** frip uses those three values

#### Scenario: Ignoring a repository leaves the config alone
- **WHEN** the user tells `frip discover` to ignore a new repository
- **THEN** the config file is unchanged

#### Scenario: Old ignore setting
- **WHEN** the config contains `ignore: [archive/]`
- **THEN** frip exits with a non-zero status, and the error names the config file, `ignore` and the hub's `ignored` list

### Requirement: Store setting
The config SHALL accept an optional top-level `store` folder. A `store` starting with `~/` SHALL be read relative to the user's home directory, and a relative `store` relative to the folder holding the config file.

#### Scenario: Store with home folder
- **WHEN** the config contains `store: ~/frip-store`
- **THEN** frip uses the folder `frip-store` in the user's home folder as the store

#### Scenario: Relative store
- **WHEN** the config file `/etc/frip/frip.yml` contains `store: data`
- **THEN** frip uses `/etc/frip/data` as the store

### Requirement: Old root setting
A `root` setting in the config SHALL be rejected with an error naming the file and saying that the root is now the hub's `root`, set by `frip init`. `frip init` itself SHALL still run with such a config.

#### Scenario: Old root setting
- **WHEN** the config contains `root: ~/work` and the user runs `frip discover`
- **THEN** frip exits with a non-zero status, and the error names the config file, `root`, the hub's `root` and `frip init`
