## MODIFIED Requirements

### Requirement: Instance components
For each instance, the report SHALL list its components, keyed by path relative to the instance (`.` for the root), each with its sorted `languages` and its sorted `tags` (as `frip discover` reports them), whether or not any strand has files in it.

#### Scenario: Components without strand files
- **WHEN** instance `yarkie` has components `tools` (python) and `ui` (typescript) and no Makefile
- **THEN** under `yarkie`, `components` lists `tools` and `ui` with their languages and tags, and its `make` strand is empty

### Requirement: Report by strand
The verbose report SHALL have a `by_strand` section with, for each reported strand and each group of components with the same languages (in name order, joined with `+`, `none` without any), every file path (relative to its component) grouped into variants by fingerprint, each variant listing its `instance/component` names and its latest commit date, plus the instances without the strand.

#### Scenario: Like compared with like
- **WHEN** `wxt.mk` is identical in anklipper's `.` and nutrisho's `extension` (both in typescript) but different in `site/.`, which is in javascript
- **THEN** in the verbose report, under `by_strand.make` group `typescript`, path `wxt.mk` has one variant listing `anklipper/.` and `nutrisho/extension`, and `site/.` appears only under group `javascript`

#### Scenario: Diverging copies
- **WHEN** root `Makefile` is identical in go instances `api` and `worker` but different in go instance `web`
- **THEN** in the verbose report, under `by_strand.make` group `go`, path `Makefile` has two variants: one with `api/.` and `worker/.`, one with `web/.`

#### Scenario: Instances without the strand
- **WHEN** only `api` of instances `api` and `docs` has a Makefile
- **THEN** the verbose report's `by_strand.make` lists `docs` among instances without the strand

### Requirement: Summary report
Without `--verbose`, `frip status` SHALL write a summary: for each instance, its `path`, `github`, and `components`, each with its sorted `languages`, its sorted `tags` and the sorted names of the strands it has files in, and no file, target, date or fingerprint. The summary's `by_strand` SHALL give, for each reported strand, every file path and target name, each with the sorted `instance/component` names it is in, without dates, fingerprints, variants or language groups.

#### Scenario: Default report
- **WHEN** go instances `api` and `worker`, both with the tag `cli`, both have a root `Makefile`, with different content, and the user runs `frip status`
- **THEN** `by_instance.api.components["."]` has `languages: [go]`, `tags: [cli]` and `strands: [make]`, and `by_strand.make.files.Makefile` is `[api/., worker/.]`, with no fingerprint or date anywhere in the report

#### Scenario: Keys scripts rely on
- **WHEN** the user runs `frip status | yq '.by_instance | keys'`
- **THEN** it lists the instances' names, as with `--verbose`

### Requirement: Verbose report
`frip status --verbose` SHALL write the verbose report: everything the summary omits, plus `new` and `missing`. Strand files by component, Unit versions in status, Missing shared includes and Report by strand describe what it holds; in the summary, those findings appear only as issues.

#### Scenario: Verbose report
- **WHEN** the user runs `frip status --verbose`
- **THEN** `by_instance` gives each instance's per-component files with `last_commit` and `fingerprint`, and `by_strand` groups files into fingerprint variants by languages
