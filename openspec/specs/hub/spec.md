# hub Specification

## Purpose

The hub is frip's own record, on this machine, of the repositories it
knows, the ones the user chose to ignore and, in later changes, the
canonical version of every unit.

## Requirements

### Requirement: Hub location
frip SHALL keep the hub in `hub.yml` next to the config file: `$XDG_CONFIG_HOME/fripouille/hub.yml`, or `~/.config/fripouille/hub.yml` when `XDG_CONFIG_HOME` is unset or empty. A missing hub SHALL be treated as empty and created on the first write.

#### Scenario: First run
- **WHEN** no `hub.yml` exists and `frip discover` registers project `a`
- **THEN** `hub.yml` is created next to the config file and lists `a`

### Requirement: Hub content
The hub SHALL hold an `instances` map from project name to `path` and `github`, and an `ignored` list of absolute paths. frip SHALL write it with sorted keys and lists, so the same content gives the same bytes.

#### Scenario: Stable file
- **WHEN** `frip discover` runs twice on an unchanged tree
- **THEN** `hub.yml` is byte-identical after both runs

### Requirement: Hub written only by frip
frip SHALL write the hub atomically (a complete file or the previous one, never a partial file), and SHALL fail with a non-zero exit status, naming the file, when the hub is not valid YAML or has an unknown key, before changing anything.

#### Scenario: Corrupt hub
- **WHEN** `hub.yml` is not valid YAML
- **THEN** `frip discover` exits with a non-zero status naming `hub.yml`, and no file is written
