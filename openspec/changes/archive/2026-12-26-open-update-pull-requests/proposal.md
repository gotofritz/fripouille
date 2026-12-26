# Open and merge the update's pull requests

## Why

After a new unit version, `frip update` makes a branch in every repository, but the rest is by hand: pull `main` in each one first, then push each branch, open each pull request and merge it. With 14 repositories that is most of the work (#15, #51).

## What Changes

- `frip update --pr` pushes each update and opens its pull request on GitHub, after asking once for all of them.
- With `--pr`, the update starts from the default branch as it is on GitHub now, so nothing has to be pulled first. Your own `main`, your checked-out branch and your files are not changed, whatever state they are in, and no local branch is made.
- A repository that already has an open update pull request from frip is skipped, with a link to it.
- Each pull request is set to merge by itself when the checks its repository requires pass. Without required checks it stays open.
- An update of `github/settings` is the exception, because merging it changes live settings and the Terraform plan is not a required check. frip waits for the plan, and sets the pull request to merge only when the plan says there are no changes. Otherwise it stays open, with a link to the plan.
- Without `--pr`, `frip update` does what it does today, offline.

`frip setup` still only makes a branch (#52).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `update`: The new `--pr` flag: where the update starts from, what is asked, what is pushed and opened, what merges by itself, and what happens when a repository fails.

## Impact

- `internal/update`, `internal/cli/update.go`, and new fixed writes in `gitx.Writer` (push a new branch) and `ghx.Writer` (open a pull request, let it merge).
- frip pushes and merges for the first time. `AGENTS.md`, `README.md` and the user guide say that it never does, and change with this.
- Needs `gh` signed in, and git able to push to the repositories, as when pushing by hand.
