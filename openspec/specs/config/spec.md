# config Specification

## Purpose

Defines where frip finds its optional user config file, how a missing or
invalid file is handled, and the settings the survey command reads from it.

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
When no `--config` is given and the default file does not exist, frip SHALL run with default settings and SHALL NOT report an error.

#### Scenario: No config file anywhere
- **WHEN** the user runs `frip survey` and the default config file does not exist
- **THEN** the survey runs with default settings and exits with status 0

### Requirement: Explicit config file
When `--config FILE` is given, frip SHALL read settings from FILE only, and SHALL fail with a non-zero exit status and a message naming FILE when it cannot be read.

#### Scenario: Explicit file is used
- **WHEN** the user runs `frip survey --config ./frip.yml` and the file exists
- **THEN** frip uses the settings from `./frip.yml` and ignores the default file

#### Scenario: Explicit file is missing
- **WHEN** the user runs `frip survey --config ./missing.yml` and the file does not exist
- **THEN** frip exits with a non-zero status and the error message names `./missing.yml`

### Requirement: Invalid config is rejected
frip SHALL fail with a non-zero exit status, before surveying anything, when the config file is not valid YAML, has an unknown key, or has a value of the wrong type or range. The error SHALL name the file and the offending key.

#### Scenario: Unknown key
- **WHEN** the config contains `survey: { max_deph: 3 }`
- **THEN** frip exits with a non-zero status and the error names `max_deph`

#### Scenario: Negative depth
- **WHEN** the config contains `survey: { max_depth: -1 }`
- **THEN** frip exits with a non-zero status and the error names `max_depth`

### Requirement: Survey settings
The config SHALL accept, under `survey`, an optional `root` folder, an optional `ignore` list of gitignore-style patterns, an optional `root_subpath` folder name, and an optional `max_depth` integer of 0 or more that defaults to 2.

#### Scenario: Defaults
- **WHEN** the config file is absent or has no `survey` section
- **THEN** `root` is unset, `ignore` is empty, `root_subpath` is unset and `max_depth` is 2

#### Scenario: All settings given
- **WHEN** the config contains `survey: { root: /home/me/work, ignore: [archive/], root_subpath: main, max_depth: 3 }`
- **THEN** the survey uses those four values

### Requirement: Config root path forms
A `survey.root` starting with `~/` SHALL be read relative to the user's home directory, and a relative `survey.root` SHALL be read relative to the folder holding the config file.

#### Scenario: Home-relative root
- **WHEN** the config contains `survey: { root: ~/work }` and the home directory is `/home/me`
- **THEN** the survey root from config is `/home/me/work`

#### Scenario: Relative root
- **WHEN** the config file `/etc/frip/frip.yml` contains `survey: { root: work }`
- **THEN** the survey root from config is `/etc/frip/work`
