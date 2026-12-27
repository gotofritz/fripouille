# Spec Delta

## ADDED Requirements

### Requirement: Hub root
The hub SHALL hold a `root`: the folder frip looks under for projects, as an absolute path or a path starting with `~/`, which is read relative to the user's home directory. `frip init` SHALL set it. frip SHALL reject a relative `root` with an error naming `hub.yml` and `root`.

#### Scenario: Home-relative root
- **WHEN** the hub has `root: ~/work` and the home directory is `/home/me`
- **THEN** the root from the hub is `/home/me/work`

#### Scenario: Relative root
- **WHEN** the hub has `root: work`
- **THEN** frip exits with a non-zero status, and the error names `hub.yml` and `root`

## MODIFIED Requirements

### Requirement: Hub location
frip SHALL keep the hub in `hub.yml` at the top of the store. The hub is created by `frip init`; other commands SHALL NOT create it.

#### Scenario: First run
- **WHEN** `frip init` has created the store at `~/.local/share/fripouille` and `frip discover` registers project `a`
- **THEN** `~/.local/share/fripouille/hub.yml` lists `a`, committed in the store

### Requirement: Hub content
The hub SHALL hold a `root`, an `instances` map from project name to `path` and `github`, and an `ignored` list. Each `ignored` entry SHALL be an absolute path or a path starting with `~/`, and MAY use gitignore-style wildcards (`*`, `?`, `[...]`, `**`). A folder whose absolute path matches an entry SHALL be ignored, together with everything under it. frip SHALL write the hub with sorted keys and lists, so the same content gives the same bytes.

#### Scenario: Stable file
- **WHEN** `frip discover` runs twice on an unchanged tree
- **THEN** `hub.yml` is byte-identical after both runs

#### Scenario: Wildcard entry
- **WHEN** `ignored` has `~/work/clientA/*/old` and the home folder is `/home/me`
- **THEN** `/home/me/work/clientA/p2/old` and everything under it are ignored

#### Scenario: Independent of the root
- **WHEN** `ignored` has `~/work/scratch` and the user runs `frip discover --root ~/work` and later `frip discover --root ~`
- **THEN** neither run reports `scratch`
