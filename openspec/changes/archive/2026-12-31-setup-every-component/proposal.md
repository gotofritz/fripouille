# Set up make and tooling in every component

## Why

`frip setup tooling --pr`, run outside a repository, says `nothing to add` for `yarkie` and `nutrisho`, while `frip status` says that `yarkie`'s `tools` lacks `ruff` and that `nutrisho`'s `server` and `extension` lack four units. Both are right: status looks at every component, and setup at the top folder only. The user has to know that, go into each folder and run it again, one pull request at a time. `frip setup make` is the same, and refuses to run outside a repository at all.

## What Changes

- **`frip setup make` and `frip setup tooling` cover every component of a repository**, in one branch or one pull request. Outside a repository, or with `--all`, they do so for every repository.
- **What setup offers is what status lists.** After the pull requests are merged, `frip status` has no missing unit of make or tooling, and `nothing to add` means just that.
- **A first `Makefile` in an inner folder uses what is above it**: `include ../mk/common.mk`, where the top folder has it.
- The list, the question and the pull request name the component of each unit, when it is not the top folder:

  ```text
  Which repositories? [x] gets the units, [ ] is recorded as not needing them.
    [x]  1  me/yarkie    adds tooling/ruff in tools
    [x]  2  me/nutrisho  adds tooling/ruff in server, and tooling/browser-extension, tooling/eslint and tooling/typescript in extension
            me/miyagi: nothing to add
  ```

- An unticked repository has each unit recorded as not needed under the component that lacks it.
- **BREAKING**: run inside a component's folder, they no longer stop at that component. `--component server` does one, and `--component .` the top folder.
- **BREAKING**: `frip setup make` starts a `Makefile` only where there is code that a shared include is for. In a repository without any, `--component .` starts one.

A pull request with a first `Makefile`, or with `include` lines for the user to add, stays open and says so, as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `setup`: which components `frip setup make` and `frip setup tooling` work on, the branch's name, and what is shown and recorded.

## Impact

- `internal/setup`: the planner makes the files for several components in one commit.
- The help of `frip setup`, the user guide, and the Architecture section.
- Nothing changes for the other strands, for `frip update` or `frip adopt`, or in the store.
