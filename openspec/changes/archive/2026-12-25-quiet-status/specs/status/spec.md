# Spec Delta

## ADDED Requirements

### Requirement: Summary report
Without `--verbose`, `frip status` SHALL write a summary: for each instance, its `path`, `github`, and `components`, each with its sorted `languages`, its `function` and the sorted names of the strands it has files in, and no file, target, date or fingerprint. The summary's `by_strand` SHALL give, for each reported strand, every file path and target name, each with the sorted `instance/component` names it is in, without dates, fingerprints, variants or language and function groups.

#### Scenario: Default report
- **WHEN** go cli instances `api` and `worker` both have a root `Makefile`, with different content, and the user runs `frip status`
- **THEN** `by_instance.api.components["."]` has `languages: [go]`, `function: cli` and `strands: [make]`, and `by_strand.make.files.Makefile` is `[api/., worker/.]`, with no fingerprint or date anywhere in the report

#### Scenario: Keys scripts rely on
- **WHEN** the user runs `frip status | yq '.by_instance | keys'`
- **THEN** it lists the instances' names, as with `--verbose`

### Requirement: Issues in the summary
In the summary, each instance SHALL have an `issues` list with one entry per problem, naming the strand and component: required targets it is missing, shared includes it is missing, and shared includes whose version state is `behind`, `modified` or `unsynced`, with the synced and latest versions. An instance with no problem SHALL have no `issues`.

#### Scenario: Issues
- **WHEN** component `worker/.` lacks `help`, `install` and `qa`, and its `mk/go.mk` is `unsynced` with latest version 1
- **THEN** `worker`'s `issues` has one entry naming the missing targets `help`, `install` and `qa` and one saying include `go` is unsynced with latest 1

#### Scenario: Nothing wrong
- **WHEN** every component of `api` has its required targets and current includes
- **THEN** `api` has no `issues`

### Requirement: New and missing repositories
Both reports SHALL list under `new`, by name with their path, the projects under the root that have no `.fripouille.yml`, and under `missing`, by name with their path, the hub's instances under the root whose folder does not exist. Run inside an instance, both SHALL be empty.

#### Scenario: New repositories listed
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** `b` is listed under `new` with its path, and not under `by_instance`

#### Scenario: Instance folder gone
- **WHEN** the hub has instance `old` at `~/work/old`, under the root, and that folder was deleted
- **THEN** `old` is listed under `missing` with its path

### Requirement: Verbose report
`frip status --verbose` SHALL write the verbose report: everything the summary omits, plus `new` and `missing`. Strand files by component, Unit versions in status, Missing shared includes and Report by strand describe what it holds; in the summary, those findings appear only as issues.

#### Scenario: Verbose report
- **WHEN** the user runs `frip status --verbose`
- **THEN** `by_instance` gives each instance's per-component files with `last_commit` and `fingerprint`, and `by_strand` groups files into fingerprint variants by `<languages>/<function>`

## MODIFIED Requirements

### Requirement: Strand files by component
In the verbose report, for each instance and reported strand, frip SHALL list the strand's files grouped by component: each file belongs to the nearest component folder above it, or to `.` when there is none, and is keyed by its path relative to that component. Each file SHALL have the date of the last commit that changed it and a content fingerprint. A strand with no files SHALL be reported as empty.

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

### Requirement: Report by strand
The verbose report SHALL have a `by_strand` section with, for each reported strand and each group of components with the same languages and function (`<languages>/<function>`), every file path (relative to its component) grouped into variants by fingerprint, each variant listing its `instance/component` names and its latest commit date, plus the instances without the strand.

#### Scenario: Like compared with like
- **WHEN** `wxt.mk` is identical in anklipper's `.` and nutrisho's `extension` (both browser-extension) but different in `yarkie/ui` (spa)
- **THEN** in the verbose report, under `by_strand.make` group `typescript/browser-extension`, path `wxt.mk` has one variant listing `anklipper/.` and `nutrisho/extension`, and `yarkie/ui` appears only under group `typescript/spa`

#### Scenario: Diverging copies
- **WHEN** root `Makefile` is identical in go cli instances `api` and `worker` but different in go cli instance `web`
- **THEN** in the verbose report, under `by_strand.make` group `go/cli`, path `Makefile` has two variants: one with `api/.` and `worker/.`, one with `web/.`

#### Scenario: Instances without the strand
- **WHEN** only `api` of instances `api` and `docs` has a Makefile
- **THEN** the verbose report's `by_strand.make` lists `docs` among instances without the strand

### Requirement: Status output format
`frip status` SHALL write the report to standard output as YAML by default or JSON with `--format json`, with `root`, `status_at`, `strands`, `by_instance`, `new`, `missing` and `by_strand`. Without `--verbose` it SHALL write the summary report; with `--verbose`, the verbose report, whose `by_instance` gives each instance's `path`, `github`, `components` and `strands`. In both, and the same inputs SHALL give byte-identical reports apart from `status_at`.

#### Scenario: Stable status
- **WHEN** the user runs `frip status` twice on an unchanged tree
- **THEN** the two reports are identical except for `status_at`

### Requirement: Missing shared includes
In the verbose report, for each instance that has files in the make strand, `frip status` SHALL list, by component path, the shared includes that component should have and does not: `common` for a component holding a `Makefile`, and for each of a component's languages the include of that name. An include SHALL be expected only when the hub has a version of it, and SHALL count as present when the component or a component folder above it, up to the instance's root, holds it.

#### Scenario: Go project without the include
- **WHEN** the hub has versions of `make/go` and go component `podcast-creator/.` has a `Makefile` and no `mk/go.mk`
- **THEN** status lists `go` as a missing include of `podcast-creator`'s component `.`

#### Scenario: Nobody has written it
- **WHEN** `luthor` has the terraform component `infra` and the hub has no versions of `make/terraform`
- **THEN** no missing include is listed for `infra`

#### Scenario: Include at the root
- **WHEN** the hub has versions of `make/python`, and `nutrisho` has the python component `server` and `mk/python.mk` at its root
- **THEN** `python` is not listed as missing for `server`
