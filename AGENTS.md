# AGENTS.md

Read these first. They apply here, and frip manages them. They start in this
repository, so a change to one is a change for every repository.

@.agents/rules/common.md
@.agents/rules/tdd.md
@.agents/rules/openspec.md
@.agents/rules/go.md
@.agents/rules/cli.md

## Read First

- `README.md` — project overview
- The Architecture section below
- `docs/glossary.md` — the project's vocabulary; use these terms, with these
  meanings, in specs, code and replies
- Not by default: `docs/user-guide.md` is long. When what a user sees changes,
  find the section about it with `grep -n '^#' docs/user-guide.md`, and read and
  update only that

## Architecture

`frip` is a command-line tool for one user, on their own machine. Its design
is still being explored, so this section describes only what exists:

```
cmd/frip/           entry point: turns the CLI's result into an exit code
internal/cli/       cobra root and commands; thin: parse input, call, render
internal/config/    locate, load and validate fripouille.yml
internal/ignore/    gitignore-style pattern matcher
internal/discover/  find project roots under a root
internal/gitx/      git runner (read-only: no shell, timeouts, fsmonitor and pager off) and a write-limited writer, which also fetches a branch and pushes a new one; a puller, which fast-forwards a checkout
internal/ghx/       gh runner: read-only questions to GitHub (no shell, timeouts, no prompts) and a writer for variables, secrets and pull requests
internal/hcp/       the few HCP Terraform API requests frip provision needs; never state
internal/stack/     components and their languages, tools, tags, from a path list
internal/instance/  read and create a repository's own .fripouille.yml
internal/hub/       load / save hub.yml: the root, known and ignored repositories, unit versions
internal/store/     the git repository frip owns: holds the hub and unit version content
internal/report/    discover report model, YAML / JSON rendering
internal/scan/      orchestration: config + discover + git + stack + instance -> report
internal/strand/    strands (kinds of config frip compares): make, its targets and shared includes; github, its files and settings unit; agents, the skills, rules and hooks of coding agents; tooling, the settings of linters; docs, the documents for people
internal/fingerprint/ content hash with line endings normalised
internal/status/    orchestration: scan + strand + fingerprint + git dates + ghx -> status report
internal/refresh/   the copies status found behind GitHub: which to pull, and why not the others; gitx puller
internal/adopt/     orchestration: scan + strand + store -> new unit versions; with --pr and pulls, recorded in a pull request
internal/pulls/      a commit on a new branch on GitHub and its pull request, and which ones merge by themselves; gitx writer + ghx
internal/add/       what to put on top of a commit so that a repository has the units it lacks, with their first files; writes nothing
internal/newrepo/   orchestration: store + add + gitx writer -> a new repository with a bare manifest and the units it should have, in the hub
internal/forget/    orchestration: store + gitx -> a repository out of the hub and its instance file deleted; with --pr and pulls, deleted in a pull request
internal/update/    orchestration: store + strand + add + gitx writer -> merged and added units on a new branch; with --pr and pulls, on GitHub in a pull request
internal/provision/ orchestration: add + ghx + hcp + gitx writer -> github/settings with its workspace, variables and secrets; with --pr and pulls, in a pull request
```

`scan`, `status`, `refresh`, `adopt`, `add`, `newrepo`, `update`, `provision`, `forget` and `store` sit above the leaf packages
(`status`, `adopt` and `add` use `scan`, `refresh` uses `status`, and `update`, `provision` and `newrepo` use `add`); the leaf packages do not depend on each other. Scan is read-only: it never writes under the root, never runs
anything from a project, and calls git only through `gitx` for read-only
queries. Writing is a separate step in `cli` (the `discover` command): it
creates a new repository's `.fripouille.yml` only with the user's consent or
`--create`, never in a repository with uncommitted changes and never commits
it, and commits the hub in the store. Without a terminal and without flags,
discover writes nothing under the root. With `--pr` the file goes in a pull request
instead, and the hub keeps its address (`pull`) until the folder has the file: such a
project is `waiting`, and never offered again offline. `stack` never touches the
filesystem: `scan` gives it the files
git lists (`ls-files`, so each repository's ignore rules apply), or a
bounded walk when there is no git. Detection rules are tables in `stack`:
a new language or tool is one row plus a test. A tag exists only while a unit is for it (a test in
`strand` checks that): add it to `stack.Tags`, and a row to detect it if a file name can tell. The tags an
instance declares replace the detected ones.

`status` is read-only like scan. It takes each instance's file list from
`scan`, offers every file to each strand's `Includes`, and gives each kept
file to its nearest component. A strand is a type in `internal/strand`
listed in `All()`; the CLI makes one flag per strand, so a new strand
needs no CLI edit. Strands made of parts implement `Itemizer` (make:
targets), and those with parts every component needs implement
`Requirer`: a new required make target is one row in `requiredTargets`
plus a test. A component's targets include those of a shared include in a folder
above that its Makefile names (`Includer`). `not_needed` in the instance file takes unit keys
and required targets (`make/test`), so no required target may be named like a unit. Strands with pieces versioned as a whole implement
`Unitizer` (make: shared includes, `mk/common.mk` and `mk/<language>.mk`
with helper files in `mk/<name>/`; github: `github/settings` and
shared workflows such as `github/pr-title`, one row each in the table in
`internal/strand/github.go`, with the languages and tags it is for, or `macOS` when only a
repository with a job on macOS needs it: callers give `strand.HasMacOSJob` the texts
of the workflows); the caller passes the language names, since
`strand` does not import `stack`. A unit names its own files, base folder and
scope: callers never derive them from its main file. When a strand's units
belong to the whole repository (`strand.RepositoryWide`), callers give it every
file and use component `.`. `scan` lists the files of the top `.github/`, `.agents/`,
`.claude/` and `.gemini/`, but
component search does not look there. The agents units are one row each in the table in
`internal/strand/agents.go`, with the languages or tags they are for. Strands whose units
work only when a file of the repository's own names them implement `Wirer` (agents: imports in
`AGENTS.md`, hooks in `.claude/settings.json`; tooling: the files in `tooling_own.go`): `Gaps` says which lines are missing, for `status`
(`lacks`) and `add`, and `Starters` gives the first of such files (tooling: also those in
`tooling_python.go`, which use no unit). One that is also a `Filler` puts some gaps right itself: agents adds the
imports of the rules added now below the first run of them, the only change `add` makes to such a file besides blocks. The tooling units (`internal/strand/tooling.go`, one row each)
belong to components, so a `Wirer` is asked about each component, with paths from its folder.
Three of them are blocks (`strand.Block`, in `block.go`): lines between two markers in a file of the
repository's own, which belong to component `.` (`strand.OfRepository`). A version holds those lines only:
`Unit.Of` takes them out of a file and `Unit.In` puts them back, wherever `status`, `adopt`, `update` and `add`
read or write a unit's files. A file without the block does not have the unit, so callers pass file lists through
`strand.Held` first; one with broken markers is reported (`strand.Broken`) and left alone. frip looks for the text,
does not interpret the file, and never changes one that is there. A link in a unit is stored,
compared and written as a link (`gitx.Link`), never followed, and one to a place outside the
repository is refused.
`tooling/dependabot` is a computed block (`Block.Computed`): `dependabot.go`, a pure function of
`strand.Repository` (from `scan.Located.Repository`), says what it holds. It has no version in the store and
no `synced` entry, `adopt` refuses it, and `add` works it out last (`scan.Rework`), for the files as they will be.
The docs strand (`internal/strand/docs.go`) also implements `Documenter`: documents that a repository writes itself,
with keys like required targets, of which frip checks only that they are there and what the README links to.
A unit for which `strand.KeepsOwn` is true, the licence, never replaces a file that is not recorded.
Whether a unit started in the repository is in the hub: its version 1 came `from` there. Strands whose units need
something on GitHub implement `Needer`: the names of variables and secrets, and
the workflow that applies the unit. `status` asks about them, and whether each copy
has the default branch's latest commit (for every strand), through `ghx`, whose
`Runner` runs the user's `gh` with `GET` requests only. When it cannot ask, the
setup is `unchecked` with a warning, and the report and exit status stay as they
were. The same units' `setup` names the
workflows that run on every pull request and that the default branch does not wait for:
`strand.Workflows` reads the files, `ghx` asks for the required checks, and a unit whose workflow
need not be required is marked in the table in `github.go`. Components are compared with those
in the same languages; units do not depend on that.

`update` merges the units that are behind first, in memory, and `add.Make` plans on top of that commit and those
changes (`Options.Before`): each strand for the files as the ones before it leave them, the outer folders first. Both go in
one commit. `add.First` is that plan for a repository that is not there yet, whose only files are those that
`newrepo` gives it: the manifest (`newrepo/base.go`, kept to what the tools cannot do without) and the
instance file. `newrepo` builds in a hidden folder in the root and renames it last, so that nothing half
done has the new name. There are no templates or starter apps: an agent copies from a repository in use.
One function, `strand.Missing`, says which
units are missing, for `status` and `add`. Starters (`strand.Makefile`,
`strand.SettingsFiles`) are pure functions of plain data.

`add` leaves out `github/settings`, unless it gets the settings on GitHub (`Options.Settings`), which only `provision`
gives it: that unit needs more than files. `provision` plans everything first, as steps with a text, and `Apply` runs
them in order and stops at a failure. A step is left out of the plan when its result is there,
so running it again finishes the rest.

`status` never fetches or writes. `status --pull` is `cli` running `status`, then
`internal/refresh` on the copies that are behind, then `status` again. `gitx.Puller` is the
only code that changes a user's checkout, and only `refresh` uses it: a fetch and a
fast-forward, hooks off, never with changed tracked files or on another branch. Git decides about
untracked and ignored files, as in `git pull`.

Only `status`, `provision` and, with `--pr`, `discover`, `update`, `adopt` and `forget` use the network, through `ghx`,
`hcp` and git's `origin`; every other command stays offline. `provision` changes
things there through `ghx.Writer` (set a variable, set a secret) and `hcp`.
`--pr` pushes a new branch, opens a pull request and sets it to merge
(`internal/pulls`, `ghx.Writer`), after one question (`discover`: one for each repository). No token is printed, written
to a file, or put in an argument or an error: the HCP Terraform one goes to `gh` on
standard input, and `gh` itself asks for the GitHub one.

frip commits in three places only. The store (`internal/store`) runs
`init`, `add`, `reset` and `commit`, inside the store only, after
checking it is clean, with hooks off and a fixed `frip` author. In users'
repositories, only `update`, `provision`, `adopt --pr`, `discover --pr` and `forget --pr` commit, and only through `gitx.Writer`, whose
fixed methods make objects, a commit built in a temporary index, a new
branch (refusing an existing one) and a new worktree: never a checkout, an
index change or a working-file change, with hooks off and a fixed `frip`
author. Its only push makes a new branch on `origin` (refusing an existing one),
and only `internal/pulls` uses it. The third is a new repository, which `newrepo` makes with
`gitx.Writer.Create`, in a folder that is no repository yet. The read-only `Runner` has no write method. Every command except `init`, `doctor`, `version` and
`help` stops until the store exists. A unit is a shared include
with its helper files (`make/go`), the repository's settings
(`github/settings`), a shared workflow (`github/pr-title`) or a part of the agent setup (`agents/tdd`), and a version is a folder holding its files
(`units/make/go/<N>/`); `adopt` writes a version to the store first, then
the instance's `synced` entry, which it never commits. With `--pr` it takes the unit
from the default branch on GitHub, refuses when the folder's copy differs, and records
the entry in a pull request instead.

`forget` is the only command that deletes a file in a user's folder: the instance file, never
with changes that git does not have, and after the hub's commit. With `--pr` the hub comes last.
`hub.Ignore` removes the instance at that path, so that a folder is never both.

`--pr` plans from the default branch on GitHub (`Options.Pulls` of `update`,
`provision` and `adopt`; `register_pulls.go` in `cli` for `discover`), so the local copy's state does not matter and does not change. Without it
they plan from the head commit: `add` never reads the working copy. `--pr` never gets around a
repository's rules: a pull request is set to merge only when the default branch
requires checks, and one that changes a unit with a workflow (`strand.Needs`) only
when the Terraform plan is empty. An update's merges only when what it adds are shared files (`add.Plan.LeaveOpen`), and one of `discover` or `provision` never does.
In doubt it stays open, with the reason.
On a terminal `cli` has the user choose what `update` adds from a list (`update_choose.go`, `choose.go`), without
a terminal library. What is unticked there, and the units left out of `frip new`, are the only places where frip writes
`not_needed`.

Deterministic commands come first. Do not add a model call, an agent or a
daemon outside an accepted OpenSpec change that is about adding one.

Before merging a change to the architecture, boundaries or core patterns,
update this section.

## Shared files that start here

`mk/common.mk` and `mk/go.mk` are shared includes: other repositories get
their content through frip, so nothing in them may name this one. What only
fripouille needs goes in `Makefile`. The rules are in `docs/user-guide.md`,
under Shared includes (read only that section).

`infra/modules/repository/`, the other files in `infra/` except `main.tf` and
`imports.tf`, and `.github/workflows/terraform.yml` are the `github/settings`
unit: they name no repository either. What only fripouille needs goes in
`infra/main.tf`. The shared workflows in `.github/workflows/` name no repository:
`pr-title.yml` is the `github/pr-title` unit and works in one of any language, `ci-go.yml` is `github/ci-go`,
`audit-go.yml` is `github/audit-go`, and `auto-release.yml` with `release.yml` is
`github/release-go`. `PULL_REQUEST_TEMPLATE.md` is `github/pr-template`, and `CONTRIBUTING.md` and `LICENSE` are the docs units:
how to set up fripouille goes in `docs/developer-guide.md`. `retry.yml` with `.github/scripts/retry-without-runner.sh` is
`github/retry`; the script's test is not part of it. The units for Python and Swift start in miyagi and luthor,
those for JavaScript and browser extensions in anklipper.

At an edit to a shared file, `check-shared-files.sh` reminds the agent that it is one. It has its own
table of the files each unit holds. A new unit, or a file added to one, goes in both.

`.golangci.yml` is the `tooling/golangci-lint` unit and names no repository: an exception goes in the code,
as `//nolint`. The `tooling/ruff` unit starts in miyagi, `swiftlint` and `swift-format` in luthor, and `typescript`,
`eslint` and `browser-extension` in anklipper.

One repository with code is reason enough for a unit: the next project of its kind then starts with the rules.
Without code, wait.

The agent files in `.agents/` and `.claude/` are the `agents` units, listed in
`internal/strand/agents.go`, and name no repository. What is only about fripouille
goes in this file, never in `.agents/rules/`. `.claude/settings.json` and the tests
of the hooks (`.claude/hooks/test-*.sh`) are in no unit. The `openspec` skills come from
OpenSpec: change them with `openspec update` only.

## GitHub settings

The repository's settings are Terraform in `infra/` (state in HCP Terraform):
change a setting there, not on GitHub. A PR that touches it gets a plan from
the `Terraform` workflow; the merge to `main` applies it. The checks a PR waits
for are listed by job name in `infra/main.tf`, besides `Conventional Commit title` and `Go checks`, which the
module finds in the shared workflows: rename or add a job in both places. A new job in `ci-go.yml`
goes in the `needs` of its last job instead.

A PR that changes only documents, specs or `infra/` skips the Go checks. What
counts is the list in `.github/scripts/code-changed.sh`: add a path there only
if no check reads it.

## Files frip writes into repositories

Anything frip writes for a repository to run, such as Makefile content or
shell snippets, must work with the versions that ship with macOS: GNU make
3.81 and bash 3.2. For example, no `.ONESHELL`, `undefine`, `$(file ...)`,
`::=` or `!=` in make, and no associative arrays, `${var,,}`, `mapfile`,
`|&` or `globstar` in bash.

## Only here

- `cz check` runs on commit messages, and a commit's type also decides the release
  (see `docs/developer-guide.md`)
- `check-tdd.sh` exempts `cmd/`
- Nothing checks yet that every scenario has a test: check it yourself
- The `blocked branches` ruleset in `infra/` refuses a `claude/…` branch on GitHub too
