# Proposal

## Why

`frip discover` finds repositories and their components, but nothing yet
looks inside them to compare configuration. The v4 design
(`fripouille_spec_v4.md`, §6) gives that job to a new read-only command,
`frip status`, over the repositories frip knows. This change adds it with
the strand framework and the first strand, Makefiles, which were the
original motivation and are the simplest to test the framework with.

## What Changes

- New read-only command **`frip status`**. It looks only at instances
  (repos with `.fripouille.yml`), or at the current one when run inside it.
- New **strand framework**: each strand classifies files by path; status
  walks each instance once for all selected strands. Each strand adds a
  flag (`--make`); no flag means every strand.
- For each instance, strand and **component**, the report lists the
  strand's files (path relative to the component), each with its last
  commit date and a content fingerprint.
- **`by_strand`** compares like with like: per strand and per group of
  components with the same languages and function (`go/cli`,
  `typescript/browser-extension`), each path's variants grouped by
  fingerprint, with the `instance/component` names in each.
- The **make strand**: `Makefile`, `makefile`, `GNUmakefile` and `*.mk`,
  read as text and never run. A Makefile is usually one file made of
  independent sections, so the strand splits it into **targets**, and each
  target has its own fingerprint:
  - **required** targets come from a table in the code. Each row names a
    target plus the languages and functions it applies to (either may be
    `any`). The first rows are `help`, `qa`, `lint` and `test` everywhere,
    and `install` for go, rust and swift. Status reports the required
    targets a component is missing, and compares each required target
    within its language/function group.
  - **local** targets (no matching row) are listed per instance and never
    compared.
  - Targets are found the same way in single-file Makefiles and in `.mk`
    includes, so both layouts work.

### Decisions

1. Files belong to the nearest component above them (`.` when none) and
   are keyed relative to it, so `extension/wxt.mk` in nutrisho and
   `wxt.mk` in anklipper compare as the same path.
2. Variants are grouped per language and function: a browser extension's
   `test` is not "drift" from a CLI's, and a go cli's is not drift from a
   python cli's.
3. Versioning here is still fingerprint plus last commit date. Canonical
   unit versions are `add-unit-versions`.
4. Targets, not whole Makefiles, are what the make strand compares. Today
   every Makefile is a single file, and comparing whole files would show
   every repo as its own variant.
5. Checking or enforcing an include layout (contract targets in shared
   `mk/<language>.mk` files) is a later change: issue #13. Anything frip ever writes
   into a Makefile must work with GNU make 3.81 and bash 3.2, the versions
   that ship with macOS.

## Capabilities

### New Capabilities

- `status`: the `frip status` command: scope, strand selection, strand
  files by component, fingerprints, the `by_strand` report and its
  read-only and no-content guarantees.
- `strand-make`: which files belong to the make strand, its flag, the
  guarantee that Makefiles are only read, targets and their fingerprints,
  and the required-targets table.

### Modified Capabilities

(none)

## Impact

- New packages `internal/strand` (interface, the list of strands, and
  the make strand: file rules, target parser, required-targets table) and
  `internal/fingerprint`; `internal/gitx` gains a read-only `log` query;
  `scan` exposes each project's file list; a new `internal/status`
  orchestrator and report model;
  a `status` command in `internal/cli`. `AGENTS.md` and `README.md`
  updated.
- No new dependencies.
- Applied after `add-stack-detection` and `rename-survey-to-discover`.
