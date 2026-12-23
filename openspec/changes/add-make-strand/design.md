# Design

## Context

Builds on `add-survey-command`, which provides config, discovery, the
read-only git runner, the report model (with an empty `strands` map per
project) and the CLI. See `proposal.md` for why, and `specs/` for the
behaviour. `AGENTS.md` rules apply: no global mutable state, no `init()`,
85% coverage per package.

## Goals / Non-Goals

**Goals:**

- One pass over each project's file tree, whatever the number of strands.
- Adding a strand later means one package plus one line in a registry,
  and nothing else changes.
- Strands never open files, so a strand can't read something it shouldn't
  by accident.

**Non-Goals:**

- Parsing contents (Makefile targets come in a later change).
- Numbering variants from git history.

## Decisions

### A strand classifies paths, nothing more

```go
package strand

type Strand interface {
    Name() string                 // "make"; also the CLI flag name
    Includes(rel string) bool     // slash-separated path relative to the project root
}

// Optional, for strands that report more than files (terraform: directories).
type DirReporter interface {
    ReportDirs() bool
}

func All() []Strand               // fresh, name-sorted slice on every call
```

`All()` builds its slice on each call, so there is no package-level
registry variable (`AGENTS.md`: no global mutable state). The CLI
registers one bool flag per strand from `All()`, which is why adding a
strand needs no CLI edit. An empty selection means `All()`.

*Alternative:* each strand walks the tree itself. That is simpler per
strand, but costs N walks per project and duplicates the skip rules.

### One walk per project

`internal/survey` walks each project with `filepath.WalkDir`. It skips
symlinks (`d.Type()&fs.ModeSymlink`), `.git`, any directory containing
`.git` other than the project root (nested repos), `survey.ignore`
matches (relative to the survey root, so patterns mean the same in
discovery and here), and the fixed dependency/cache list from the spec.
Every regular file is offered to each selected strand's `Includes`.
A file can belong to more than one strand. Each strand's rules decide.

### Fingerprint (`internal/fingerprint`)

`sha256` over the file content streamed through a CRLF→LF filter, shown
as `sha256:` plus the first 16 hex characters (64 bits). At the scale of
one person's repositories, collisions are not a practical concern, and
the short form stays readable. The full digest is kept in memory, so a
later change can expose it. Only strand files are hashed.

### Last commit dates (`internal/gitx`)

There is one new read-only query, run once per project:

```text
git log --no-renames --format=%x00%cs --name-only -z -- <paths…>
```

It runs with the same runner flags as the core change (no pager,
fsmonitor off). The strand files are the pathspecs, in chunks of 200 to
stay under argument limits. The first date seen for a path is its
latest. Paths never seen are untracked, so their date is empty.
Committer date (`%cs`) is used because it is when the change landed.
`--name-only` shows no diffs, so textconv and external diff drivers
never trigger. On timeout, that project's dates are left empty with a
warning.

### Report additions

```yaml
strands: [make]
by_project:
  api:
    path: …
    github: acme/api
    strands:
      make:
        last_commit: 2026-11-28
        files:
          Makefile: { last_commit: 2026-11-28, fingerprint: "sha256:3f9a0c1e7b22d410" }
by_strand:
  make:
    projects:
      api:    { files: 1, last_commit: 2026-11-28 }
      worker: { files: 1, last_commit: 2026-10-02 }
      web:    { files: 2, last_commit: 2026-12-01 }
    without: [docs]
    paths:
      Makefile:
        - { fingerprint: "sha256:3f9a…", last_commit: 2026-12-01, projects: [web] }
        - { fingerprint: "sha256:c210…", last_commit: 2026-11-28, projects: [api, worker] }
      mk/go.mk:
        - { fingerprint: "sha256:77de…", last_commit: 2026-12-01, projects: [web] }
```

An absent strand is `null` under `strands`. Variants of a path are
ordered by latest commit date (newest first), then by fingerprint.
Project lists are sorted by name.

### Testing

- `internal/strand/make`: table test over paths, covering every spec
  scenario.
- `internal/strand`: `All()` is sorted, and changing a returned slice
  does not affect the next call.
- `internal/fingerprint`: identical, different and CRLF-only inputs.
- `internal/gitx`: temp repos with fixed `GIT_COMMITTER_DATE`, an
  untracked file, and more than 200 paths to cover chunking.
- `internal/survey`: fixtures for diverging Makefiles across three
  projects, a dependency folder, a nested repo, no git, and the
  no-content check (a secret in a Makefile does not appear in output).
- The golden files from the core change are extended with strand data.

## Risks / Trade-offs

- [Large monorepos make the walk or `git log -- <paths>` slow] → skip
  lists, one log call per project, chunking and a timeout that degrades
  to empty dates.
- [Truncated fingerprints could in theory collide] → 64 bits is plenty
  here, and the full digest is kept.
- [Flags generated from strand names could clash with existing flags]
  → strand names are checked against the command's other flags in a test.
