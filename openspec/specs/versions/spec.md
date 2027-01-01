# versions Specification

## Purpose

Unit versions give every syncable piece of configuration a canonical,
numbered history in the store, and record in each repository which version
it last received, so drift and updates can be stated exactly.

## Requirements

### Requirement: Unit identity
A unit SHALL be a piece of a strand that frip versions as a whole, identified by the strand and the unit's name, written `<strand>/<name>`. The make units SHALL be the shared includes, each held by a component, and nothing else of make. The github units SHALL be `settings`, `pr-title`, `audit-python`, `audit-go`, `audit-javascript`, `release-go` and `retry`, and the agents and docs units those that `strand-agents` and `strand-docs` name, all held by component `.`. Neither tags nor repository SHALL be part of the key.

#### Scenario: Unit key
- **WHEN** go component `api/.` and go component `lib/.` both have `mk/go.mk`
- **THEN** both hold the same unit, `make/go`

#### Scenario: Same target, other group
- **WHEN** a python component and a swift component both have a `help` target from `mk/common.mk`
- **THEN** both hold the same unit, `make/common`, and `help` has no unit of its own

#### Scenario: Local target
- **WHEN** component `api/.` has `mk/release.mk` and a `seed-db` target in its `Makefile`
- **THEN** neither is a unit

#### Scenario: Other workflow
- **WHEN** an instance has `.github/workflows/ci.yml`
- **THEN** it is not a unit

#### Scenario: Agents unit
- **WHEN** an instance has `.agents/rules/common.md` and a component `server`
- **THEN** `agents/common` is held by component `.`

#### Scenario: Docs unit
- **WHEN** an instance has `CONTRIBUTING.md` and a component `tools`
- **THEN** `docs/contributing` is held by component `.`

### Requirement: Canonical versions in the hub
The hub SHALL hold a `units` map from unit key to numbered versions. Each version SHALL record the instance it came from, the commit, the path of the unit's main file in that repository (for `make`, the include; for `github/settings`, `infra/modules/repository/main.tf`), and the unit's fingerprint. Numbers SHALL start at 1 and increase by 1 per adopted version of that unit.

#### Scenario: Version entry
- **WHEN** fripouille's `mk/go.mk` at commit `a939817` is adopted as the first version of `make/go`
- **THEN** the hub has `make/go` version 1 with `from: fripouille`, `commit: a939817`, `path: mk/go.mk` and the unit's fingerprint

### Requirement: Version content in the store
The content of each version SHALL be kept in the store in the folder `units/<unit key>/<number>/`, holding the unit's files byte for byte as adopted: a shared include and its helper files under their paths relative to the component's `mk/` folder, a github or docs unit under its paths from the instance's top folder, and a tooling unit under its path from the component's folder. It SHALL NOT be changed once written, and reading it SHALL NOT depend on the repository it came from.

#### Scenario: Content kept
- **WHEN** version 1 of `make/go` was adopted from fripouille's `mk/go.mk` and `mk/go/check-coverage.sh`
- **THEN** the store has `units/make/go/1/go.mk` and `units/make/go/1/go/check-coverage.sh` with that content, and their fingerprint matches the hub's entry

#### Scenario: Source repository gone
- **WHEN** fripouille, where version 1 came from, has been deleted
- **THEN** version 1's content can still be read from the store

#### Scenario: Unit of the whole repository
- **WHEN** version 1 of `github/settings` was adopted
- **THEN** the store has `units/github/settings/1/infra/versions.tf` and `units/github/settings/1/.github/workflows/terraform.yml`

#### Scenario: Unit in a component's folder
- **WHEN** version 1 of `tooling/ruff` was adopted from `server/ruff.shared.toml`
- **THEN** the store has `units/tooling/ruff/1/ruff.shared.toml`

#### Scenario: Document
- **WHEN** version 1 of `docs/contributing` was adopted
- **THEN** the store has `units/docs/contributing/1/CONTRIBUTING.md`

### Requirement: Synced provenance
A repository's `.fripouille.yml` SHALL accept a `synced` map from component path to a map from unit key to the `version` it last received or adopted, the `path` of the unit's main file, and a `mode` of `managed`, `seeded` or `local` (default `managed`). An unknown key, mode, or unit key that is not a unit of any strand SHALL be a warning, as for the rest of the file, and SHALL otherwise be ignored.

#### Scenario: Synced entry
- **WHEN** `.fripouille.yml` has `synced: { .: { make/go: { version: 3, path: mk/go.mk } } }`
- **THEN** component `.` is recorded as having version 3 of that unit, in `managed` mode

#### Scenario: Entry for a single target
- **WHEN** `.fripouille.yml` has a `synced` entry for `make/go/cli/test`, written before units were includes
- **THEN** a warning names it as not a unit, and the rest of the file is used

### Requirement: Unit fingerprint
A unit SHALL have one fingerprint, over the path, as in the store, and content of every file of the unit, with CRLF and LF line endings treated as equal. Adding, removing, renaming or changing a file of the unit SHALL change it.

#### Scenario: Helper file changed
- **WHEN** two components have the same `mk/go.mk` but different `mk/go/check-coverage.sh`
- **THEN** their `make/go` fingerprints differ

#### Scenario: Same unit in two repositories
- **WHEN** two components have the same include and helper files, one with CRLF line endings
- **THEN** their `make/go` fingerprints are equal

### Requirement: Units a repository does not need
A repository's `.fripouille.yml` SHALL accept a `not_needed` map from component path to a list of unit keys and required targets. It declares that the component does without those units on purpose. A key that is neither a unit nor a required target of any strand SHALL be a warning, and SHALL otherwise be ignored. When the component holds a unit it declares as not needed, `frip status` SHALL warn, naming both, and report the unit as if it were not declared.

#### Scenario: Declared
- **WHEN** `.fripouille.yml` has `not_needed: { .: [github/settings] }`
- **THEN** component `.` is recorded as not needing that unit

#### Scenario: Declared and present
- **WHEN** component `.` declares `make/go` as not needed and has `mk/go.mk`
- **THEN** `frip status` warns that `make/go` is declared as not needed but is there, and reports its version state

#### Scenario: Misspelt unit
- **WHEN** `not_needed` lists `github/setings`
- **THEN** a warning names it as neither a unit nor a required target, and the rest of the file is used

#### Scenario: Changed mind
- **WHEN** the user deletes the entry
- **THEN** the next `frip status` lists the unit as missing again

### Requirement: Who writes not_needed
The user SHALL write the `not_needed` entries. frip SHALL add one only when the user unticks a row in the list of `frip update`, on the branch or in the pull request it makes, or leaves a unit out of a repository that `frip new` makes, and SHALL never remove one.

#### Scenario: Unit set up elsewhere
- **WHEN** the user runs `frip update`, `frip provision`, `frip adopt` or `frip status` without unticking a row
- **THEN** no `not_needed` entry changes

#### Scenario: Left out of a new repository
- **WHEN** the user unticks `docs/license` in `frip new`
- **THEN** the new `.fripouille.yml` has `not_needed: { .: [docs/license] }`

### Requirement: Required targets a component does not need
Under `not_needed`, a required target SHALL be written `<strand>/<target>`, such as `make/test`. It declares that the component does without the target on purpose. When the component has a target it declares as not needed, `frip status` SHALL warn, naming both, and report the target as if it were not declared.

#### Scenario: Required target declared
- **WHEN** `.fripouille.yml` has `not_needed: { .: [make/test] }`
- **THEN** no warning says that `make/test` is not a unit

#### Scenario: Target that is not required
- **WHEN** `not_needed` lists `make/deploy`
- **THEN** a warning names it as neither a unit nor a required target

#### Scenario: Declared target that is there
- **WHEN** component `.` declares `make/test` as not needed and its `Makefile` defines `test`
- **THEN** `frip status` warns that `make/test` is declared as not needed but is there, and lists the target as usual

### Requirement: Links in a unit
A symbolic link among a unit's files SHALL be stored, fingerprinted and written as a link, by its target, and never followed. frip SHALL refuse to adopt a unit with a link whose target is absolute or outside the repository.

#### Scenario: Skill linked for Claude
- **WHEN** `agents/tdd` is adopted from an instance where `.claude/skills/tdd` is a link to `../../.agents/skills/tdd`, and set up in another
- **THEN** the other instance has the same link

#### Scenario: Link to a home folder
- **WHEN** `.claude/skills/tdd` is a link to `/Users/me/skills/tdd` and the user runs `frip adopt agents tdd`
- **THEN** frip refuses, names the link, and nothing changes

### Requirement: Versions of a block unit
A version of a block unit SHALL hold the lines between the markers, without the markers and without the rest of the file, under the file's path. Its fingerprint SHALL be over those lines, without the indentation they all share.

#### Scenario: Content of a block
- **WHEN** `fripouille`'s `.gitignore` has a block with `.env` and, below it, `bin/`, and the block is adopted as version 1
- **THEN** the store's `units/tooling/gitignore/1/.gitignore` has `.env` and not `bin/`

#### Scenario: Own lines differ
- **WHEN** two repositories have the same block and different lines below it
- **THEN** their `tooling/gitignore` fingerprints are equal
