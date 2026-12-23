# Proposal

## Why

`frip status` shows variants by fingerprint, but nothing says which variant
is canonical or how far each repository is from it. The v4 design
(`fripouille_spec_v4.md`, §4, §5, §7) prioritises canonical version
numbers, kept in the one hub, and a way for a repository to send an
improvement back: `frip adopt`. This is also what later updates need as a
merge base.

## What Changes

- A **unit** is one syncable file, keyed `<strand>/<function>/<path>`
  (path relative to its component), so units compare like with like.
- The hub gains **`units`**: numbered versions per unit, each a pointer to
  the instance, commit and path that introduced it, plus its fingerprint.
  Content stays in git history; the hub stores no file content.
- `.fripouille.yml` gains **`synced`**: per unit, the version the
  repository last received or adopted, its path and its mode (`managed`,
  `seeded`, `local`).
- New command **`frip adopt <file>`**, run inside an instance: the file's
  committed content becomes the unit's next version. The hub stays
  **linear**: adopt is refused unless the repository is synced to the
  latest version (like git refusing a non-fast-forward push).
- `frip status` reports each strand file's unit key and version state:
  `current`, `behind`, `modified`, `unsynced` or `untracked`.

### Decisions

1. Plain integers per unit, assigned by the hub. Semver would need a
   minor/major judgment, which belongs to the later model phase.
2. Nothing is numbered automatically: the first version of a unit is an
   explicit `adopt`.
3. Modes are recorded now but only `managed` changes behaviour, in
   `add-update`.

## Capabilities

### New Capabilities

- `versions`: unit identity, canonical versions in the hub, and synced
  provenance in `.fripouille.yml`.
- `adopt`: the `frip adopt` command and its rules.

### Modified Capabilities

- `status`: version state per strand file.

## Impact

- `internal/hub` gains `units`; `internal/instance` gains `synced` read
  and write; status computes version states; new `adopt` command in
  `internal/cli`. `gitx` gains read-only queries for "is this file clean
  and committed" and the head commit (already there).
- No new dependencies.
- Applied after `add-make-strand`.
