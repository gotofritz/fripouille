# status Specification

## Purpose

`frip status` shows, read-only, how the repositories frip knows compare:
for each instance and strand, which files it has and whether they match
the same files elsewhere, so drift is visible before anything is synced.

## Requirements

### Requirement: Status scope
`frip status` SHALL look only at instances: projects under the root (found as `frip discover` finds them) that have a `.fripouille.yml`. Run inside an instance, it SHALL look at that instance only.

#### Scenario: New repositories are left out
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** the status report lists `a` and not `b`

#### Scenario: Inside an instance
- **WHEN** the user runs `frip status` inside instance `a`
- **THEN** the status report lists `a` only

### Requirement: Read-only status
`frip status` SHALL NOT create, modify or delete any file, under the root or in the hub, SHALL NOT execute any file found in a project, and SHALL NOT make network requests. The only external program it runs is `git`, with read-only subcommands.

#### Scenario: Tree unchanged
- **WHEN** the user runs `frip status`
- **THEN** every file and git ref under the root, and the hub, are unchanged

### Requirement: Strand selection
Strand flags SHALL limit the report to the strands named. With no strand flag, frip SHALL report every strand it has. The report SHALL list the strands reported, in name order, under `strands`.

#### Scenario: No strand flag
- **WHEN** the user runs `frip status` and frip has the strands `make` and `terraform`
- **THEN** the report's `strands` is `[make, terraform]`

#### Scenario: One strand flag
- **WHEN** the user runs `frip status --make` and frip has the strands `make` and `terraform`
- **THEN** the report's `strands` is `[make]` and no `terraform` data appears in it

### Requirement: Instance components
For each instance, the report SHALL list its components, keyed by path relative to the instance (`.` for the root), each with its sorted `languages` and its `function` (the declared function when there is one, as `frip discover` reports it), whether or not any strand has files in it.

#### Scenario: Components without strand files
- **WHEN** instance `yarkie` has components `tools` (python) and `ui` (typescript spa) and no Makefile
- **THEN** under `yarkie`, `components` lists `tools` and `ui` with their languages and functions, and its `make` strand is empty

### Requirement: Strand files by component
For each instance and reported strand, the report SHALL list the strand's files grouped by component: each file belongs to the nearest component folder above it, or to `.` when there is none, and is keyed by its path relative to that component. Each file SHALL have the date of the last commit that changed it and a content fingerprint. A strand with no files SHALL be reported as empty.

#### Scenario: Committed file
- **WHEN** instance `api`'s root `Makefile` was last changed in a commit dated 2026-11-28
- **THEN** under `api`'s `make` strand, component `.`, `Makefile` has `last_commit: 2026-11-28` and a fingerprint

#### Scenario: File in a component
- **WHEN** instance `nutrisho` has `extension/Makefile` and `extension` is a component
- **THEN** it is listed under component `extension` as `Makefile`

#### Scenario: Untracked file
- **WHEN** a strand file exists but has never been committed
- **THEN** it is listed with an empty `last_commit`

#### Scenario: Strand absent
- **WHEN** an instance has no Makefile
- **THEN** its `make` strand is empty

#### Scenario: No git
- **WHEN** `git` is not available and an instance has a `Makefile`
- **THEN** `Makefile` is listed with its fingerprint and an empty `last_commit`

### Requirement: Files outside strand scope
Strand files SHALL be taken from the same file list as component search: the files git reports (tracked, plus untracked and not ignored), or the fallback walk when there is no git. Files in nested repositories, hidden folders other than those a strand names, and folders matched by the hub's `ignored` list SHALL NOT be listed.

#### Scenario: Gitignored dependency folder
- **WHEN** an instance's `.gitignore` lists `node_modules/` and it contains `node_modules/pkg/Makefile`
- **THEN** that file is not listed under the `make` strand

#### Scenario: Nested repository
- **WHEN** an instance contains `third_party/lib/.git` and `third_party/lib/Makefile`
- **THEN** `third_party/lib/Makefile` is not listed

### Requirement: Content fingerprint
A file's fingerprint SHALL depend only on its content, with CRLF and LF line endings treated as equal. Files with the same content SHALL have the same fingerprint, and files with different content SHALL have different fingerprints.

#### Scenario: Same Makefile in two repositories
- **WHEN** instances `api` and `worker` have byte-identical `Makefile`s
- **THEN** both files have the same fingerprint

#### Scenario: Line endings only
- **WHEN** two files differ only in CRLF versus LF line endings
- **THEN** they have the same fingerprint

### Requirement: Report by strand
The report SHALL have a `by_strand` section with, for each reported strand and each group of components with the same languages and function (`<languages>/<function>`), every file path (relative to its component) grouped into variants by fingerprint, each variant listing its `instance/component` names and its latest commit date, plus the instances without the strand.

#### Scenario: Like compared with like
- **WHEN** `wxt.mk` is identical in anklipper's `.` and nutrisho's `extension` (both browser-extension) but different in `yarkie/ui` (spa)
- **THEN** under `by_strand.make` group `typescript/browser-extension`, path `wxt.mk` has one variant listing `anklipper/.` and `nutrisho/extension`, and `yarkie/ui` appears only under group `typescript/spa`

#### Scenario: Diverging copies
- **WHEN** root `Makefile` is identical in go cli instances `api` and `worker` but different in go cli instance `web`
- **THEN** under `by_strand.make` group `go/cli`, path `Makefile` has two variants: one with `api/.` and `worker/.`, one with `web/.`

#### Scenario: Instances without the strand
- **WHEN** only `api` of instances `api` and `docs` has a Makefile
- **THEN** `by_strand.make` lists `docs` among instances without the strand

### Requirement: No file content in the report
The report and all messages SHALL identify files only by path, last commit date and fingerprint, and SHALL NOT include any file content.

#### Scenario: Secret in a Makefile
- **WHEN** an instance's `Makefile` contains `TOKEN := abc123`
- **THEN** `abc123` does not appear in the report or on standard error

### Requirement: Status output format
`frip status` SHALL write the report to standard output as YAML by default or JSON with `--format json`, with `root`, `status_at`, `strands`, `by_instance` (each instance's `path`, `github`, `components` and `strands`) and `by_strand`, and the same inputs SHALL give byte-identical reports apart from `status_at`.

#### Scenario: Stable status
- **WHEN** the user runs `frip status` twice on an unchanged tree
- **THEN** the two reports are identical except for `status_at`

### Requirement: Unit versions in status
For each shared include of each component, `frip status` SHALL report its unit key, its fingerprint and a `version` state, with the synced and latest version numbers that apply: `current` (synced to the latest version and unchanged), `behind` (synced to an older version, unchanged), `modified` (changed since its synced version), `unsynced` (the unit has versions, the component no `synced` entry) or `untracked` (the unit has no versions). Targets SHALL have no unit key and no version state.

#### Scenario: Behind
- **WHEN** component `api/.` is synced to version 3 of `make/go`, its include and helper files still match version 3, and the latest version is 4
- **THEN** status reports `go` as `behind` with synced 3 and latest 4

#### Scenario: Modified locally
- **WHEN** component `api/.` is synced to version 4 and `mk/go/check-coverage.sh` has since changed
- **THEN** status reports `go` as `modified` with synced 4

#### Scenario: Not a unit yet
- **WHEN** a component has `mk/python.mk` and the hub has no versions of `make/python`
- **THEN** status reports `python` as `untracked`

### Requirement: Missing shared includes
For each instance that has files in the make strand, `frip status` SHALL list, by component path, the shared includes that component should have and does not: `common` for a component holding a `Makefile`, and for each of a component's languages the include of that name. An include SHALL be expected only when the hub has a version of it, and SHALL count as present when the component or a component folder above it, up to the instance's root, holds it.

#### Scenario: Go project without the include
- **WHEN** the hub has versions of `make/go` and go component `podcast-creator/.` has a `Makefile` and no `mk/go.mk`
- **THEN** status lists `go` as a missing include of `podcast-creator`'s component `.`

#### Scenario: Nobody has written it
- **WHEN** `luthor` has the terraform component `infra` and the hub has no versions of `make/terraform`
- **THEN** no missing include is listed for `infra`

#### Scenario: Include at the root
- **WHEN** the hub has versions of `make/python`, and `nutrisho` has the python component `server` and `mk/python.mk` at its root
- **THEN** `python` is not listed as missing for `server`
