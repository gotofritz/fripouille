# Proposal

## Why

The user keeps many repositories whose Makefiles, Terraform, GitHub
workflows and agent setup drift apart. For example, the `tdd` skill was
copied unchanged with Python examples into a Go project, and griot's
Terraform still lacks fixes that its copy in this repository got.
Before `frip` can keep anything in sync, it needs a reliable,
deterministic picture of what each repository has. `frip survey` is
that picture, and it is the first command that does anything.

## What Changes

- New command `frip survey [--root DIR] [--config FILE] [--make]
  [--terraform] [--github] [--agents] [--format yaml|json]`.
- It finds the project roots under `--root` (default: the current
  directory), using optional ignore patterns and an optional worktree
  subpath (for example `<project>/main/`) from a config file.
- For each project it reports git facts (GitHub `owner/repo`, branch,
  head commit). For each **strand** it reports the files that belong to
  it, the date of each file's last commit, and a content fingerprint.
- A strand is a standalone addition that knows one kind of
  configuration. This change ships four: `make`, `terraform`, `github`
  and `agents`. Strand flags limit the survey to those strands; with no
  flag, every strand built into `frip` runs.
- The report has a `by_project` view and a `by_strand` view. The
  `by_strand` view groups files with the same path by fingerprint, so
  identical and diverging copies across repositories show at a glance.
- New optional config file, by default
  `~/.config/fripouille/fripouille.yml`. For now it only holds survey
  settings (`ignore`, `root_subpath`, `max_depth`).
- Survey is read-only: it never writes to a repository, never runs
  anything from one, and makes no network calls.

### Decisions

Settled by the user:

1. **"Strand"** is the name for a standalone addition. ("Module"
   clashes with Go modules, and "capability" with OpenSpec's own term.)
2. **Config path** is `~/.config/fripouille/fripouille.yml`, following
   `$XDG_CONFIG_HOME`.
3. **A `root_subpath` folder with no `.git` is still surveyed**, with a
   warning, because strands such as Terraform do not need git.
4. **The agents strand covers every coding agent**, not just Claude Code:
   Claude, Codex, Gemini, GitHub Copilot, Cursor, Windsurf, Cline, Roo,
   Continue, Amazon Q, Kiro, Junie, OpenCode and Aider, plus the shared
   `AGENTS.md`, `.agents/` and MCP config files.

Recommended defaults, still open to review:

5. **Versioning** in this change means file fingerprints plus last
   commit date. Units (Makefile targets, workflows, skills), declared
   versions and variant numbers from history are follow-up changes.
6. **Survey states facts, not judgments.** "This skill assumes Python
   but the repo is Go" is a later change.

### Out of scope (follow-up changes)

- Units inside files: Makefile targets, workflows and jobs, skills,
  Terraform resources, each with its own fingerprint.
- Declared versions: Terraform and provider constraints, action refs,
  skill frontmatter.
- Variant numbering across repositories from git history.
- Context-fit findings (the `tdd` case).
- `frip show`, `frip diff` and `frip sync`. These include syncing
  Terraform-managed GitHub settings, with griot as the first real case.
- Any model call, agent, daemon or pull request.

## Capabilities

### New Capabilities

- `survey`: the `frip survey` command. Covers project root discovery,
  strand selection, per-project git facts, the report and its formats,
  and the read-only guarantees.
- `config`: where `frip` finds its config file, what happens when it is
  missing or invalid, and the survey settings it holds.
- `strand-make`: which files belong to the Makefile strand.
- `strand-terraform`: which files belong to the Terraform strand, wherever
  they live in the repository.
- `strand-github`: which files belong to the GitHub strand (workflows,
  local actions, Dependabot, pull request and issue templates,
  CODEOWNERS).
- `strand-agents`: which files belong to the agents strand across coding
  agents, and which are never read (personal settings, chat history).

### Modified Capabilities

None. There are no specs yet.

## Impact

- New packages under `internal/` for config, discovery, git access,
  strands, the survey and report rendering. There's a new `survey` command in
  `internal/cli`. `AGENTS.md` Architecture section updated to match.
- New dependency: a YAML library (`go.yaml.in/yaml/v3`) for the config
  file and the report.
- Calls the `git` executable (read-only commands only), which must be on
  `PATH`. Without git, survey still runs and leaves git facts empty.
