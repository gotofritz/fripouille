## Context

`internal/update` merges recorded units, always from a commit. `internal/setup` adds units and first files: its `filesPlanner` can plan one strand on top of files that are not committed yet (`before`), which #115 added. Setup reads the working folder when it has no `--pr`, and update does not.

## Goals / Non-Goals

**Goals:**
- One plan and one commit for each repository.
- No unit added, replaced or merged in another way than today.

**Non-Goals:**
- Making `--pr` the default.
- Provisioning several repositories at once: each needs a token that the user makes by hand.
- A way to only update or only add.
- An alias for `frip setup`: there is one user.

## Decisions

**Merge first, then add on top.** For each instance, `update` merges the recorded units, gives the result to `filesPlanner` as `before`, then works out Dependabot's block. An updated workflow can so call for another unit in the same run, and first files name every unit. The other order would have to merge files that are not committed.

**Everything is read from a commit**: the head commit, or GitHub's default branch with `--pr`. Setup's reading of the working folder goes. Uncommitted changes are reported as `frip update` does now, instead of refused.

**Checkboxes are for units to add, not for repositories.** An unticked row means "not needed", which is true of a unit in a repository. With updates in the same list, an unticked repository could also mean "not now", and frip could not tell. `frip new` already lists units this way, so `choose.go` keeps one form.

**No list when nothing is added.** Most runs only update, and stay as short as they are.

**`frip provision` keeps setup's steps.** They run in order, stop at a failure, and leave out what is done. They move to `internal/provision` with the HCP Terraform client; `update` never imports it. So an update cannot ask for a login or create anything outside the repository.

**One pull request, which stays open when any part of it needs the user.** Two would bring back the two merges.

## Risks / Trade-offs

- [A first file keeps urgent updates waiting in the same pull request] → frip says why it is open, and `frip update make --pr` does one part.
- [`frip update` does more than it did, and a habit could add unwanted units] → the list comes first on a terminal, without one nothing is written unless `--yes` is given, and every change is on a new branch.
- [`--yes` adds everything that is missing] → it is in the help, and `not_needed` is respected.
- [A move of much code breaks something] → setup's tests move with it, and change only in the command and branch names.

## Migration Plan

1. Merge #115, and merge or close the pull requests from `frip/setup-…` branches.
2. Build it here, and install it.
3. Adopt `agents/common`, then `frip update --pr` in the root.
