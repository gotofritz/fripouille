## ADDED Requirements

### Requirement: Description of a registration's pull request
The pull request's description SHALL list the components with their tags, say that they were worked out from file names, name those without any for the user to check on the branch, and list the known tags. The pull request SHALL stay open for the user to merge, and frip SHALL say so.

#### Scenario: No tags found
- **WHEN** `b` has a component `tools` for which frip finds no tags
- **THEN** the description names `tools` as one to check, lists the known tags, and the pull request stays open

#### Scenario: Tags for every component
- **WHEN** frip finds tags for every component of `b` and its default branch requires checks
- **THEN** the pull request stays open all the same

## REMOVED Requirements

### Requirement: What the registration's pull request says
**Reason**: components have tags in place of one function.
**Migration**: see "Description of a registration's pull request".

## MODIFIED Requirements

### Requirement: Report by project
The report SHALL have `discovered_at`, `root`, `skipped` and a `by_project` section keyed by project name, giving each project's path, git facts, `status` (`known`, `new`, `created` or `waiting`) and `components`. Each component, keyed by its path, SHALL give `exists`, `languages`, `tools`, `tags`, `tags_detected`, `tags_declared` (null when not declared) and `evidence`.

#### Scenario: Project entry
- **WHEN** project `api` at `~/work/api` has `origin` `https://github.com/acme/api.git` on branch `main`
- **THEN** `by_project.api` has `path` `~/work/api` expanded to an absolute path, `github: acme/api`, `branch: main` and `head` set to the short head commit

#### Scenario: Project without components
- **WHEN** a project has no manifest
- **THEN** its `components` is an empty map

### Requirement: Registering new repositories
When standard input and standard error are terminals, `frip discover` SHALL ask, for each new project in name order, whether to create its `.fripouille.yml`, add it to the hub's ignored list, or skip it. Without `--pr`, creating SHALL write a `.fripouille.yml` listing the detected components with their detected tags, and one without any as `{}`, and SHALL NOT commit it. A created project SHALL be reported with status `created`.

#### Scenario: Create
- **WHEN** the user answers "create" for new project `b`
- **THEN** `b/.fripouille.yml` exists with `b`'s detected components, it is not committed, and `b` is reported as `created`

#### Scenario: Ignore
- **WHEN** the user answers "ignore" for new project `b`
- **THEN** `b`'s path is added to the hub's ignored list and no file under the root changes

#### Scenario: Skip
- **WHEN** the user answers "skip" for new project `b`
- **THEN** nothing is written and `b` stays `new`

### Requirement: Known repository summary
For each known project, `frip discover` SHALL write a one-line summary of its `.fripouille.yml` to standard error: the project name and each declared component with its tags.

#### Scenario: Summary line
- **WHEN** known project `yarkie` declares `tools` with the tag `cli` and `ui` with `cli` and `htmx`
- **THEN** standard error has one line naming `yarkie`, `tools (cli)` and `ui (cli, htmx)`
