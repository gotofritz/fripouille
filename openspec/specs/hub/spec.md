# hub Specification

## Purpose

The hub is frip's own record, on this machine, of the repositories it
knows, the ones the user chose to ignore and, in later changes, the
canonical version of every unit.

## Requirements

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

### Requirement: Instances that wait
While an instance waits for the pull request that adds its `.fripouille.yml`, its entry in the hub SHALL also hold the address of that pull request, as `pull`.

#### Scenario: Waiting instance
- **WHEN** `frip discover --pr` opens `https://github.com/me/b/pull/1` for `b`
- **THEN** the hub's instance `b` has its `path`, its `github` and that address as `pull`

### Requirement: Hub writes and hand edits
frip SHALL write the hub atomically (a complete file or the previous one, never a partial file), and only when its content changes. The user MAY edit the hub by hand, for example to remove an `ignored` entry and undo an "ignore" answer: frip SHALL keep every entry it loads, and comments MAY be lost when frip next writes the file. frip SHALL fail with a non-zero exit status, naming the file, when the hub is not valid YAML or has an unknown key, before changing anything.

#### Scenario: Corrupt hub
- **WHEN** `hub.yml` is not valid YAML
- **THEN** `frip discover` exits with a non-zero status naming `hub.yml`, and no file is written

#### Scenario: Undo an ignore
- **WHEN** the user deletes `/home/me/work/b` from `ignored` by hand and runs `frip discover`
- **THEN** `b` is reported as `new` again

#### Scenario: Hand edit kept
- **WHEN** the user adds `~/work/archive` to `ignored` by hand and `frip discover` registers project `a`
- **THEN** `hub.yml` lists `a` and still has `~/work/archive` in `ignored`

### Requirement: Hub root
The hub SHALL hold a `root`: the folder frip looks under for projects, as an absolute path or a path starting with `~/`, which is read relative to the user's home directory. `frip init` SHALL set it. frip SHALL reject a relative `root` with an error naming `hub.yml` and `root`.

#### Scenario: Home-relative root
- **WHEN** the hub has `root: ~/work` and the home directory is `/home/me`
- **THEN** the root from the hub is `/home/me/work`

#### Scenario: Relative root
- **WHEN** the hub has `root: work`
- **THEN** frip exits with a non-zero status, and the error names `hub.yml` and `root`

### Requirement: Ignored folders are not instances
When frip adds a folder to `ignored`, it SHALL remove any instance at that path from the hub, in the same commit of the store.

#### Scenario: Ignored in discover
- **WHEN** the hub has instance `docs`, its `.fripouille.yml` was deleted, and the user answers "ignore" for it in `frip discover`
- **THEN** the hub has no instance `docs`, and `ignored` has its path
