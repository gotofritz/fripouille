# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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


## REMOVED Requirements

### Requirement: Config root path forms
**Reason**: The root moves to the hub (see the hub's `root`), so the config no longer has a `root`.
**Migration**: Run `frip init`, which offers the old config's `root`, records it in the hub, and says to delete the `root:` line from the config.
