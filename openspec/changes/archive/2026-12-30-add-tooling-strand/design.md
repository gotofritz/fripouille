# Design

## Context

frip versions whole files. A strand is a type in `internal/strand` and its units are rows in a table. Today a strand either belongs to components and has no wiring but a `Makefile` (make), or belongs to the whole repository and may have wiring (`Wirer`: agents). Tooling is the first that belongs to components and has wiring.

What the tools allow, tried with ruff 0.17.8 and golangci-lint 2.14.0:

| Tool | Can its file include another? |
|---|---|
| ruff | yes: `extend = "<file>"`. A repository's `ignore`, `extend-select` and `[lint.extend-per-file-ignores]` add to the shared ones; its `select` replaces the shared list |
| golangci-lint | no: `extends` is refused as an unknown property |

## Goals / Non-Goals

**Goals:** a linter rule is written once. What a repository does differently stays in a file that frip never writes to again.

**Non-Goals:** managing part of a file, or a table inside `pyproject.toml`. Judging whether a repository's exceptions are good ones.

## Decisions

### The strand is called `tooling`

`config` already means frip's own settings file. `quality` does not cover `.gitignore`, which comes next. The name ends up in every `.fripouille.yml`, so it should not change later.

### The shared ruff file lies beside `.ruff.toml`

Not in a folder such as `config/`: ruff reads the patterns in an extended file from that file's own folder. With the shared file in `config/`, `"tests/**"` no longer matched `tests/`, nor did `"**/tests/**"`.

The name does not start with a dot and is not one that ruff looks for, so ruff reads it only through `extend`.

### One ruff file, with every framework's rules

Tried on the source and tests of all six Python repositories: the `DJ`, `FAST` and `AIR` rules find something only in music-tools, which uses FastAPI. A file for each framework would add units and a way to combine them, for nothing.

Two things stay out of the shared file:

- `target-version`. Without it ruff takes the lowest Python in `requires-python`, also through `extend`, so yarkie keeps 3.13.
- exceptions that name a repository's own paths or habits, such as `T201` for a command line's module.

### `.golangci.yml` is the same everywhere

It cannot include, and only three repositories use it. Sharing a file that each may edit would show it as `modified` for ever, and `adopt` would send one repository's exceptions to the others. An exception goes in the code, as `//nolint` with a reason. If a repository ever needs more, that is the moment to look at a marked block, which `.gitignore` brings anyway.

The first version has the standard set, `gofmt`, and podcast-creator's `noctx`, which is off in tests. podcast-creator's `godot` goes: it only checks that a comment ends with a full stop.

| | New findings |
|---|---|
| fripouille | none (24 in tests, which it leaves out) |
| podcast-creator | none |
| timbuktu | 26, 14 of them in the one-off programs in `scripts/` |

Alternative: the standard set only. Nothing to fix in timbuktu, but podcast-creator loses a check that finds calls which cannot be cancelled.

### Wiring in a component

`status` and `setup` ask a `Wirer` about component `.` only, and `setup` takes every strand that belongs to components to be make. Both change to go by component, with paths in the report from the instance's top folder.

A new `.ruff.toml` would silently win over `[tool.ruff]` in `pyproject.toml`. So the ruff wiring also reads `pyproject.toml`, and there is no starter when the table is there. frip looks for the text, as in `AGENTS.md`, and does not interpret the file.

### A file that is there and not recorded

`setup` leaves such an include alone for make, and replaces it for github. Tooling follows github: `.golangci.yml` has a name that the tool decides, so every Go repository has one already, and could never join otherwise. The pull request shows what changes, and stays open.

### Other tools' formatters

A shared file that a repository's own hook rewrites shows as `modified`. The TOML files pass through `toml-sort` in most Python repositories. One formatted by it passes the check with the settings of miyagi, crm-jobs and copier-python-template. The first version is formatted that way.

## Risks / Trade-offs

- [A repository writes `select` in its `.ruff.toml` and drops the shared list without noticing] → the user guide says to use `extend-select`. frip does not check it, because yarkie and music-tools need it at first.
- [A new version of `tooling/ruff` finds problems in a repository] → its pull request fails its checks and stays open.
- [ruff's versions differ, 0.15 to 0.17, and an older one may not know a rule] → its checks fail on the pull request. Update ruff there first.
- [podcast-creator pins golangci-lint 2.5.0 and the others 2.12.2] → move it to the same version in its pull request, and take the line about `godot` out of its `AGENTS.md`.

## Migration Plan

1. Merge this. Then `frip adopt tooling golangci-lint --pr` in fripouille.
2. In miyagi, split `.ruff.toml` into the shared file and its own, and `frip adopt tooling ruff --pr`.
3. `frip setup tooling --pr` in the others, one at a time. In each pull request, add the `extend` line and take out of `.ruff.toml` what the shared file now says.

With miyagi's rules and the framework ones as the shared file, and each repository's exceptions kept:

| | Findings |
|---|---|
| miyagi, nutrisho | none |
| crm-jobs | 7 |
| yarkie | 240 |
| music-tools | 1,798, of which 1,094 are missing docstrings |

yarkie and music-tools start with a `select` of their own, as now, and take on rules in later pull requests. copier-python-template was tried with the shared rules alone, and has none.

To undo it in one repository: delete the shared file, restore `.ruff.toml`, and declare the unit under `not_needed`.
