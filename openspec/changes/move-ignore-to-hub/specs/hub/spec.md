# Spec Delta

## MODIFIED Requirements

### Requirement: Hub content
The hub SHALL hold an `instances` map from project name to `path` and `github`, and an `ignored` list. Each `ignored` entry SHALL be an absolute path or a path starting with `~/`, and MAY use gitignore-style wildcards (`*`, `?`, `[...]`, `**`). A folder whose absolute path matches an entry SHALL be ignored, together with everything under it. frip SHALL write the hub with sorted keys and lists, so the same content gives the same bytes.

#### Scenario: Stable file
- **WHEN** `frip discover` runs twice on an unchanged tree
- **THEN** `hub.yml` is byte-identical after both runs

#### Scenario: Wildcard entry
- **WHEN** `ignored` has `~/work/clientA/*/old` and the home folder is `/home/me`
- **THEN** `/home/me/work/clientA/p2/old` and everything under it are ignored

#### Scenario: Independent of the root
- **WHEN** `ignored` has `~/work/scratch` and the user runs `frip discover --root ~/work` and later `frip discover --root ~`
- **THEN** neither run reports `scratch`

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

## RENAMED Requirements

- FROM: `### Requirement: Hub written only by frip`
- TO: `### Requirement: Hub writes and hand edits`
