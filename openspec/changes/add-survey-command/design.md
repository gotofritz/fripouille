# Design

## Context

`frip` today is a cobra root with a `version` command (`cmd/frip`,
`internal/cli`). There is no config, no file walking and no git access.
See `proposal.md` for why survey comes first, and `specs/` for the
behaviour. The design has to respect `AGENTS.md`: thin CLI, no global
mutable state, no `init()`, standard-library tests, coverage of at least
85% per package, and few dependencies.

## Goals / Non-Goals

**Goals:**

- One pass over the file tree per project, whatever the number of strands.
- A strand is a small, self-contained package. Adding one is that package
  plus one line in a registry.
- Output is stable enough to diff two survey runs.
- Nothing in a surveyed repository can make `frip` run code.

**Non-Goals:**

- Parsing file contents. Strands only classify paths. Units (targets,
  workflows, skills) come in a later change.
- Speed tuning beyond the obvious (single walk, one `git log` per project).
- Saving survey results between runs.

## Decisions

### Package layout

```text
internal/cli/          survey command: flags -> survey.Options -> report.Write
internal/config/       locate, load and validate fripouille.yml
internal/discover/     find project roots under the survey root
internal/ignore/       gitignore-style pattern matcher
internal/gitx/         read-only git runner and the few queries survey needs
internal/fingerprint/  content fingerprint
internal/strand/        Strand interface and the registry
internal/strand/make/   (package makestrand)
internal/strand/terraform/
internal/strand/github/
internal/strand/agents/
internal/survey/       orchestration: discover, walk, classify, git, build report
internal/report/       report model and YAML / JSON rendering
```

`survey` depends on the others. The leaf packages do not depend on each
other, except that strands import `strand`. This is the first real
architecture, so `AGENTS.md`'s Architecture section is updated in the
same change.

*Alternative:* one `survey` package holding everything. That is fewer
files, but strands would not be standalone, which is the point of them.

### A strand classifies paths, nothing more

```go
type Strand interface {
    Name() string                 // "terraform"
    Includes(rel string) bool     // slash-separated path relative to the project root
}

// Optional: strands that report more than their files.
type DirReporter interface {
    ReportDirs() bool             // terraform: list directories holding its files
}
```

Survey walks each project once and asks every selected strand about each
file. Strands never open files, so a strand cannot read personal settings
by accident. The agents strand's exclusions (`.local.` files, Aider
history, agent cache folders) live in `Includes`, so those files are never
even hashed.

The agents strand covers many vendors, so its rules are data rather than
code: one table of root folders, root files, anywhere-file names and
Copilot globs in `internal/strand/agents`. Supporting a new agent means
adding a row and a test case. The Copilot files live under `.github/`
but belong to the agents strand. The github strand's rules match only
workflows, actions, Dependabot, PR and issue templates and CODEOWNERS,
so the two never claim the same file.

The registry is a function returning a fresh, name-sorted slice
(`strand.All()`), not a package variable. That keeps the "no global mutable state" rule.
CLI flags map to names, and an empty selection means `All()`.

*Alternative:* each strand walks the tree itself. That is simpler per
strand, but means N walks per project, and the skip rules would get
duplicated.

### Discovery

Discovery uses breadth-first search from each direct child of the survey
root, down to `max_depth` levels below that child. It uses `os.Lstat`, so
symlinks are never followed. Hidden directories and `ignore` matches are
skipped. A match is recorded, and the search does not descend into it.
It does carry on in sibling branches, so `clientA/p2/main` and
`clientA/p3/main` are both found. A direct child with no match becomes a
`skipped` entry.

If the survey root itself contains `.git`, it is the only project. With
`root_subpath` set, the root is also the only project when its own name
equals the subpath.

### Ignore patterns: a small in-house matcher

`internal/ignore` supports the gitignore subset users actually write:
blank lines and `#` comments, `!` negation (last match wins), a trailing
`/` for directories only, a leading or inner `/` to anchor to the survey
root, `*`, `?` and `[...]` per segment (`path.Match`), and `**` as any
number of segments. Patterns are matched against slash-separated paths
relative to the survey root.

*Alternatives:* go-git's `plumbing/format/gitignore` would pull in most of
go-git. `sabhiram/go-gitignore` is small but unmaintained. About 100
tested lines is cheaper than either.

### Git access

`gitx.Runner` wraps `exec.CommandContext("git", args...)`. It never uses a
shell, and every call has a 10s timeout and inherits the command's
context, so Ctrl-C stops it. Every call is:

```text
git --no-pager -c core.fsmonitor=false -c core.quotepath=off -C <project> <subcommand> ...
```

with `GIT_TERMINAL_PROMPT=0` and `GIT_OPTIONAL_LOCKS=0` in the
environment. The only subcommands are:

| Fact | Command |
|---|---|
| branch | `rev-parse --abbrev-ref HEAD` |
| head | `rev-parse --short HEAD` |
| origin | `remote get-url origin` |
| last commit per file | `log --no-renames --format=%x00%cs --name-only -z -- <paths…>` |

The `log` call runs once per project, with the strand files as pathspecs
(in chunks of 200 to stay under argument limits). The first date seen
for a path is its latest. Paths never seen are untracked, so their date
is empty. Committer date (`%cs`) is used because it is when the change
landed.

Disabling fsmonitor and the pager closes the two ways repo-level git
config could run a program for these subcommands. `log --name-only`
shows no diffs, so textconv and external diff drivers never trigger.

A missing `git` (`exec.ErrNotFound`) is detected once. Survey then runs
in no-git mode with one warning, per the spec.

GitHub `owner/repo` is parsed from `origin` for these forms:
`https://github.com/o/r(.git)`, `git@github.com:o/r(.git)` and
`ssh://git@github.com/o/r(.git)`. Anything else leaves it empty.

### Fingerprint

`sha256` over the file content streamed through a CRLF→LF filter,
shown as `sha256:` followed by the first 16 hex characters (64 bits). At
the scale of one person's repositories a collision is not a practical
concern, and the short form stays readable in YAML. The full hash is
kept internally, so a later change can show it if needed.

### Report model and rendering

The report is plain structs with `yaml` and `json` tags in
`internal/report`. Maps are keyed by project name, strand name and path.
Both `go.yaml.in/yaml/v3` and `encoding/json` sort map keys, which gives
the stable output the spec asks for. Lists (variants, projects, skipped)
are sorted explicitly. An absent strand is `null`. Dates are
`YYYY-MM-DD` strings, and `surveyed_at` is UTC RFC 3339.

Variants of a path in `by_strand` are ordered by their latest commit date,
newest first, then by fingerprint. Real variant numbers from history are
left to a later change.

```yaml
surveyed_at: 2026-12-23T10:00:00Z
root: /home/me/work
strands: [agents, github, make, terraform]
skipped:
  - path: notes
    reason: no "main" folder within 2 levels
by_project:
  fripouille:
    path: /home/me/work/fripouille/main
    github: gotofritz/fripouille
    branch: main
    head: a939817
    agents:
      last_commit: 2026-12-22
      files:
        .claude/skills/tdd/SKILL.md: { last_commit: 2026-12-22, fingerprint: "sha256:3f9a…" }
    github: …
    make: …
    terraform:
      last_commit: 2026-12-22
      dirs: [infra, infra/modules/repository]
      files:
        infra/main.tf: { last_commit: 2026-12-22, fingerprint: "sha256:9b01…" }
  griot:
    terraform:
      dirs: [terraform/github]
      …
by_strand:
  agents:
    projects:
      fripouille: { files: 14, last_commit: 2026-12-22 }
      miyagi:     { files: 12, last_commit: 2026-12-01 }
      timbuktu:   { files: 12, last_commit: 2026-11-20 }
    without: [griot]
    paths:
      .claude/skills/tdd/SKILL.md:
        - { fingerprint: "sha256:3f9a…", last_commit: 2026-12-22, projects: [fripouille] }
        - { fingerprint: "sha256:c210…", last_commit: 2026-12-01, projects: [miyagi, timbuktu] }
```

(The project key `github` and the strand key `github` share a level. To
avoid the clash, strands sit under a `strands:` key in each project entry
in the real model; the sample above is abbreviated.)

### Configuration loading

`config.Load(path string, explicit bool)` takes the resolved path and
whether it came from `--config`. It decodes with `KnownFields(true)` to
reject unknown keys, then validates ranges. The XDG lookup is a pure
function of an env-lookup func and the home directory, so tests can
cover it without touching the real environment.

### CLI

`survey` is a cobra command in `internal/cli`. It parses flags, loads the
config, calls `survey.Run(ctx, opts)` and passes the result to
`report.Write(w, rep, format)`. Warnings go to `cmd.ErrOrStderr()`, and
the report to `cmd.OutOrStdout()`. `--format` is validated before any
work starts.

### Testing

- Table-driven unit tests per package, on temporary directory trees.
- Git tests create real repositories with the `git` binary, using fixed
  `GIT_AUTHOR_DATE`/`GIT_COMMITTER_DATE`, so dates are deterministic.
  The no-git path is tested with an empty `PATH`.
- `internal/survey` has fixture trees modelled on real cases: the `tdd`
  skill identical in two projects and different in a third, and
  Terraform in `infra/` versus `terraform/github/` (the griot layout).
- A golden-file test pins the YAML and JSON output of one fixture tree.
- A read-only test snapshots every file's content, mode and mtime, plus
  every git ref, before and after a survey, and compares them. It
  includes a Makefile whose default target would create a file.

## Risks / Trade-offs

- [Repo-level git config could run programs] → only the four subcommands
  above, with fsmonitor and the pager off and no diffs. The read-only
  test covers it.
- [Large monorepos make `git log -- <paths>` slow] → one call per
  project, chunked pathspecs and a timeout. On timeout, dates for that
  project are left empty with a warning instead of failing the survey.
- [Hidden directories are skipped during discovery, so a repo under
  `.something/` is missed] → intended. It keeps survey out of caches and
  tool folders. Users can survey such a folder with `--root`.
- [Truncated fingerprints could in theory collide] → 64 bits is plenty
  here, and the full hash is kept internally.
- [The strand name may change] → it appears in spec names, package names
  and report keys. Renaming is mechanical while this change is a draft,
  and costly after it ships, so settle it during review.
- [The in-house ignore matcher differs from git in edge cases] → its
  supported subset is documented and tested. Anything else is matched
  literally.

## Open Questions

- Should a generic `--strand NAME` flag be added next to the four
  shortcut flags? This can be added later without changing anything here.
- Should a later change store survey snapshots, so "what changed since
  the last survey" works?
