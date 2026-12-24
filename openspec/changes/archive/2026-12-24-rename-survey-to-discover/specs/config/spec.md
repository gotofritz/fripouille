# Spec Delta

## REMOVED Requirements

### Requirement: Explicit config file
**Reason**: There is one hub per machine, so canonical unit versions have one home; a second config file would mean a second hub with its own numbering.
**Migration**: Put settings in `$XDG_CONFIG_HOME/fripouille/fripouille.yml`; tests isolate themselves with `XDG_CONFIG_HOME`.

## MODIFIED Requirements

### Requirement: Missing default config is not an error
When the config file does not exist, frip SHALL run with default settings and SHALL NOT report an error.

#### Scenario: No config file anywhere
- **WHEN** the user runs `frip discover` and the config file does not exist
- **THEN** discovery runs with default settings and exits with status 0

### Requirement: Shared settings
The config SHALL accept, at the top level so that every command can use them, an optional `root` folder, an optional `root_subpath` folder name, and an optional `max_depth` integer of 0 or more that defaults to 2. frip SHALL only read this file, never write it. An `ignore` setting SHALL be rejected with an error naming the file and saying that the ignore list is now the hub's `ignored` list.

#### Scenario: Defaults
- **WHEN** the config file is absent or empty
- **THEN** `root` is unset, `root_subpath` is unset and `max_depth` is 2

#### Scenario: All settings given
- **WHEN** the config contains `{ root: /home/me/work, root_subpath: main, max_depth: 3 }`
- **THEN** discovery uses those three values

#### Scenario: Ignoring a repository leaves the config alone
- **WHEN** the user tells `frip discover` to ignore a new repository
- **THEN** the config file is unchanged

#### Scenario: Old ignore setting
- **WHEN** the config contains `ignore: [archive/]`
- **THEN** frip exits with a non-zero status, and the error names the config file, `ignore` and the hub's `ignored` list

