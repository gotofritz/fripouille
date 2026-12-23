# Spec Delta

## Purpose

`frip survey` gives a deterministic, read-only picture of which configuration
each of the user's repositories has, per project and per strand, so drift
between repositories can be seen and later acted on.

## ADDED Requirements

### Requirement: Survey root
`frip survey` SHALL survey the directory given by `--root`, or the current directory when `--root` is not given. It SHALL fail with a non-zero exit status when the root does not exist or is not a directory.

#### Scenario: Default root
- **WHEN** the user runs `frip survey` in `~/work`
- **THEN** the report's `root` is `~/work` and projects are looked for below it

#### Scenario: Root does not exist
- **WHEN** the user runs `frip survey --root ./nope` and `./nope` does not exist
- **THEN** frip exits with a non-zero status and the error names `./nope`

### Requirement: Root that is itself a project
When the survey root is itself a project root, frip SHALL survey that one project only.

#### Scenario: Run inside a repository
- **WHEN** the user runs `frip survey` in a directory that contains `.git`
- **THEN** the report has exactly one project, that directory

### Requirement: Project roots found by git
When `root_subpath` is not set, a directory SHALL be a project root when it contains a `.git` directory or file. frip SHALL look for project roots in each direct child of the survey root and in its subdirectories down to `max_depth` levels below that child.

#### Scenario: Repositories one level down
- **WHEN** the root contains `a/.git` and `b/.git` and `max_depth` is 2
- **THEN** the report has projects `a` and `b`

#### Scenario: Repository deeper than max_depth
- **WHEN** the root contains `x/y/z/repo/.git` and `max_depth` is 2
- **THEN** `repo` is not reported as a project and `x` is listed as skipped

### Requirement: Project roots found by subpath
When `root_subpath` is set, a directory SHALL be a project root when its name equals `root_subpath`, searched in each direct child of the survey root and its subdirectories down to `max_depth` levels below that child.

#### Scenario: Worktree layout
- **WHEN** `root_subpath` is `main`, `max_depth` is 2 and the root contains `project1/main/`, `project1/feature-x/` and `clientA/project2/main/`
- **THEN** the report has projects `project1` at `project1/main` and `clientA/project2` at `clientA/project2/main`, and `project1/feature-x` is not a project

#### Scenario: Several projects under one folder
- **WHEN** `root_subpath` is `main` and the root contains `clientA/p2/main/` and `clientA/p3/main/`
- **THEN** both `clientA/p2` and `clientA/p3` are reported as projects

### Requirement: Subpath match without git
When a directory matched by `root_subpath` has no `.git`, frip SHALL still survey it, leave its git facts empty, and write a warning naming it to standard error.

#### Scenario: Plain folder named main
- **WHEN** `root_subpath` is `main` and `notes/main/` exists without `.git`
- **THEN** `notes` is reported as a project with empty git facts and a warning naming `notes/main` is written to standard error

### Requirement: No search inside a project
frip SHALL NOT look for further project roots inside a directory it has identified as a project root.

#### Scenario: Nested repository
- **WHEN** project `a` contains `a/vendor/lib/.git`
- **THEN** `a/vendor/lib` is not reported as a separate project

### Requirement: Skipped folders
A direct child of the survey root with no project root inside it within the search depth SHALL be listed under `skipped` with a reason, and SHALL be logged to standard error. Skipping SHALL NOT change the exit status.

#### Scenario: Folder without a project
- **WHEN** `root_subpath` is `main`, `max_depth` is 2 and the root contains `notes/drafts/` with no `main` folder
- **THEN** `skipped` contains `notes` with a reason naming `main` and the depth, and frip exits with status 0

### Requirement: Ignored and hidden directories
frip SHALL NOT enter directories matched by a `survey.ignore` pattern (relative to the survey root), hidden directories (name starting with `.`) while looking for project roots, or symbolic links to directories.

#### Scenario: Ignored folder
- **WHEN** `ignore` is `[archive/]` and the root contains `archive/old/.git`
- **THEN** `archive` is neither a project nor listed as skipped

#### Scenario: Symlinked folder
- **WHEN** the root contains `link -> /elsewhere/repo` and `/elsewhere/repo/.git` exists
- **THEN** `link` is not surveyed

### Requirement: Project name
A project's name SHALL be its path relative to the survey root, with a final `root_subpath` segment removed. A survey root that is itself a project SHALL be named after its directory, or its parent's directory when its own name equals `root_subpath`.

#### Scenario: Name drops the subpath
- **WHEN** `root_subpath` is `main` and a project root is `clientA/project2/main`
- **THEN** the project's name is `clientA/project2`

### Requirement: Strand selection
Each strand flag (`--make`, `--terraform`, `--github`, `--agents`) SHALL limit the survey to the strands named. With no strand flag, frip SHALL survey every strand it has. The report SHALL list the strands surveyed.

#### Scenario: One strand flag
- **WHEN** the user runs `frip survey --terraform`
- **THEN** the report's `strands` is `[terraform]` and no other strand appears in it

#### Scenario: No strand flag
- **WHEN** the user runs `frip survey`
- **THEN** the report's `strands` lists `agents`, `github`, `make` and `terraform`

### Requirement: Git facts
For each project with git, the report SHALL give the current branch, the short head commit and, when the `origin` remote points to github.com over HTTPS or SSH, the GitHub `owner/repo`. Facts that cannot be found SHALL be empty, not an error.

#### Scenario: GitHub over SSH
- **WHEN** a project's `origin` is `git@github.com:acme/api.git`
- **THEN** its `github` is `acme/api`

#### Scenario: No remote
- **WHEN** a project has no `origin` remote
- **THEN** its `github` is empty and the survey continues

### Requirement: Strand files
For each project and surveyed strand, the report SHALL list the strand's files by path relative to the project root, each with the date of the last commit that changed it and a content fingerprint, plus the latest of those dates for the strand. A strand with no files SHALL be reported as empty.

#### Scenario: Committed file
- **WHEN** a project's `Makefile` was last changed in a commit dated 2026-11-28
- **THEN** under the project's `make` strand, `Makefile` has `last_commit: 2026-11-28` and a fingerprint

#### Scenario: Untracked file
- **WHEN** a strand file exists but has never been committed
- **THEN** it is listed with an empty `last_commit`

#### Scenario: Strand absent
- **WHEN** a project has no Terraform files
- **THEN** its `terraform` strand is empty

### Requirement: Files outside strand scope
While collecting strand files inside a project, frip SHALL skip `.git`, nested project roots, directories matched by `survey.ignore`, symbolic links, and dependency or cache directories (`node_modules`, `vendor`, `.venv`, `.terraform`, `dist`, `build`, `target`).

#### Scenario: Dependency folder
- **WHEN** a project contains `node_modules/pkg/Makefile`
- **THEN** that file is not listed under the `make` strand

### Requirement: Content fingerprint
A file's fingerprint SHALL depend only on its content, with CRLF and LF line endings treated as equal. Files with the same content SHALL have the same fingerprint, and files with different content SHALL have different fingerprints.

#### Scenario: Same skill in two repositories
- **WHEN** projects `miyagi` and `timbuktu` have byte-identical `.claude/skills/tdd/SKILL.md` files
- **THEN** both files have the same fingerprint

#### Scenario: Line endings only
- **WHEN** two files differ only in CRLF versus LF line endings
- **THEN** they have the same fingerprint

### Requirement: Report by project
The report SHALL have a `by_project` section keyed by project name, giving each project's path, git facts and, for each surveyed strand, its files.

#### Scenario: Project entry
- **WHEN** project `api` has a Makefile and no Terraform, and both strands are surveyed
- **THEN** `by_project.api` has `path`, `github`, `branch`, `head`, a `make` strand with its files and an empty `terraform` strand

### Requirement: Report by strand
The report SHALL have a `by_strand` section with, for each surveyed strand, the file count and latest commit date per project, the projects without the strand, and each file path that occurs in any project grouped into variants by fingerprint, each variant listing its projects.

#### Scenario: Diverging copies
- **WHEN** `.claude/skills/tdd/SKILL.md` is identical in `miyagi` and `timbuktu` but different in `fripouille`
- **THEN** under `by_strand.agents`, that path has two variants: one with `miyagi` and `timbuktu`, one with `fripouille`

#### Scenario: Projects without the strand
- **WHEN** only `api` of projects `api` and `web` has Terraform files
- **THEN** `by_strand.terraform` lists `web` among projects without the strand

### Requirement: Output format
frip SHALL write the report to standard output as YAML by default, or as JSON with `--format json`, and SHALL reject any other format. Warnings and progress SHALL go to standard error only. The same inputs SHALL produce byte-identical reports apart from the `surveyed_at` time.

#### Scenario: JSON output
- **WHEN** the user runs `frip survey --format json`
- **THEN** standard output is a single valid JSON document with `by_project` and `by_strand`

#### Scenario: Unknown format
- **WHEN** the user runs `frip survey --format xml`
- **THEN** frip exits with a non-zero status and the error names the allowed formats

#### Scenario: Stable output
- **WHEN** the user surveys the same unchanged tree twice
- **THEN** the two reports are identical except for `surveyed_at`

### Requirement: Read-only survey
`frip survey` SHALL NOT create, modify or delete any file under the survey root, SHALL NOT execute any file or recipe found in a project, and SHALL NOT make network requests. The only external program it runs is `git`, with read-only subcommands.

#### Scenario: Tree unchanged
- **WHEN** the user surveys a tree of git repositories
- **THEN** every file and every git ref under the root is unchanged afterwards

#### Scenario: Makefile is not run
- **WHEN** a project's Makefile has a default target that would create a file
- **THEN** after the survey that file does not exist

### Requirement: No file content in the report
The report and all messages SHALL identify files only by path, last commit date and fingerprint, and SHALL NOT include any file content.

#### Scenario: Secret in an agent settings file
- **WHEN** a project's `.gemini/settings.json` contains an API token
- **THEN** the token does not appear in the report or on standard error

### Requirement: Survey without git
When the `git` executable is not available, frip SHALL still survey projects found by `root_subpath` or by `.git`, leave all git facts and commit dates empty, and write one warning to standard error.

#### Scenario: git missing from PATH
- **WHEN** `git` is not on `PATH` and the root contains `a/.git` with a `Makefile`
- **THEN** the report lists `a` with its `Makefile` and fingerprint, empty git facts and dates, and one warning is written to standard error
