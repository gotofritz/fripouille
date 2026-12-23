# Spec Delta

## ADDED Requirements

### Requirement: Strand selection
Strand flags SHALL limit the survey to the strands named. With no strand flag, frip SHALL survey every strand it has. The report SHALL list the strands surveyed, in name order, under `strands`.

#### Scenario: No strand flag
- **WHEN** the user runs `frip survey` and frip has the strands `make` and `terraform`
- **THEN** the report's `strands` is `[make, terraform]`

#### Scenario: One strand flag
- **WHEN** the user runs `frip survey --make` and frip has the strands `make` and `terraform`
- **THEN** the report's `strands` is `[make]` and no `terraform` data appears in it

### Requirement: Strand files
For each project and surveyed strand, the report SHALL list the strand's files by path relative to the project root, each with the date of the last commit that changed it and a content fingerprint, plus the latest of those dates for the strand. A strand with no files SHALL be reported as empty.

#### Scenario: Committed file
- **WHEN** a project's `Makefile` was last changed in a commit dated 2026-11-28
- **THEN** under the project's `make` strand, `Makefile` has `last_commit: 2026-11-28` and a fingerprint

#### Scenario: Untracked file
- **WHEN** a strand file exists but has never been committed
- **THEN** it is listed with an empty `last_commit`

#### Scenario: Strand absent
- **WHEN** a project has no Makefile
- **THEN** its `make` strand is empty

#### Scenario: No git
- **WHEN** `git` is not available and a project has a `Makefile`
- **THEN** `Makefile` is listed with its fingerprint and an empty `last_commit`

### Requirement: Files outside strand scope
While collecting strand files inside a project, frip SHALL skip `.git`, nested project roots, directories matched by `survey.ignore`, symbolic links, and dependency or cache directories (`node_modules`, `vendor`, `.venv`, `.terraform`, `dist`, `build`, `target`).

#### Scenario: Dependency folder
- **WHEN** a project contains `node_modules/pkg/Makefile`
- **THEN** that file is not listed under the `make` strand

#### Scenario: Nested repository
- **WHEN** a project contains `third_party/lib/.git` and `third_party/lib/Makefile`
- **THEN** `third_party/lib/Makefile` is not listed

### Requirement: Content fingerprint
A file's fingerprint SHALL depend only on its content, with CRLF and LF line endings treated as equal. Files with the same content SHALL have the same fingerprint, and files with different content SHALL have different fingerprints.

#### Scenario: Same Makefile in two repositories
- **WHEN** projects `api` and `worker` have byte-identical `Makefile`s
- **THEN** both files have the same fingerprint

#### Scenario: Line endings only
- **WHEN** two files differ only in CRLF versus LF line endings
- **THEN** they have the same fingerprint

### Requirement: Report by strand
The report SHALL have a `by_strand` section with, for each surveyed strand, the file count and latest commit date per project, the projects without the strand, and each file path that occurs in any project grouped into variants by fingerprint, each variant listing its projects.

#### Scenario: Diverging copies
- **WHEN** `Makefile` is identical in `api` and `worker` but different in `web`
- **THEN** under `by_strand.make`, path `Makefile` has two variants: one with `api` and `worker`, one with `web`

#### Scenario: Projects without the strand
- **WHEN** only `api` of projects `api` and `docs` has a Makefile
- **THEN** `by_strand.make` lists `docs` among projects without the strand

### Requirement: No file content in the report
The report and all messages SHALL identify files only by path, last commit date and fingerprint, and SHALL NOT include any file content.

#### Scenario: Secret in a Makefile
- **WHEN** a project's `Makefile` contains `TOKEN := abc123`
- **THEN** `abc123` does not appear in the report or on standard error
