# Design

## Context

Today `frip` is a cobra root with a `version` command (`cmd/frip`,
`internal/cli`). There is no config, no file walking and no git access.
`proposal.md` explains why survey comes first, and `specs/` describes the
behaviour. The design has to respect `AGENTS.md`: thin CLI, no global
mutable state, no `init()`, standard-library tests, at least 85%
coverage per package, and few dependencies.

This is change 1 of 5. Its packages need to be ready for strands
(`add-make-strand` and later) without knowing about them.

## Goals / Non-Goals

**Goals:**

- Discovery that handles plain repo folders and worktree layouts.
- Output stable enough to diff two survey runs.
- Nothing in a surveyed repository can make `frip` run code.
- A report model and survey flow that strands can extend without
  reshaping.

**Non-Goals:**

- Looking at files inside projects (strand changes).
- Speed tuning beyond the obvious.
- Saving survey results between runs.

## Decisions

### Package layout

```text
internal/cli/       survey command: flags -> survey.Options -> report.Write
internal/config/    locate, load and validate fripouille.yml
internal/ignore/    gitignore-style pattern matcher
internal/discover/  find project roots under the survey root
internal/gitx/      read-only git runner and the queries survey needs
internal/report/    report model and YAML / JSON rendering
internal/survey/    orchestration: config + discover + git -> report
```

`survey` depends on the others, and the leaf packages do not depend on
each other. `AGENTS.md`'s Architecture section is updated in this change.

*Alternative:* one `survey` package holding everything. That means fewer
files now, but strands, `show`, `diff` and `sync` will all reuse
discovery and git access, so these belong in their own packages.

### Discovery

Discovery runs a breadth-first search from each direct child of the
survey root, down to `max_depth` levels below that child. It uses
`os.Lstat`, so symlinks are never followed. Hidden directories and
`ignore` matches are skipped. A match is recorded and not descended
into, but the search carries on in sibling branches, so
`clientA/p2/main` and `clientA/p3/main` are both found. A direct child
with no match becomes a `skipped` entry.

If the survey root itself contains `.git`, it is the only project. With
`root_subpath` set, the root is also the only project when its own name
equals the subpath.

Discovery returns, for each project, its name, absolute path and whether
it has `.git`. Strand changes walk those paths later.

### Ignore patterns: a small in-house matcher

`internal/ignore` supports the gitignore subset users actually write:
blank lines and `#` comments, `!` negation (last match wins), trailing
`/` for directories only, a leading or inner `/` to anchor to the survey
root, `*`, `?` and `[...]` per segment (`path.Match`), and `**` for any
number of segments. Patterns are matched against slash-separated paths
relative to the survey root.

*Alternatives:* go-git's `plumbing/format/gitignore` would pull in most
of go-git. `sabhiram/go-gitignore` is small but unmaintained. About 100
tested lines is cheaper than either.

### Git access

`gitx.Runner` wraps `exec.CommandContext("git", args...)`. It never uses a
shell. Every call has a 10s timeout and inherits the command's context,
so Ctrl-C stops it. Every call is:

```text
git --no-pager -c core.fsmonitor=false -c core.quotepath=off -C <project> <subcommand> ...
```

with `GIT_TERMINAL_PROMPT=0` and `GIT_OPTIONAL_LOCKS=0` in the
environment. In this change the only subcommands are
`symbolic-ref -q --short HEAD` (branch; it works before the first
commit and is empty on a detached head), `rev-parse --short HEAD`
(head) and `remote get-url origin`. The runner lets later changes add
read-only queries (`add-make-strand` adds `log`).

Turning off fsmonitor and the pager closes the ways repo-level git
config could run a program for these subcommands.

A missing `git` (`exec.ErrNotFound`) is detected once. Survey then runs
in no-git mode with one warning, as the spec requires.

GitHub `owner/repo` is parsed from `origin` in these forms:
`https://github.com/o/r(.git)`, `git@github.com:o/r(.git)` and
`ssh://git@github.com/o/r(.git)`. Anything else leaves it empty.

### Report model and rendering

The report is plain structs with `yaml` and `json` tags in
`internal/report`. `by_project` is a map keyed by project name. Both
`go.yaml.in/yaml/v3` and `encoding/json` sort map keys, and `skipped` is
sorted explicitly, which gives the stable output the spec asks for.
`surveyed_at` is UTC RFC 3339.

Each project entry gets a `strands` map, which stays empty here. Later
changes fill it and add a top-level `by_strand`. Strand data goes under
`strands` rather than directly in the project entry, so the git fact
`github` and the strand `github` never clash.

```yaml
surveyed_at: 2026-12-23T10:00:00Z
root: /home/me/work
skipped:
  - path: notes
    reason: no "main" folder within 2 levels
by_project:
  clientA/project2:
    path: /home/me/work/clientA/project2/main
    github: acme/project2
    branch: main
    head: 1a2b3c4
  fripouille:
    path: /home/me/work/fripouille/main
    github: gotofritz/fripouille
    branch: main
    head: a939817
```

### Configuration loading

`config.Load(path string, explicit bool)` takes the resolved path and
whether it came from `--config`. It decodes with `KnownFields(true)` to
reject unknown keys, then validates ranges. The settings sit at the top
level, not under a `survey` key, because the commands to come (strands,
later sync) work on the same set of projects. `root` is made absolute
at load time: `~/` from the home directory, a relative path from the config
file's folder (so it means the same wherever `frip` runs). The CLI picks the
root in this order: `--root`, the config's `root`, the current folder. The XDG lookup is a pure
function of an env-lookup func and the home directory, so tests can
cover it without touching the real environment.

### CLI

`survey` is a cobra command in `internal/cli`. It parses flags, loads the
config, calls `survey.Run(ctx, opts)` and passes the result to
`report.Write(w, rep, format)`. Warnings go to `cmd.ErrOrStderr()`, and
the report to `cmd.OutOrStdout()`. `--format` and `--root` are validated
before any work starts.

### Testing

- Table-driven unit tests per package, on temporary directory trees.
- Git tests create real repositories with the `git` binary. The no-git
  path is tested with an empty `PATH`.
- Discovery fixtures cover the cases in the spec: plain repos, the
  `<project>/main` worktree layout, several projects under one client
  folder, a match without `.git`, ignored, hidden and symlinked folders.
- A golden-file test pins the YAML and JSON output for one fixture tree.
- A read-only test snapshots every file's content, mode and mtime, plus
  every git ref, before and after a survey, and compares them. It
  includes a Makefile whose default target would create a file.

## Risks / Trade-offs

- [Repo-level git config could run programs] → only the three
  subcommands above, with fsmonitor and the pager off. The read-only
  test covers it.
- [Hidden directories are skipped in discovery, so a repo under
  `.something/` is missed] → intended. It keeps survey out of caches and
  tool folders. Users can point `--root` at such a folder.
- [The in-house ignore matcher differs from git in edge cases] → the
  supported subset is documented and tested. Anything else is matched
  literally.
- [A report shape that strands later have to break] → `strands` and
  `by_strand` are reserved now. Strand changes only add keys.
