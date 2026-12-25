# Proposal

## Why

With canonical unit versions (`add-unit-versions`), frip can say a
repository is behind but cannot bring it forward. The v4 design
(`fripouille_spec_v4.md`, §6, §7, §11) defines `frip update`: hub to
repositories, 3-way merges so local edits survive, changes on a new branch
or worktree, scope taken from where it runs. It is the first command that
writes to repositories' git history, so its safety rules are part of the
spec.

## What Changes

- New command **`frip update`**. Inside an instance it updates that one;
  anywhere else, every instance under the root (`--here` / `--all` to
  force). It always prints the scope first.
- Updates every **`managed`** unit whose synced version is behind the
  latest; `seeded` and `local` units are left alone.
- **3-way merge of a unit**: a unit is a shared include with its helper
  files (`add-make-includes`), so each file of the unit is merged from the
  synced version (base) to the latest (theirs) over the component's
  committed file (ours). Helper files the latest version adds or removes
  are added or removed. The repository's own Makefile, its other `.mk`
  files and helper files no version has are never touched. A unit applies
  as a whole or not at all: any conflict, including a removed file the
  repository edited, is reported and the unit is left unchanged, never
  forced. A component whose include file is gone is skipped with a warning.
- Changes, including the bumped `synced` versions, are committed to a
  **new branch** `frip/update-<date>-<n>` from head, without touching the
  checked-out branch, index or files. With `root_subpath`, a **worktree**
  for the branch is added next to the instance's folder.
- **Review first**: on a terminal, a diff per instance and a prompt;
  without a terminal, the plan only, unless `--yes`.
- Base and latest content come from the **store**
  (`add-unit-versions`, as folders since `add-make-includes`). Source repositories that have moved or been
  deleted do not matter, and a damaged store entry skips that unit with a
  warning.
- Never pushes; no network.

### Decisions

1. Units not yet in an instance's `synced` are not added by update in this
   change (copier's "new files" behaviour is issue #16). This is also how a
   repository whose include differs will join a unit: `adopt` refuses it
   today ("update to the latest version first").
2. Conflicts skip the unit rather than writing conflict markers: the
   branch always holds files that are valid as committed.
3. `git` does the merging and committing (`git merge-file`, plumbing
   commands), not a Go library: no new dependency, and git's merge is what
   the user would get by hand.

## Capabilities

### New Capabilities

- `update`: the `frip update` command: scope, which units, 3-way merge,
  branch and worktree output, review, and reading versions from the store.

### Modified Capabilities

(none)

## Impact

- `internal/gitx` gains a separate **writer** with a fixed allow-list of
  subcommands (`hash-object -w`, `read-tree`, `update-index`,
  `write-tree`, `commit-tree`, `update-ref`, `worktree add`,
  `merge-file`). The existing runner stays read-only. `AGENTS.md`
  Architecture changes: frip is no longer git-read-only, and the rules for
  the writer are stated there.
- New update orchestrator and `update` command in `internal/cli`.
- No new dependencies.
- Applied after `add-unit-versions` and `add-make-includes`, both merged.
