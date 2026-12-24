# survey Specification

## Purpose

`frip survey` gives a deterministic, read-only picture of which configuration
each of the user's repositories has, per project and per strand, so drift
between repositories can be seen and later acted on.

## Requirements

### Requirement: Survey root
`frip survey` SHALL survey the directory given by `--root`; without `--root`, the config's `root`; without either, the current directory. It SHALL fail with a non-zero exit status when the root does not exist or is not a directory.

#### Scenario: Default root
- **WHEN** the user runs `frip survey` in `~/work` and the config has no `root`
- **THEN** the report's `root` is `~/work` and projects are looked for below it

#### Scenario: Root from config
- **WHEN** the config has `root: ~/work` and the user runs `frip survey` in another folder
- **THEN** the report's `root` is `~/work`

#### Scenario: Flag overrides config
- **WHEN** the config has `root: ~/work` and the user runs `frip survey --root ~/other`
- **THEN** the report's `root` is `~/other`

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
frip SHALL NOT enter directories matched by a `ignore` pattern (relative to the survey root), hidden directories (name starting with `.`) while looking for project roots, or symbolic links to directories.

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

### Requirement: Git facts
For each project with git, the report SHALL give the current branch, the short head commit and, when the `origin` remote points to github.com over HTTPS or SSH, the GitHub `owner/repo`. Facts that cannot be found SHALL be empty, not an error.

#### Scenario: GitHub over SSH
- **WHEN** a project's `origin` is `git@github.com:acme/api.git`
- **THEN** its `github` is `acme/api`

#### Scenario: No remote
- **WHEN** a project has no `origin` remote
- **THEN** its `github` is empty and the survey continues

### Requirement: Report by project
The report SHALL have `surveyed_at`, `root`, `skipped` and a `by_project` section keyed by project name, giving each project's path, git facts and `components`. Each component, keyed by its path, SHALL give `exists`, `languages`, `tools`, `function`, `function_detected`, `function_declared` (empty when not declared) and `evidence`.

#### Scenario: Project entry
- **WHEN** project `api` at `~/work/api` has `origin` `https://github.com/acme/api.git` on branch `main`
- **THEN** `by_project.api` has `path` `~/work/api` expanded to an absolute path, `github: acme/api`, `branch: main` and `head` set to the short head commit

#### Scenario: Components in the report
- **WHEN** project `yarkie` has `tools/pyproject.toml` with `tools/uv.lock`, and `ui/package.json` with `ui/tsconfig.json` and `ui/vite.config.ts`
- **THEN** `by_project.yarkie.components` has `tools` with languages `[python]`, tools `[uv]`, function `unknown`, and `ui` with languages `[typescript]`, function `spa`

#### Scenario: Project without components
- **WHEN** a project has no manifest
- **THEN** its `components` is an empty map

### Requirement: Output format
frip SHALL write the report to standard output as YAML by default, or as JSON with `--format json`, and SHALL reject any other format. Warnings and progress SHALL go to standard error only. The same inputs SHALL produce byte-identical reports apart from the `surveyed_at` time.

#### Scenario: JSON output
- **WHEN** the user runs `frip survey --format json`
- **THEN** standard output is a single valid JSON document with `by_project`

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

### Requirement: Survey without git
When the `git` executable is not available, frip SHALL still survey projects found by `root_subpath` or by `.git`, leave all git facts empty, and write one warning to standard error.

#### Scenario: git missing from PATH
- **WHEN** `git` is not on `PATH` and the root contains `a/.git` and `b/.git`
- **THEN** the report lists `a` and `b` with empty git facts, and exactly one warning is written to standard error
