# Design

## Context

Units are required targets, keyed `make/<languages>/<function>/<target>`,
and each version is one file in the store. The make strand reads text only
and never runs make. See `proposal.md` for why that falls short.

The layout was tried on a scratch copy of timbuktu. 15 targets moved to
`mk/go.mk`. `make -n` printed the same commands before and after for every
target except `help`, whose command lists the files it reads and so now
names `mk/go.mk` too.

## Goals / Non-Goals

**Goals:**

- A unit works in any repository that sets its variables.
- Replacing a unit never touches a line the repository owns.
- `status` needs no knowledge of make's semantics beyond today's parser.

**Non-Goals:**

- Checking that the `Makefile` really has the `include` line, or where:
  joining (#16) writes it.
- Checking that the variables an include needs are set.
- Templates inside includes: make variables do that job.

## Decisions

### Layout in a repository

```text
Makefile              settings, include lines, own targets
mk/common.mk          unit make/common: help, defaults every repository shares
mk/go.mk              unit make/go: targets and their variables
mk/go/                helper files of make/go
  check-coverage.sh
  install-golangci-lint.sh
mk/release.mk         not a unit: the repository's own
```

```make
BIN := tbuk

include mk/common.mk
include mk/go.mk

eval-ingest: ## Ingest this repo's docs
	./scripts/eval-ingest.sh
```

Settings go above the `include` lines so the include can give defaults with
`?=`, and own targets go below, so that a repository's own copy of a shared
target wins in make. That matches how `status` reports an override.

A shared `qa` has prerequisites and no recipe, so a repository extends it
with `qa: scenarios` in its own `Makefile`: make joins the prerequisites of
both lines. `status` treats a line without a recipe as an addition, not an
override, because the shared part still applies.

A unit's files are found from their paths alone, so there is no manifest to
keep in step. *Alternative:* list helper files in a comment inside the
include. Rejected: it can go stale, and a forgotten file would only show up
as a failure in another repository.

### Rules for what goes in an include

These go in `README.md`, as conventions for the author; frip does not check
them:

- It works with GNU make 3.81 and bash 3.2.
- It names no repository. What differs is a variable: `BIN`, with
  `CMD ?= ./cmd/$(BIN)`. The module path comes from `go.mod`.
- A required setting without a good default stops with `$(error ...)`.
  `BIN` must not default to the folder's name, which is `main` in a
  worktree layout.
- Helper scripts are called as `bash mk/go/x.sh`, so frip does not need to
  record file modes.
- Its own `.PHONY` line is in the include.

### Finding units

```go
// Unit is one piece of a strand that is versioned as a whole.
type Unit struct {
    Name  string   // "go"
    Main  string   // "mk/go.mk", relative to the component
    Files []string // Main and helper files, sorted
}

// Unitizer is a strand that has units.
type Unitizer interface {
    Units(files []string) []Unit        // files relative to the component
    UnitName(name string) bool          // can a unit have this name?
    Expected(languages []string, hasFiles bool) []string
}
```

`Requirer` stays for required targets, and `UnitKey` becomes
`<strand>/<name>`. Language names come from the caller, because `strand`
does not import `stack`. Helper files are not Makefiles, so `Includes`
stays as it is and `Units` gets the component's full file list.

### Store

`units/<key>/<N>` becomes a folder. `Store.Version` returns a map from
relative path to content, and `Store.Commit` already takes several files.
The fingerprint covers, in path order, each path and its normalised
content, joined unambiguously (path, NUL, content hash, newline).

*Alternative:* keep one file and put scripts inline in recipes. Rejected:
the two Go scripts are 30 to 50 lines, CI calls them directly, and they
would need every `$` doubled.

### Report shape

```yaml
timbuktu:
  strands:
    make:
      missing_includes: { .: [common] }
      components:
        .:
          files: { ... }
          includes:
            go: { unit: make/go, fingerprint: "sha256:...", version: { state: behind, synced: 1, latest: 2 } }
          targets:
            test: { file: mk/go.mk, kind: shared, fingerprint: "sha256:..." }
            lint: { file: Makefile, kind: required, fingerprint: "sha256:..." }
          overrides: { lint: go }
          missing: []
```

`missing_includes` sits on the strand, not the component, because a
component without any Makefile has no entry under `components`.

`by_strand` is unchanged: it still compares files and required targets per
group, which shows the differences that remain outside the includes.

### fripouille first

The change moves fripouille's own Makefile to the layout, so the first
adoption has a real source. `check-ci` becomes `qa` there, with no recipe of
its own (`qa: lint build test-cov`), so any repository can extend it.
`check` goes because `make fmt qa` covers it, and `coverage` goes because the
name means something else in the Python repositories: `test-cov` enforces the
minimum, `coverage-html` opens the report. The scripts move
from `scripts/` to `mk/go/`, and find the repository root from their new
place. CI job names stay, since the ruleset in `infra/` lists them.

## Risks / Trade-offs

- [A shared include defines a target a repository does not want] → it can
  define its own below the include. make prints a warning and `status`
  lists the override.
- [Two language includes in one Makefile define the same target] → not
  supported yet; issue #22. Repositories with one language per Makefile
  come first.
- [`check-ci` is mentioned outside Makefiles, and in luthor it is the name
  of a required check] → frip reports `qa` missing, and no more. Renaming the
  target and its mentions is part of issue #21.
- [A repository edits a shared include directly] → that is how
  improvements are made. `status` says `modified`, and `adopt` or a later
  update settles it.

## Migration Plan

Units of single targets exist only if `frip adopt make <target>` was run
since #11 was merged. Nothing converts them. To clean up, remove their keys
from `units` in the store's `hub.yml`, delete the folders under
`units/make/`, commit the store, and remove the matching `synced` entries
from `.fripouille.yml`. Until then, frip ignores them, and warns about the
`synced` ones.

After the merge: run `frip adopt make common` and `frip adopt make go` in
fripouille.
