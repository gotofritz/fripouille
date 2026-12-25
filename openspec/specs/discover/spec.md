# discover Specification

## Purpose

`frip discover` finds the user's repositories under a root, reports what it
finds, and separates the repositories frip already knows from new ones,
offering to register each new one.

## Requirements

### Requirement: Root that is itself a project
When the root is itself a project root, frip SHALL report that one project only.

#### Scenario: Run inside a repository
- **WHEN** the user runs `frip discover` in a directory that contains `.git`
- **THEN** the report has exactly one project, that directory

### Requirement: Project roots found by git
When `root_subpath` is not set, a directory SHALL be a project root when it contains a `.git` directory or file. frip SHALL look for project roots in each direct child of the root and in its subdirectories down to `max_depth` levels below that child.

#### Scenario: Repositories one level down
- **WHEN** the root contains `a/.git` and `b/.git` and `max_depth` is 2
- **THEN** the report has projects `a` and `b`

#### Scenario: Repository deeper than max_depth
- **WHEN** the root contains `x/y/z/repo/.git` and `max_depth` is 2
- **THEN** `repo` is not reported as a project and `x` is listed as skipped

### Requirement: Project roots found by subpath
When `root_subpath` is set, a directory SHALL be a project root when its name equals `root_subpath`, searched in each direct child of the root and its subdirectories down to `max_depth` levels below that child.

#### Scenario: Worktree layout
- **WHEN** `root_subpath` is `main`, `max_depth` is 2 and the root contains `project1/main/`, `project1/feature-x/` and `clientA/project2/main/`
- **THEN** the report has projects `project1` at `project1/main` and `clientA/project2` at `clientA/project2/main`, and `project1/feature-x` is not a project

#### Scenario: Several projects under one folder
- **WHEN** `root_subpath` is `main` and the root contains `clientA/p2/main/` and `clientA/p3/main/`
- **THEN** both `clientA/p2` and `clientA/p3` are reported as projects

### Requirement: Subpath match without git
When a directory matched by `root_subpath` has no `.git`, frip SHALL still report it, leave its git facts empty, and write a warning naming it to standard error.

#### Scenario: Plain folder named main
- **WHEN** `root_subpath` is `main` and `notes/main/` exists without `.git`
- **THEN** `notes` is reported as a project with empty git facts and a warning naming `notes/main` is written to standard error

### Requirement: No search inside a project
frip SHALL NOT look for further project roots inside a directory it has identified as a project root.

#### Scenario: Nested repository
- **WHEN** project `a` contains `a/vendor/lib/.git`
- **THEN** `a/vendor/lib` is not reported as a separate project

### Requirement: Skipped folders
A direct child of the root with no project root inside it within the search depth SHALL be listed under `skipped` with a reason, and SHALL be logged to standard error. Skipping SHALL NOT change the exit status.

#### Scenario: Folder without a project
- **WHEN** `root_subpath` is `main`, `max_depth` is 2 and the root contains `notes/drafts/` with no `main` folder
- **THEN** `skipped` contains `notes` with a reason naming `main` and the depth, and frip exits with status 0

### Requirement: Ignored and hidden directories
frip SHALL NOT enter directories matched by an entry of the hub's `ignored` list, hidden directories (name starting with `.`) while looking for project roots, or symbolic links to directories. An ignored directory SHALL NOT be reported as a project or listed as skipped.

#### Scenario: Ignored folder
- **WHEN** the hub's `ignored` has `~/work/archive` and the root `~/work` contains `archive/old/.git`
- **THEN** `archive` is neither a project nor listed as skipped

#### Scenario: Symlinked folder
- **WHEN** the root contains `link -> /elsewhere/repo` and `/elsewhere/repo/.git` exists
- **THEN** `link` is not reported

### Requirement: Project name
A project's name SHALL be its path relative to the root, with a final `root_subpath` segment removed. A root that is itself a project SHALL be named after its directory, or its parent's directory when its own name equals `root_subpath`.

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
- **THEN** its `github` is empty and discovery continues

### Requirement: Report by project
The report SHALL have `discovered_at`, `root`, `skipped` and a `by_project` section keyed by project name, giving each project's path, git facts, `status` (`known`, `new` or `created`) and `components`. Each component, keyed by its path, SHALL give `exists`, `languages`, `tools`, `function`, `function_detected`, `function_declared` (empty when not declared) and `evidence`.

#### Scenario: Project entry
- **WHEN** project `api` at `~/work/api` has `origin` `https://github.com/acme/api.git` on branch `main`
- **THEN** `by_project.api` has `path` `~/work/api` expanded to an absolute path, `github: acme/api`, `branch: main` and `head` set to the short head commit

#### Scenario: Project without components
- **WHEN** a project has no manifest
- **THEN** its `components` is an empty map

### Requirement: Output format
frip SHALL write the report to standard output as YAML by default, or as JSON with `--format json`, and SHALL reject any other format. Warnings and progress SHALL go to standard error only. The same inputs SHALL produce byte-identical reports apart from the `discovered_at` time.

#### Scenario: JSON output
- **WHEN** the user runs `frip discover --format json`
- **THEN** standard output is a single valid JSON document with `by_project`

#### Scenario: Unknown format
- **WHEN** the user runs `frip discover --format xml`
- **THEN** frip exits with a non-zero status and the error names the allowed formats

#### Scenario: Stable output
- **WHEN** the user runs discover on the same unchanged tree twice
- **THEN** the two reports are identical except for `discovered_at`

### Requirement: Read-only by default
`frip discover` SHALL NOT create, modify or delete any file under the root, except a new repository's `.fripouille.yml` created with the user's consent, SHALL NOT execute any file or recipe found in a project, and SHALL NOT make network requests. The only external program it runs is `git`, with read-only subcommands.

#### Scenario: Tree unchanged
- **WHEN** the user runs `frip discover` without a terminal on a tree of git repositories
- **THEN** every file and every git ref under the root is unchanged afterwards

#### Scenario: Makefile is not run
- **WHEN** a project's Makefile has a default target that would create a file
- **THEN** after discovery that file does not exist

### Requirement: Discover without git
When the `git` executable is not available, frip SHALL still report projects found by `root_subpath` or by `.git`, leave all git facts empty, and write one warning to standard error.

#### Scenario: git missing from PATH
- **WHEN** `git` is not on `PATH` and the root contains `a/.git` and `b/.git`
- **THEN** the report lists `a` and `b` with empty git facts, and exactly one warning is written to standard error

### Requirement: Known and new repositories
A project SHALL be `known` when it has a `.fripouille.yml` at its root, and `new` otherwise. Projects whose folder matches the hub's `ignored` list SHALL NOT be reported. Answering "ignore" for a new project SHALL add its absolute path to that list.

#### Scenario: Mixed tree
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** `a` has status `known` and `b` has status `new`

#### Scenario: Ignored repository
- **WHEN** `b`'s path is on the hub's `ignored` list
- **THEN** `b` is neither in `by_project` nor in `skipped`

### Requirement: Registering new repositories
When standard input and standard error are terminals, `frip discover` SHALL ask, for each new project in name order, whether to create its `.fripouille.yml`, add it to the hub's ignored list, or skip it. Creating SHALL write a `.fripouille.yml` listing the detected components with their detected functions, and SHALL NOT commit it. A created project SHALL be reported with status `created`.

#### Scenario: Create
- **WHEN** the user answers "create" for new project `b`
- **THEN** `b/.fripouille.yml` exists with `b`'s detected components, it is not committed, and `b` is reported as `created`

#### Scenario: Ignore
- **WHEN** the user answers "ignore" for new project `b`
- **THEN** `b`'s path is added to the hub's ignored list and no file under the root changes

#### Scenario: Skip
- **WHEN** the user answers "skip" for new project `b`
- **THEN** nothing is written and `b` stays `new`

### Requirement: No file in a repository with uncommitted changes
`frip discover` SHALL NOT create `.fripouille.yml` in a project where git reports uncommitted changes (modified, staged or untracked files that are not ignored). On a terminal it SHALL say so and ask whether to retry, after the user has dealt with the changes, or skip; without a terminal it SHALL skip that project with a warning naming it. A project without git SHALL NOT be checked.

#### Scenario: Dirty repository, retry
- **WHEN** the user answers "create" for new project `b`, `b` has a modified tracked file, the user commits it and answers "retry"
- **THEN** `b/.fripouille.yml` is created and `b` is reported as `created`

#### Scenario: Dirty repository, skip
- **WHEN** the user answers "create" for `b`, `b` has uncommitted changes, and the user answers "skip"
- **THEN** no file is written in `b` and `b` stays `new`

#### Scenario: Dirty repository without a terminal
- **WHEN** the user runs `frip discover --create` without a terminal and `b` has uncommitted changes
- **THEN** no file is written in `b`, a warning names `b`, and the other new projects are created

### Requirement: Created repositories need the user
After registering, `frip discover` SHALL end its standard error output with the list of projects where it created `.fripouille.yml`, each with its path and a reminder that the file is uncommitted and needs the user's review and commit. Nothing SHALL be printed for this when no file was created.

#### Scenario: Action list
- **WHEN** `frip discover` creates `.fripouille.yml` in `b` and `c`
- **THEN** the last lines on standard error list `b` and `c` with their paths and say each file needs reviewing and committing

### Requirement: Discover without a terminal
When standard input or standard error is not a terminal, `frip discover` SHALL NOT prompt. Without flags it SHALL treat every new project as skipped and list each on standard error with the command that would register it, and exit with status 0. `--create` SHALL create `.fripouille.yml` for every new project, and `--ignore` SHALL add every new project to the hub's ignored list; the two flags SHALL NOT be combined.

#### Scenario: Piped output
- **WHEN** the user runs `frip discover | less` and project `b` is new
- **THEN** no prompt appears, `b` is listed on standard error with a hint, nothing is written and frip exits with status 0

#### Scenario: Create all
- **WHEN** the user runs `frip discover --create` without a terminal and `b` and `c` are new
- **THEN** both get a `.fripouille.yml` (unless one has uncommitted changes) and are reported as `created`

#### Scenario: Conflicting flags
- **WHEN** the user runs `frip discover --create --ignore`
- **THEN** frip exits with a non-zero status before discovering anything

### Requirement: Known repository summary
For each known project, `frip discover` SHALL write a one-line summary of its `.fripouille.yml` to standard error: the project name and each declared component with its function.

#### Scenario: Summary line
- **WHEN** known project `yarkie` declares `tools: cli` and `ui: spa`
- **THEN** standard error has one line naming `yarkie`, `tools (cli)` and `ui (spa)`

### Requirement: Hub registration
`frip discover` SHALL record every known or created project in the hub's instance list, with its name, path and GitHub `owner/repo`, and SHALL report instances on the list whose path no longer exists as missing on standard error without removing them.

#### Scenario: Registered
- **WHEN** known project `a` is not yet in the hub
- **THEN** after `frip discover` the hub lists instance `a` with its path

#### Scenario: Moved repository
- **WHEN** the hub lists instance `old` at a path that no longer exists
- **THEN** a warning names `old` and its path, and `old` stays in the hub

### Requirement: Discover root folder
`frip discover` SHALL look at the directory given by `--root`; without `--root`, the hub's `root`; without either, the current directory. It SHALL fail with a non-zero exit status when the root does not exist or is not a directory.

#### Scenario: Default root
- **WHEN** the user runs `frip discover` in `~/work` and the hub has no `root`
- **THEN** the report's `root` is `~/work` and projects are looked for below it

#### Scenario: Root from the hub
- **WHEN** the hub has `root: ~/work` and the user runs `frip discover` in another folder
- **THEN** the report's `root` is `~/work`

#### Scenario: Flag overrides the hub
- **WHEN** the hub has `root: ~/work` and the user runs `frip discover --root ~/other`
- **THEN** the report's `root` is `~/other`

#### Scenario: Root does not exist
- **WHEN** the user runs `frip discover --root ./nope` and `./nope` does not exist
- **THEN** frip exits with a non-zero status and the error names `./nope`

### Requirement: Ignored current folder
When the working folder, or a folder above it, matches an entry of the hub's `ignored` list, `frip discover` SHALL first say so on standard error, naming the entry. On a terminal it SHALL ask whether to remove that entry, saying when the entry has wildcards that everything else it matches will be found again too. A yes SHALL remove the entry, commit the hub in the store with the run's other changes, and let the scan find the folder; a no or an empty answer SHALL change nothing.

#### Scenario: Ignored by mistake
- **WHEN** `ignored` has `~/work/anklipper` and the user runs `frip discover` on a terminal in `~/work/anklipper` and answers yes
- **THEN** the entry is removed from the hub in a store commit, and `anklipper` is reported as new and offered for registration

#### Scenario: Keep ignoring
- **WHEN** the same, and the user answers no
- **THEN** the hub is unchanged and `anklipper` is not reported

#### Scenario: Wildcard entry
- **WHEN** `ignored` has `~/work/old-*` and the user runs `frip discover` in `~/work/old-api`
- **THEN** the question names `~/work/old-*` and says the other folders it matches will be found again too

### Requirement: Ignored current folder without a terminal
Without a terminal, `frip discover` run in an ignored folder SHALL only name the matching entry on standard error, with a hint to run `frip discover` there on a terminal, and SHALL NOT change the hub.

#### Scenario: Without a terminal
- **WHEN** the user runs `frip discover | less` in an ignored folder
- **THEN** standard error names the ignored entry with a hint, and the hub is unchanged
