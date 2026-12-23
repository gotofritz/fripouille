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
- **`by_strand`** compares like with like: per strand and per component
  function, each path's variants grouped by fingerprint, with the
  `instance/component` names in each.
- The **make strand**: `Makefile`, `makefile`, `GNUmakefile` and `*.mk`,
  read as bytes and never run.

### Decisions

1. Files belong to the nearest component above them (`.` when none) and
   are keyed relative to it, so `extension/wxt.mk` in nutrisho and
   `wxt.mk` in anklipper compare as the same path.
2. Variants are grouped per component function: a browser-extension's
   Makefile is not "drift" from a CLI's.
3. Versioning here is still fingerprint plus last commit date. Canonical
   unit versions are `add-unit-versions`.

## Capabilities

### New Capabilities

- `status`: the `frip status` command: scope, strand selection, strand
  files by component, fingerprints, the `by_strand` report and its
  read-only and no-content guarantees.
- `strand-make`: which files belong to the make strand, its flag, and the
  guarantee that Makefiles are only read.

### Modified Capabilities

(none)

## Impact

- New packages `internal/strand` (interface, registry),
  `internal/strand/make` and `internal/fingerprint`; `internal/gitx` gains
  a read-only `log` query; a new `status` orchestrator and report model;
  a `status` command in `internal/cli`. `AGENTS.md` and `README.md`
  updated.
- No new dependencies.
- Applied after `add-stack-detection` and `rename-survey-to-discover`.
