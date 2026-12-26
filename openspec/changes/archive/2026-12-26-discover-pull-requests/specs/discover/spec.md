# discover Delta

## ADDED Requirements

### Requirement: Registering with a pull request
With `--pr`, answering "create" SHALL open a pull request into the default branch on GitHub from a new branch `frip/discover-<date>-<n>`, with one commit that adds `.fripouille.yml`, instead of writing the file in the project's folder. After the pull request is opened, frip SHALL print its address, record the project in the hub with it, and report the project as `waiting`.

#### Scenario: Create on a terminal
- **WHEN** `b` and `c` are new, the user runs `frip discover --pr` and answers "create" for `b` and "skip" for `c`
- **THEN** `b` has one open pull request that adds `.fripouille.yml`, its folder has no such file, and `c` stays `new`

### Requirement: Registering from GitHub
With `--pr`, the file and the question SHALL list the components of the default branch on GitHub, and frip SHALL NOT change the project's branches, index or files.

#### Scenario: Uncommitted changes
- **WHEN** `b` has uncommitted changes and the user answers "create" with `--pr`
- **THEN** the pull request is opened without asking about them, and they are as they were

#### Scenario: Feature branch checked out
- **WHEN** `b` has a branch checked out that adds a component `ui`, which its default branch on GitHub does not have
- **THEN** the question and the pull request leave `ui` out

### Requirement: What the registration's pull request says
The pull request's description SHALL list the components with their functions, say that they were worked out from file names, and name those that are `unknown` for the user to fill in on the branch. The pull request SHALL stay open for the user to merge, and frip SHALL say so.

#### Scenario: Function not known
- **WHEN** `b` has a component `tools` whose function frip cannot work out
- **THEN** the description names `tools` as one to fill in, and the pull request stays open

#### Scenario: Every function known
- **WHEN** frip works out every function of `b` and its default branch requires checks
- **THEN** the pull request stays open all the same

### Requirement: Waiting for a pull request
A project without a `.fripouille.yml` whose instance in the hub has the address of a pull request SHALL be `waiting`. `frip discover` SHALL NOT ask about it, create its file or ignore it, and SHALL print its name and that address on standard error, saying to merge the pull request and then pull, or, when it was closed, to run `frip discover --pr`. Once the file is in the folder the project SHALL be `known`, and frip SHALL take the address out of the hub.

#### Scenario: Not merged yet
- **WHEN** `b` waits for its pull request and the user runs `frip discover`
- **THEN** `b` is reported as `waiting` with the address, there is no question about it, and nothing is asked of GitHub

#### Scenario: Create all again
- **WHEN** `b` waits and the user runs `frip discover --create` without a terminal
- **THEN** no file is written in `b`

#### Scenario: Pulled
- **WHEN** the pull request is merged and the user has pulled `b`
- **THEN** `frip discover` reports `b` as `known`, and the hub no longer has the address

#### Scenario: File deleted on purpose
- **WHEN** the hub lists `docs` without such an address and its `.fripouille.yml` was deleted
- **THEN** `docs` is `new`, and frip asks about it

### Requirement: Checking what is on GitHub
With `--pr`, `frip discover` SHALL look on GitHub for each project that is new or waiting before it asks. When frip has a pull request open there, the project SHALL be `waiting` for that one. When the default branch has a `.fripouille.yml`, frip SHALL open nothing and say to pull. When a project was waiting and neither is so, it SHALL be `new` again.

#### Scenario: Run twice
- **WHEN** the user runs `frip discover --create --pr` without a terminal, twice, before merging anything
- **THEN** the second run opens no pull request

#### Scenario: Merged and not pulled
- **WHEN** `b`'s pull request is merged and its folder is not pulled yet
- **THEN** frip says to run `git pull` in `b`, and opens nothing

#### Scenario: Closed without merging
- **WHEN** the user closed `b`'s pull request and runs `frip discover --pr` on a terminal
- **THEN** frip asks about `b` as a new project

### Requirement: What registration pull requests need
With `--pr`, `frip discover` SHALL stop before it asks or changes anything, and say how to fix it, when `gh` is missing or not signed in. A new project without a GitHub origin SHALL stay `new`, with a warning that names it, and without a question. `--pr` and `--ignore` SHALL NOT be combined.

#### Scenario: Not signed in
- **WHEN** `gh` has no login
- **THEN** frip says to run `gh auth login`, and nothing is asked, pushed or recorded

#### Scenario: Not on GitHub
- **WHEN** `b` has no `origin` and `c` is on GitHub
- **THEN** a warning says that `b` is not on GitHub, and `c` can be registered

### Requirement: Failures while registering with pull requests
With `--pr`, a project that cannot be fetched, pushed or given a pull request SHALL be reported with the reason and stay `new` while the others continue. frip SHALL record the others in the hub, and SHALL then exit with a non-zero status. When the push succeeded, it SHALL print the address where the user can open the pull request.

#### Scenario: One push refused
- **WHEN** GitHub refuses the push for `b` and `c` can be registered
- **THEN** `c` gets its pull request and is in the hub, `b` is reported with the reason, and the exit status is not zero

## MODIFIED Requirements

### Requirement: Report by project
The report SHALL have `discovered_at`, `root`, `skipped` and a `by_project` section keyed by project name, giving each project's path, git facts, `status` (`known`, `new`, `created` or `waiting`) and `components`. Each component, keyed by its path, SHALL give `exists`, `languages`, `tools`, `function`, `function_detected`, `function_declared` (empty when not declared) and `evidence`.

#### Scenario: Project entry
- **WHEN** project `api` at `~/work/api` has `origin` `https://github.com/acme/api.git` on branch `main`
- **THEN** `by_project.api` has `path` `~/work/api` expanded to an absolute path, `github: acme/api`, `branch: main` and `head` set to the short head commit

#### Scenario: Project without components
- **WHEN** a project has no manifest
- **THEN** its `components` is an empty map

### Requirement: Read-only by default
`frip discover` SHALL NOT create, modify or delete any file under the root, except a new repository's `.fripouille.yml` created with the user's consent, SHALL NOT execute any file or recipe found in a project, and, without `--pr`, SHALL NOT make network requests. Without `--pr`, the only external program it runs under the root is `git`, with read-only subcommands.

#### Scenario: Tree unchanged
- **WHEN** the user runs `frip discover` without a terminal on a tree of git repositories
- **THEN** every file and every git ref under the root is unchanged afterwards

#### Scenario: Makefile is not run
- **WHEN** a project's Makefile has a default target that would create a file
- **THEN** after discovery that file does not exist

### Requirement: Known and new repositories
A project SHALL be `known` when it has a `.fripouille.yml` at its root, and `new` otherwise, unless it is `waiting` for a pull request. Projects whose folder matches the hub's `ignored` list SHALL NOT be reported. Answering "ignore" for a new project SHALL add its absolute path to that list.

#### Scenario: Mixed tree
- **WHEN** the root holds `a` with `.fripouille.yml` and `b` without
- **THEN** `a` has status `known` and `b` has status `new`

#### Scenario: Ignored repository
- **WHEN** `b`'s path is on the hub's `ignored` list
- **THEN** `b` is neither in `by_project` nor in `skipped`

### Requirement: Registering new repositories
When standard input and standard error are terminals, `frip discover` SHALL ask, for each new project in name order, whether to create its `.fripouille.yml`, add it to the hub's ignored list, or skip it. Without `--pr`, creating SHALL write a `.fripouille.yml` listing the detected components with their detected functions, and SHALL NOT commit it. A created project SHALL be reported with status `created`.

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
Without `--pr`, `frip discover` SHALL NOT create `.fripouille.yml` in a project where git reports uncommitted changes (modified, staged or untracked files that are not ignored). On a terminal it SHALL say so and ask whether to retry, after the user has dealt with the changes, or skip; without a terminal it SHALL skip that project with a warning naming it. A project without git SHALL NOT be checked.

#### Scenario: Dirty repository, retry
- **WHEN** the user answers "create" for new project `b`, `b` has a modified tracked file, the user commits it and answers "retry"
- **THEN** `b/.fripouille.yml` is created and `b` is reported as `created`

#### Scenario: Dirty repository, skip
- **WHEN** the user answers "create" for `b`, `b` has uncommitted changes, and the user answers "skip"
- **THEN** no file is written in `b` and `b` stays `new`

#### Scenario: Dirty repository without a terminal
- **WHEN** the user runs `frip discover --create` without a terminal and `b` has uncommitted changes
- **THEN** no file is written in `b`, a warning names `b`, and the other new projects are created

### Requirement: Discover without a terminal
When standard input or standard error is not a terminal, `frip discover` SHALL NOT prompt. Without flags it SHALL treat every new project as skipped and list each on standard error with the command that would register it, and exit with status 0. `--create` SHALL create `.fripouille.yml` for every new project, in a pull request with `--pr`, and `--ignore` SHALL add every new project to the hub's ignored list; the two flags SHALL NOT be combined.

#### Scenario: Piped output
- **WHEN** the user runs `frip discover | less` and project `b` is new
- **THEN** no prompt appears, `b` is listed on standard error with a hint, nothing is written and frip exits with status 0

#### Scenario: Create all
- **WHEN** the user runs `frip discover --create` without a terminal and `b` and `c` are new
- **THEN** both get a `.fripouille.yml` (unless one has uncommitted changes) and are reported as `created`

#### Scenario: Conflicting flags
- **WHEN** the user runs `frip discover --create --ignore`
- **THEN** frip exits with a non-zero status before discovering anything

#### Scenario: Create all in pull requests
- **WHEN** the user runs `frip discover --create --pr` without a terminal and `b` and `c` are new and on GitHub
- **THEN** each gets a pull request, and both are reported as `waiting`

#### Scenario: Only --pr
- **WHEN** the user runs `frip discover --pr` without a terminal and `b` is new
- **THEN** `b` is listed on standard error with a hint, and nothing is opened

### Requirement: Hub registration
`frip discover` SHALL record every known, created or waiting project in the hub's instance list, with its name, path and GitHub `owner/repo`, and SHALL report instances on the list whose path no longer exists as missing on standard error without removing them.

#### Scenario: Registered
- **WHEN** known project `a` is not yet in the hub
- **THEN** after `frip discover` the hub lists instance `a` with its path

#### Scenario: Moved repository
- **WHEN** the hub lists instance `old` at a path that no longer exists
- **THEN** a warning names `old` and its path, and `old` stays in the hub
