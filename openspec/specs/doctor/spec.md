# doctor Specification

## Purpose

`frip doctor` reports where frip's config, store and root are and which
strands it supports, without writing anything, so the user can find them.

## Requirements

### Requirement: Doctor report
`frip doctor` SHALL print, one per line, the config file's path (or that there is none and defaults apply), the store folder, the root recorded in the store's hub, and the names of the strands frip supports. Paths under the home folder SHALL be shown as `~/…`. It SHALL NOT write anything and SHALL exit with status zero when every item is found.

#### Scenario: Set up machine
- **WHEN** there is no config, the store is at `~/.local/share/fripouille` and its hub's root is `~/work`
- **THEN** `frip doctor` prints that there is no config, the store `~/.local/share/fripouille`, the root `~/work` and the strand `make`, and exits with status zero

#### Scenario: Moved store
- **WHEN** the config at `~/.config/fripouille/fripouille.yml` sets `store: ~/sync/frip` and that store exists
- **THEN** `frip doctor` prints the config path and the store `~/sync/frip`

### Requirement: Doctor without a store
`frip doctor` SHALL run when there is no store. It SHALL print the store folder it looked in, say that there is no store there and to run `frip init`, print the root as unknown, still print the config and strands lines, and exit with a non-zero status.

#### Scenario: Not initialised
- **WHEN** no store exists and the user runs `frip doctor`
- **THEN** it names the store folder, says to run `frip init`, prints the strands, exits with a non-zero status and creates nothing

### Requirement: Doctor with a bad config
When the config cannot be read, `frip doctor` SHALL print the error on the config line, still print every other line it can, and exit with a non-zero status. A config with the old `root` setting SHALL be reported with the `frip init` hint, and its other settings SHALL still be used to find the store.

#### Scenario: Old root setting
- **WHEN** the config has `root: ~/work` and `store: ~/sync/frip`, and that store exists
- **THEN** the config line names the old `root` setting and `frip init`, the store line shows `~/sync/frip`, and the exit status is non-zero
