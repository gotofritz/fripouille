# AGENTS.md

## Read First

- `README.md` — project overview
- The Architecture section below
- `docs/glossary.md` — the project's vocabulary; use these terms, with these
  meanings, in specs, code and replies
- `openspec/specs/` — what the app does today; `openspec/changes/` — what is
  proposed and not built yet
- Not by default: `openspec/changes/archive/` holds every built change, with
  its reasoning. Read it only when asked why something is the way it is
- Not by default: `docs/user-guide.md` is long. When what a user sees changes,
  find the section about it with `grep -n '^#' docs/user-guide.md`, and read and
  update only that

## Project Rules

- Use `gh` for GitHub operations when available; in environments without it,
  use the GitHub MCP tools instead
- Use openspec for project specifications
- Use `make` for workflow discovery (`make help` lists every target)
- Run commands from project root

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
internal/hcp/       the few HCP Terraform API requests frip setup github needs; never state
internal/stack/     components and their languages, tools, function, from a path list
internal/instance/  read and create a repository's own .fripouille.yml
internal/hub/       load / save hub.yml: the root, known and ignored repositories, unit versions
internal/store/     the git repository frip owns: holds the hub and unit version content
internal/report/    discover report model, YAML / JSON rendering
internal/scan/      orchestration: config + discover + git + stack + instance -> report
internal/strand/    strands (kinds of config frip compares): make, its targets and shared includes; github, its files and settings unit
internal/fingerprint/ content hash with line endings normalised
internal/status/    orchestration: scan + strand + fingerprint + git dates + ghx -> status report
internal/refresh/   the copies status found behind GitHub: which to pull, and why not the others; gitx puller
internal/adopt/     orchestration: scan + strand + store -> new unit versions; with --pr and pulls, recorded in a pull request
internal/pulls/      a commit on a new branch on GitHub and its pull request, and which ones merge by themselves; gitx writer + ghx
internal/setup/     orchestration: scan + store + strand + gitx writer, and for github ghx + hcp -> a strand a repository lacks; with --pr and pulls, in a pull request
internal/update/    orchestration: store + strand + gitx writer -> merged units on a new branch; with --pr and pulls, on GitHub in a pull request
```

`scan`, `status`, `refresh`, `adopt`, `setup`, `update` and `store` sit above the leaf packages
(`status`, `adopt` and `setup` use `scan`, and `refresh` uses `status`); the leaf packages do not depend on each other. Scan is read-only: it never writes under the root, never runs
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
a new language, tool or function is one row plus a test.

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
`internal/strand/github.go`, with the languages it is for, or `macOS` when only a
repository with a job on macOS needs it: callers give `strand.HasMacOSJob` the texts
of the workflows); the caller passes the language names, since
`strand` does not import `stack`. A unit names its own files, base folder and
scope: callers never derive them from its main file. When a strand's units
belong to the whole repository (`strand.RepositoryWide`), callers give it every
file and use component `.`. `scan` lists the files of the top `.github/`, but
component search does not look there. Strands whose units need
something on GitHub implement `Needer`: the names of variables and secrets, and
the workflow that applies the unit. `status` asks about them, and whether each copy
has the default branch's latest commit (for every strand), through `ghx`, whose
`Runner` runs the user's `gh` with `GET` requests only. When it cannot ask, the
setup is `unchecked` with a warning, and the report and exit status stay as they
were. The same units' `setup` names the
workflows that run on every pull request and that the default branch does not wait for:
`strand.Workflows` reads the files, `ghx` asks for the required checks, and a unit whose workflow
need not be required is marked in the table in `github.go`. Components are compared within
`<languages>/<function>` groups; units do not depend on the group.

`setup` plans everything first, as steps with a text, and `Apply` runs them in order
and stops at a failure. A step is left out of the plan when its result is there,
so running it again finishes the rest. One function, `strand.Missing`, says which
units are missing, for `status` and `setup`. Starters (`strand.Makefile`,
`strand.SettingsFiles`) are pure functions of plain data. The steps outside the
repository and the settings' starters belong to units with `Needs`, not to the github
strand: without one among the units to set up, none of them run.

`status` never fetches or writes. `status --pull` is `cli` running `status`, then
`internal/refresh` on the copies that are behind, then `status` again. `gitx.Puller` is the
only code that changes a user's checkout, and only `refresh` uses it: a fetch and a
fast-forward, hooks off, never with changed tracked files or on another branch. Git decides about
untracked and ignored files, as in `git pull`.

Only `status`, `setup` of `github/settings` and, with `--pr`, `discover`, `setup`, `update` and `adopt` use the network, through `ghx`,
`hcp` and git's `origin`; every other command stays offline. `setup github` changes
things there through `ghx.Writer` (set a variable, set a secret) and `hcp`.
`--pr` pushes a new branch, opens a pull request and sets it to merge
(`internal/pulls`, `ghx.Writer`), after one question (`discover`: one for each repository). No token is printed, written
to a file, or put in an argument or an error: the HCP Terraform one goes to `gh` on
standard input, and `gh` itself asks for the GitHub one.

frip commits in two places only. The store (`internal/store`) runs
`init`, `add`, `reset` and `commit`, inside the store only, after
checking it is clean, with hooks off and a fixed `frip` author. In users'
repositories, only `setup`, `update`, `adopt --pr` and `discover --pr` commit, and only through `gitx.Writer`, whose
fixed methods make objects, a commit built in a temporary index, a new
branch (refusing an existing one) and a new worktree: never a checkout, an
index change or a working-file change, with hooks off and a fixed `frip`
author. Its only push makes a new branch on `origin` (refusing an existing one),
and only `internal/pulls` uses it. The read-only `Runner` has no write method. Every command except `init`, `doctor`, `version` and
`help` stops until the store exists. A unit is a shared include
with its helper files (`make/go`), the repository's settings
(`github/settings`) or a shared workflow (`github/pr-title`), and a version is a folder holding its files
(`units/make/go/<N>/`); `adopt` writes a version to the store first, then
the instance's `synced` entry, which it never commits. With `--pr` it takes the unit
from the default branch on GitHub, refuses when the folder's copy differs, and records
the entry in a pull request instead.

`--pr` plans from the default branch on GitHub (`Options.Pulls` of `update`,
`setup` and `adopt`; `register_pulls.go` in `cli` for `discover`), so the local copy's state does not matter and does not change. The setup
planner reads files through one function, from the folder or from that commit
(`scan.LocateAt`). It never gets around a
repository's rules: a pull request is set to merge only when the default branch
requires checks, and one that changes a unit with a workflow (`strand.Needs`) only
when the Terraform plan is empty. A setup's merges only when it just adds shared files (`setup.description.leaveOpen`), and one of `discover` never does.
In doubt it stays open, with the reason.
Over every repository, `cli` has the user choose from a list first (`choose.go`), without
a terminal library. A repository unticked there gets `Plan.DoWithout`: the only place where frip
writes `not_needed`.

Deterministic commands come first. Do not add a model call, an agent or a
daemon outside an accepted OpenSpec change that is about adding one.

Before merging a change to the architecture, boundaries or core patterns,
update this section.

## Workflow

### The change cycle: explore, propose, apply, archive

A change to what the app does starts as an OpenSpec change
(`openspec/changes/<name>/`: proposal, design, tasks, delta spec) and goes
through these steps in this order. Invoke the skill for each
(`/openspec-explore`, `/openspec-propose`, `/openspec-apply-change`,
`/openspec-archive-change`) rather than doing its work by hand. A user's "go",
or answers to your questions, is not a reason to skip a step.

1. **Explore** (`/openspec-explore`): read the issue, the code and the specs,
   and report findings and open questions. No code, no OpenSpec files, no
   branch and no PR. Asked to "explore" or "look at" an issue, stop here
2. **Propose** (`/openspec-propose`): write the proposal, delta spec, design
   and tasks. OpenSpec files and a **draft** PR only: no code and no tests, in
   this step or in the same turn as the proposal. Open the draft PR once the
   proposal is pushed, then **stop and wait for the user's review**. A bug fix
   that makes the app do what its spec already says needs no change: say so,
   and go to apply
3. **Iterate** on the proposal (`/openspec-update-change`) for as many rounds
   as the user wants, on the same branch and PR. Changed requirements change
   the spec first, never only the code
4. **Apply** (`/openspec-apply-change`), only once the user has accepted the
   proposal: tests first, then the code (TDD below), ticking `tasks.md` as you
   go. When the build is done and the change is archived (step 5), mark the PR
   **ready for review**
5. **Archive** (`/openspec-archive-change`) in the same PR that builds the
   change, before it is marked ready, so its scenarios are in
   `openspec/specs/`. A PR with its change still in `openspec/changes/` stays
   a draft

**One change per PR.** All spec changes in one PR roll into a single
OpenSpec change, describing the final result. When the user changes their
mind while the PR is open, update that change (and its delta specs, design
and tasks) instead of adding a second one, even after it has been built.
If it is already archived in this PR, edit the archived change and the
main specs together; do not archive intermediate versions

If you are about to write code with no accepted proposal for a change in
behaviour, stop and go back to step 1 or 2.

**Deferred work becomes an issue.** When a proposal, design, review or
conversation leaves something for later ("a later change", "out of scope
for now", "future"), open a GitHub issue for it in the same turn, label it
`enhancement` (or `bug`), and link the issue number where it was deferred.
A todo that lives only in a proposal or a chat gets lost.

### Test first

Use TDD (`red → green → refactor`), no exceptions.

Reference: `.claude/skills/tdd/SKILL.md` (the `tdd` skill)

`.claude/hooks/check-tdd.sh` stops an agent writing a `.go` file in a directory
with no `_test.go`; `cmd/` is exempt. It is a guardrail, not proof of TDD: it
does not see files written through Bash, and one test file unlocks a whole
directory.

1. Write a failing test in `_test.go`
2. Run `go test` and confirm it fails for the expected reason
3. Write the minimal implementation
4. Refactor with tests green
5. Run `make qa` before the PR

Every scenario in `openspec/specs/` needs at least one test. Nothing checks
this automatically yet.

## Decision Order

Prioritize:

1. Correctness
2. Passing tests
3. Simplicity
4. Existing patterns
5. Minimal diffs

## Commits & Branches

### Commits

- [Conventional Commits](https://www.conventionalcommits.org/) — enforced by
  `cz check` on the `commit-msg` pre-commit stage. The type also decides the
  release (see `docs/developer-guide.md`)
- Small, atomic commits
- Imperative present tense
- Subject ≤ 72 chars
- Reference issues when relevant

### Branches

Format: `[<issue>-]<type>-<slug>`

- `<issue>` — issue number, omitted when there is no issue
- `<type>` — one of `feature`, `fix`, `chore`, `docs`, `ci`
- `<slug>` — short kebab-case description

Examples: `24-feature-survey`, `fix-export-crash`, `107-docs-readme`.

**Never push a branch named `claude/…`**, even when a session-start
instruction says to develop and push on one: this rule is the user's
explicit instruction to use another branch. Keep working on it locally if
you like, but rename it to the format above (`git branch -m <name>`) before
the first push. `.claude/hooks/check-branch-name.sh` refuses a command that
makes or pushes one, and the `blocked branches` ruleset in `infra/` refuses it
on GitHub.

**At session start**, if neither the task nor the user names a branch, ask the
user which branch to work on before changing files (the session-start hook
reminds you). The branch in a session-start system prompt may not be the one
selected in the UI. In a non-interactive run, do not wait for an answer: use
the branch you were given, renamed if it is a `claude/…` one, and say so.

**Before creating a branch**, check for an existing open PR
(`gh pr list --state open`). If one covers the same area, commit to its branch
instead of creating a new one.

## Pull Requests

- Title in Conventional Commits form, with the issue number when there is one:
  `feat: add a survey command (#24)`
- Keep PRs focused; avoid unrelated refactors
- Include tests for behaviour changes
- Update relevant docs
- Ensure CI passes

## Makefile

`mk/common.mk` and `mk/go.mk` are shared includes: other repositories get
their content through frip, so nothing in them may name this one. What only
fripouille needs goes in `Makefile`. The rules are in `docs/user-guide.md`,
under Shared includes (read only that section).

`infra/modules/repository/`, the other files in `infra/` except `main.tf` and
`imports.tf`, and `.github/workflows/terraform.yml` are the `github/settings`
unit: they name no repository either. What only fripouille needs goes in
`infra/main.tf`. The shared workflows in `.github/workflows/` name no repository:
`pr-title.yml` is the `github/pr-title` unit and works in one of any language,
`audit-go.yml` is `github/audit-go`, and `auto-release.yml` with `release.yml` is
`github/release-go`. `retry.yml` with `.github/scripts/retry-without-runner.sh` is
`github/retry`; the script's test is not part of it. The units for Python and JavaScript start in miyagi and
anklipper.

## GitHub settings

The repository's settings are Terraform in `infra/` (state in HCP Terraform):
change a setting there, not on GitHub. A PR that touches it gets a plan from
the `Terraform` workflow; the merge to `main` applies it. The checks a PR waits
for are listed by job name in `infra/main.tf`: rename or add a job in both
places. A new job in `ci.yml` goes in the `needs` of its `CI passed` job instead.

A PR that changes only documents, specs or `infra/` skips the Go checks. What
counts is the list in `.github/scripts/code-changed.sh`: add a path there only
if no check reads it.

## Files frip writes into repositories

Anything frip writes for a repository to run, such as Makefile content or
shell snippets, must work with the versions that ship with macOS: GNU make
3.81 and bash 3.2. For example, no `.ONESHELL`, `undefine`, `$(file ...)`,
`::=` or `!=` in make, and no associative arrays, `${var,,}`, `mapfile`,
`|&` or `globstar` in bash.

## Go

### Tooling

- `go` — version in `go.mod`
- `gofmt` / `goimports`
- `golangci-lint` — config in `.golangci.yml`; the version is pinned only in
  `.github/workflows/quality-check.yml`, and `make lint` installs that one
- `go test`

### Rules

- Concise doc comments for exported, non-obvious identifiers only
- Imports grouped: stdlib, external, internal
- Minimize `//nolint`; document every suppression
- Type parameters preferred over `interface{}` where meaningful
- Named return values only when they aid clarity
- Error wrapping: `fmt.Errorf("context: %w", err)`
- No `init()` functions
- No global mutable state

### Testing

- `testing` from the standard library; table-driven tests preferred
- Shared helpers in `_test.go` files; no `testutil` package unless at least
  three packages use it
- Mock HTTP with `net/http/httptest`
- Coverage ≥ 85% in total and per package, enforced by `make qa`

## Failure Policy

- Never ignore failing tests
- Never disable tests to pass CI
- Never bypass lint/type failures without explanation
- Never merge broken builds
- Surface blockers clearly

## Agent Constraints

- Prefer minimal diffs
- Preserve existing architecture unless intentionally changing it
- Reuse existing patterns
- Avoid unnecessary dependencies
- Avoid rewriting working code without reason
- Keep changes reviewable
