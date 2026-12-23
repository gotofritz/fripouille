# Proposal

## Why

`add-survey-command` finds the user's projects, but doesn't yet look
inside them. This change adds **strands**, standalone parts of `frip`
that each know one kind of configuration, starting with Makefiles. It
also adds what every strand shares: file fingerprints, last commit
dates, and a `by_strand` view that shows which projects share a file
and which have drifted.

Makefiles go first because they were the original motivation, and they
are the simplest strand to test the framework with.

## What Changes

- New strand framework. Each strand classifies files by path, and survey
  walks each project once for all selected strands.
- `frip survey` reports, for each project and strand, the strand's files
  with each file's last commit date and content fingerprint, plus the
  strand's latest commit date.
- New `by_strand` section. For each strand it shows file count and latest
  date per project, projects without the strand, and each file path
  grouped into variants by fingerprint.
- Strand flags: each strand adds a flag. With no strand flag, every strand
  runs. This change adds `--make`.
- The make strand: `Makefile`, `makefile`, `GNUmakefile` and `*.mk`, read
  as bytes and never run.

### Decisions

Recommended defaults, still open to review:

1. **Versioning** here means a file fingerprint plus last commit date.
   Units inside files (targets), declared versions and variant numbers
   from history are later changes.
2. **Survey states facts, not judgments.** "This file assumes Python
   but the repo is Go" is a later change.

## Capabilities

### New Capabilities

- `strand-make`: which files belong to the make strand, its flag, and the
  guarantee that Makefiles are only read.

### Modified Capabilities

- `survey`: adds strand selection, strand files with dates and
  fingerprints, the files survey skips inside projects, the `by_strand`
  report, and a no-file-content guarantee. (The `survey` spec is created by
  `add-survey-command`, which must be archived first.)

## Impact

- New packages `internal/strand` (interface, registry),
  `internal/strand/make`, and `internal/fingerprint`. `internal/gitx`
  gains a read-only `log` query, and `internal/report` and
  `internal/survey` gain strand data. `AGENTS.md` Architecture is updated.
- No new dependencies.
- Depends on `add-survey-command`.
