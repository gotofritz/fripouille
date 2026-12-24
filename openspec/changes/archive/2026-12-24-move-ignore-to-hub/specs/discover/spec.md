# Spec Delta

## MODIFIED Requirements

### Requirement: Ignored and hidden directories
frip SHALL NOT enter directories matched by an entry of the hub's `ignored` list, hidden directories (name starting with `.`) while looking for project roots, or symbolic links to directories. An ignored directory SHALL NOT be reported as a project or listed as skipped.

#### Scenario: Ignored folder
- **WHEN** the hub's `ignored` has `~/work/archive` and the root `~/work` contains `archive/old/.git`
- **THEN** `archive` is neither a project nor listed as skipped

#### Scenario: Symlinked folder
- **WHEN** the root contains `link -> /elsewhere/repo` and `/elsewhere/repo/.git` exists
- **THEN** `link` is not reported

### Requirement: Known and new repositories
A project SHALL be `known` when it has a `.fripouille.yml` at its root, and `new` otherwise. Projects whose folder matches the hub's `ignored` list SHALL NOT be reported. Answering "ignore" for a new project SHALL add its absolute path to that list.

#### Scenario: Mixed tree
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** `a` has status `known` and `b` has status `new`

#### Scenario: Ignored repository
- **WHEN** `b`'s path is on the hub's `ignored` list
- **THEN** `b` is neither in `by_project` nor in `skipped`
