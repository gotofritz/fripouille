# hub Delta

## MODIFIED Requirements

### Requirement: Hub content
The hub SHALL hold a `root`, an `instances` map from project name to `path` and `github`, and to `pull`, the address of a pull request, while the instance waits for one, and an `ignored` list. Each `ignored` entry SHALL be an absolute path or a path starting with `~/`, and MAY use gitignore-style wildcards (`*`, `?`, `[...]`, `**`). A folder whose absolute path matches an entry SHALL be ignored, together with everything under it. frip SHALL write the hub with sorted keys and lists, so the same content gives the same bytes.

#### Scenario: Stable file
- **WHEN** `frip discover` runs twice on an unchanged tree
- **THEN** `hub.yml` is byte-identical after both runs

#### Scenario: Wildcard entry
- **WHEN** `ignored` has `~/work/clientA/*/old` and the home folder is `/home/me`
- **THEN** `/home/me/work/clientA/p2/old` and everything under it are ignored

#### Scenario: Independent of the root
- **WHEN** `ignored` has `~/work/scratch` and the user runs `frip discover --root ~/work` and later `frip discover --root ~`
- **THEN** neither run reports `scratch`

#### Scenario: Waiting instance
- **WHEN** `frip discover --pr` opens `https://github.com/me/b/pull/1` for `b`
- **THEN** the hub's instance `b` has its `path`, its `github` and that address as `pull`
