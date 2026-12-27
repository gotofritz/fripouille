# Required targets that are not missing

## Why

`frip status` still names three missing targets, and none of them needs fixing in its repository:

- `help` in nutrisho's `server` and `extension` (#28). Both have it, from `include ../mk/common.mk`. frip looks for shared includes in the component's own folder only.
- `test` in gotofritz.github.io (#73), a blog with no tests. The repository has no way to say that this is on purpose.

An `issues` list that is never empty is one nobody reads.

## What Changes

- A component whose Makefile includes a shared include from a folder above it has that include's targets. They count as present, and its own version of one is an override, as with an include in its own folder.
- `not_needed` in `.fripouille.yml` accepts required targets too, such as `make/test`. `frip status` then does not report the target as missing, and `--verbose` lists it under `not_needed`.
- An entry of `not_needed` that is neither a unit nor a required target gets a warning that says so.

Points 2 and 3 of #28 (target-specific variables, and names such as `export-tsv`) already work, since #33.

Not part of this: frip writing such an entry itself. Unticking a repository in `frip setup --pr` still records units only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-make`: shared includes from a folder above.
- `status`: required targets that are not needed.
- `versions`: what `not_needed` accepts.

## Impact

- `internal/strand` (which shared includes a Makefile names, and which keys are required targets), `internal/status`, and the warning in `internal/scan`. User guide, glossary and AGENTS.md.
- After the release: a pull request in gotofritz.github.io that adds `make/test` to its `not_needed`. Until then an older frip would warn about the entry.
