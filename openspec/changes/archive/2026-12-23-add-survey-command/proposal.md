# Proposal

## Why

The user keeps many repositories whose Makefiles, Terraform, GitHub
workflows and agent setup drift apart. For example, the `tdd` skill was
copied unchanged with Python examples into a Go project, and griot's
Terraform still lacks fixes that its copy in this repository got.
Before `frip` can compare anything, it has to find the user's projects
reliably, including worktree layouts such as `<project>/main/`. This
change adds `frip survey` with that foundation. The comparisons
themselves come in the strand changes that follow.

## What Changes

- New command `frip survey [--root DIR] [--config FILE] [--format yaml|json]`.
- It finds the project roots under `--root` (default: the current
  directory), by `.git` or by an optional worktree subpath, with
  optional ignore patterns and a search depth.
- For each project it reports its path and git facts: GitHub
  `owner/repo`, branch and head commit. It also lists folders it skipped,
  with the reason.
- New optional config file, `~/.config/fripouille/fripouille.yml` by
  default. Its settings sit at the top level, to be shared by later
  commands: `root`, `ignore`, `root_subpath`, `max_depth`. `root` saves
  passing `--root` every time; `--root` still wins, and the current directory is the fallback. An explicit `--config` replaces the
  default file. It is not merged with it.
- Survey is read-only: it never writes to a repository, never runs
  anything from one, and makes no network calls.

### Decisions

Settled by the user:

1. **"Strand"** is the name for a standalone addition that knows one
   kind of configuration. ("Module" clashes with Go modules, and
   "capability" with OpenSpec's own term.)
2. **Config path** is `~/.config/fripouille/fripouille.yml`, following
   `$XDG_CONFIG_HOME`. `--config` replaces it rather than merging, as
   most CLI tools do. Merging by level can come with per-repo config later.
3. **A `root_subpath` folder with no `.git` is still surveyed**, with a
   warning, because strands such as Terraform do not need git.
4. **The proposal is split** into five changes, so each PR stays small.

### Follow-up changes (proposed separately)

1. `add-survey-command` (this change): projects and git facts.
2. `add-make-strand`: the strand framework, file fingerprints and last
   commit dates, the `by_strand` view, and `--make`.
3. `add-terraform-strand`: `--terraform`.
4. `add-github-strand`: `--github`.
5. `add-agents-strand`: `--agents`, for all coding agents.

Changes 3 to 5 depend on 2, and 2 depends on this one.

Later, not proposed yet:

- Units inside files: targets, workflows, skills, Terraform resources.
- Declared versions and variant numbers from history.
- Context-fit findings, such as the `tdd` case.
- `frip show`, `frip diff` and `frip sync`, including Terraform-managed
  GitHub settings (with griot as the first real case).
- Any model call, agent, daemon or pull request.

## Capabilities

### New Capabilities

- `survey`: the `frip survey` command. Covers project root discovery,
  per-project git facts, the report and its formats, and the read-only
  guarantees. Strand changes add to it.
- `config`: where `frip` finds its config file, what happens when it is
  missing or invalid, and the shared settings it holds.

### Modified Capabilities

None. There are no specs yet.

## Impact

- New packages `internal/config`, `internal/ignore`,
  `internal/discover`, `internal/gitx`, `internal/report` and
  `internal/survey`, plus a `survey` command in `internal/cli`. The
  `AGENTS.md` Architecture section is updated to match.
- New dependency: `go.yaml.in/yaml/v3` for the config file and the report.
- Calls the `git` executable (read-only commands only). Without git,
  survey still runs and leaves git facts empty.
