# Design

## Context

Builds on `add-survey-command`, `add-stack-detection` and
`rename-survey-to-discover`, which provide config, project discovery,
components with functions, `.fripouille.yml`, the read-only git runner,
the report model and the CLI. `frip status` reuses discovery and component
search, then keeps only instances. See `proposal.md` for why, and `specs/` for the
behaviour. `AGENTS.md` rules apply: no global mutable state, no `init()`,
85% coverage per package.

## Goals / Non-Goals

**Goals:**

- One pass over each project's file tree, whatever the number of strands.
- Adding a strand later means one package plus one line in a registry,
  and nothing else changes.
- Strands never open files themselves: the orchestrator reads a strand's
  own files and hands it their content, so a strand can't read something
  it shouldn't by accident.

**Non-Goals:**

- Checking or enforcing an include layout for Makefiles.
- Understanding make semantics: variables, includes and conditionals are
  not evaluated.
- Numbering variants from git history.

## Decisions

### A strand classifies paths, nothing more

```go
package strand

type Strand interface {
    Name() string                 // "make"; also the CLI flag name
    Includes(rel string) bool     // slash-separated path relative to the project root
}

// Optional, for strands whose files are made of independent parts.
type Itemizer interface {
    Items(content string) []Item
}
type Item struct{ Name string; Text []byte }

// Optional, for item strands with items every component must have.
type Requirer interface {
    Required(languages []string, function string) []string
}

func All() []Strand               // fresh, name-sorted slice on every call
```

Strands live in package `strand` itself (the make strand is
`internal/strand/make.go`): a subpackage named `make` would shadow the
builtin, and `All()` importing strand subpackages that import `strand`
would be a cycle. A strand that reports directories (terraform) adds its
own optional interface when it is built.

`All()` builds its slice on each call, so there is no package-level
registry variable (`AGENTS.md`: no global mutable state). The CLI
registers one bool flag per strand from `All()`, which is why adding a
strand needs no CLI edit. An empty selection means `All()`.

*Alternative:* each strand walks the tree itself. That is simpler per
strand, but costs N walks per project and duplicates the skip rules.

### One file list per instance

The status orchestrator reuses the file list from `add-stack-detection`:
`git ls-files --cached --others --exclude-standard`, or the fallback walk
without git. Every file in it is offered to each selected strand's
`Includes`. A file can belong to more than one strand; each strand's rules
decide. Hidden folders are dropped unless a strand asks for them (the
github and agents strands will need `.github/` and `.claude/`). Each kept
file is then assigned to the deepest component whose folder contains it
(`.` when none) and re-keyed relative to that folder.

### Make targets

The parser works line by line, with no make semantics:

```text
comment block   consecutive lines starting with "#", directly above a rule
rule line       ^([^\t#.%][^:=]*?)\s*:(?![=:]?=)   one or more names before ":"
recipe          following lines starting with a tab, or "\" continuations
```

`a b: deps` gives targets `a` and `b`, sharing the block. Lines inside
`define ... endef` and conditional directives (`ifeq`, `ifdef`, ...) are
kept as part of the surrounding block's text but never start a rule.
Variable assignments (`:=`, `::=`, `?=`, `+=`, `=`) are not rules.

A target's fingerprint covers its block text with line endings and
trailing whitespace normalised. The rule line is included, so a changed
prerequisite list is a different variant.

The required-targets table is a function returning rows, like the stack
tables:

```go
type Required struct {
    Target    string
    Languages []string // nil = any
    Functions []string // nil = any
}
```

A row matches a component when its languages list is nil or shares a
language with the component, and its functions list is nil or holds the
component's effective function. Adding a required target is one row plus
a test.

### Example: a Makefile with includes

Single-file Makefiles and include layouts are read the same way. For a go
cli component laid out like this:

```text
fripouille/
  Makefile
  mk/
    go.mk
    release.mk
```

```make
# Makefile
include mk/go.mk mk/release.mk

.PHONY: help seed-db

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/'

seed-db: ## Load fixtures (project-specific)
	go run ./scripts/seed
```

```make
# mk/go.mk
.PHONY: lint test qa install

lint: ## Run golangci-lint
	golangci-lint run ./...

test: ## Run the tests
	go test ./...

qa: lint test ## Everything CI runs

install: ## Install the binary
	go install ./cmd/frip
```

```make
# mk/release.mk
release: ## Tag a release
	git tag v$(VERSION)
```

the make strand lists three files and finds these targets:

```yaml
components:
  .:
    files:
      Makefile:       { last_commit: 2026-12-20, fingerprint: "sha256:aa11..." }
      mk/go.mk:       { last_commit: 2026-12-18, fingerprint: "sha256:bb22..." }
      mk/release.mk:  { last_commit: 2026-11-02, fingerprint: "sha256:cc33..." }
    targets:
      help:    { file: Makefile,      kind: required, fingerprint: "sha256:1a2b..." }
      install: { file: mk/go.mk,      kind: required, fingerprint: "sha256:3c4d..." }
      lint:    { file: mk/go.mk,      kind: required, fingerprint: "sha256:5e6f..." }
      qa:      { file: mk/go.mk,      kind: required, fingerprint: "sha256:7a8b..." }
      release: { file: mk/release.mk, kind: local,    fingerprint: "sha256:9c0d..." }
      seed-db: { file: Makefile,      kind: local,    fingerprint: "sha256:e1f2..." }
      test:    { file: mk/go.mk,      kind: required, fingerprint: "sha256:a3b4..." }
    missing: []
```

`.PHONY` lines and the `include` line are not targets. frip finds
`mk/go.mk` because it is a `*.mk` file of the component, not by following
the `include`. A target's fingerprint is the same whether it sits in the
root `Makefile` or in `mk/go.mk`, so a repo that moves `test` into an
include still compares equal to one that keeps it in the root file. The
`file` field says where each target lives, which is what issue #13 will
check.

### Fingerprint (`internal/fingerprint`)

`sha256` over the file content with CRLF turned into LF, shown
as `sha256:` plus the first 16 hex characters (64 bits). At the scale of
one person's repositories, collisions are not a practical concern, and
the short form stays readable. Only strand files are hashed, and they are
small, so content is read whole rather than streamed.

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

### Status report

```yaml
root: /home/me/work
status_at: 2026-12-24T09:00:00Z
strands: [make]
by_instance:
  nutrisho:
    path: /home/me/work/nutrisho
    github: gotofritz/nutrisho
    components:
      extension: { languages: [typescript], function: browser-extension }
    strands:
      make:
        last_commit: 2026-11-28
        components:
          extension:
            files:
              Makefile: { last_commit: 2026-10-02, fingerprint: "sha256:77de..." }
            targets:
              help: { file: Makefile, kind: required, fingerprint: "sha256:1a2b..." }
              test: { file: Makefile, kind: required, fingerprint: "sha256:9c0d..." }
              zip:  { file: Makefile, kind: local,    fingerprint: "sha256:5e6f..." }
            missing: [lint, qa]
by_strand:
  make:
    without: [docs]
    groups:
      typescript/browser-extension:
        files:
          Makefile:
            - { fingerprint: "sha256:77de...", last_commit: 2026-10-02, in: [nutrisho/extension] }
        targets:
          test:
            - { fingerprint: "sha256:9c0d...", last_commit: 2026-10-02, in: [anklipper/., nutrisho/extension] }
        missing:
          qa: [nutrisho/extension]
```

A component's function is its effective function (declared wins). Each
instance lists all its components, so one without strand files is still
visible.
Files under `.` when the root is not a component group under
`none/unknown`.
Groups sit under `groups`, so a group key can never clash with
`without`. Variants of a path or target are ordered by how many
components share them (most first, so the common version leads), then by
latest commit date (newest first), then by fingerprint; a target
variant's date is that of the file holding it; `in` lists are sorted. An absent strand is `null` under
`strands`.

### Testing

- `internal/strand` (make strand): table test over paths, covering every spec
  scenario; parser table tests (single and multiple names, recipes,
  comments, `##` help, `.PHONY`, pattern rules, assignments, `define`
  blocks, conditionals, CRLF); required-targets matching.
- `internal/strand`: `All()` is sorted, and changing a returned slice
  does not affect the next call.
- `internal/fingerprint`: identical, different and CRLF-only inputs.
- `internal/gitx`: temp repos with fixed `GIT_COMMITTER_DATE`, an
  untracked file, and more than 200 paths to cover chunking.
- status orchestrator: fixtures for diverging Makefiles across three
  instances, the browser-extension / spa split, a dependency folder, a
  nested repo, a new (non-instance) repo left out, no git, and the
  no-content check (a secret in a Makefile does not appear in output).
- New YAML and JSON golden files for the status report.

## Risks / Trade-offs

- [Large monorepos make the walk or `git log -- <paths>` slow] → skip
  lists, one log call per project, chunking and a timeout that degrades
  to empty dates.
- [Truncated fingerprints could in theory collide] → 64 bits is plenty
  here, and the full digest is kept.
- [A hand-rolled Makefile parser misreads unusual files] → it only
  needs rule names and block boundaries; anything it cannot place stays
  in the surrounding block, so the worst case is a noisier variant, and
  frip never writes Makefiles in this change.
- [Flags generated from strand names could clash with existing flags]
  → strand names are checked against the command's other flags in a test.
