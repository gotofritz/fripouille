# Set up tooling in every component

## Why

`frip setup tooling --pr`, run outside a repository, says `nothing to add` for `yarkie` and `nutrisho`, while `frip status` says that `yarkie`'s `tools` lacks `ruff` and that `nutrisho`'s `server` and `extension` lack four units. Both are right: status looks at every component, and setup at the top folder only. The user has to know that, go into each folder and run it again, one pull request at a time.

## What Changes

- **`frip setup tooling` covers every component of a repository**, in one branch or one pull request. Outside a repository, or with `--all`, it does so for every repository, as it does today for the top folders.
- **What setup offers is what status lists.** After the pull requests are merged, `frip status --tooling` has no missing unit, and `nothing to add` means just that.
- The list, the question and the pull request name the component of each unit, when it is not the top folder:

  ```text
  Which repositories? [x] gets the units, [ ] is recorded as not needing them.
    [x]  1  me/yarkie    adds tooling/ruff in tools
    [x]  2  me/nutrisho  adds tooling/ruff in server, and tooling/browser-extension, tooling/eslint and tooling/typescript in extension
            me/miyagi: nothing to add
  ```

- An unticked repository has each unit recorded as not needed under the component that lacks it.
- **BREAKING**: run inside a component's folder, it no longer stops at that component. `--component server` does one, and `--component .` the top folder.

Not part of this: `frip setup make`. It works on one component, refuses `--all` and says so, and a first `Makefile` in every folder needs a look at each.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `setup`: which components `frip setup tooling` works on, the branch's name, and what is shown and recorded.

## Impact

- `internal/setup`: the planner makes the files for several components in one commit.
- The help of `frip setup`, the user guide, and the Architecture section.
- Nothing changes for the other strands, for `frip update` or `frip adopt`, or in the store.
