# Open the update's pull requests

## Why

After a new unit version, `frip update` makes a branch in every repository, but the rest is by hand: pull `main` in each one first, then push each branch and open each pull request. With 14 repositories that is most of the work (#15).

## What Changes

- `frip update --pr` pushes each update and opens its pull request on GitHub, after asking once for all of them.
- With `--pr`, the update starts from the default branch as it is on GitHub now, so nothing has to be pulled first. Your own `main`, your checked-out branch and your files are not changed, whatever state they are in, and no local branch is made.
- A repository that already has an open update pull request from frip is skipped, with a link to it.
- Without `--pr`, `frip update` does what it does today, offline.

Merging stays with the user, because merging `github/settings` changes live settings (#51). `frip setup` still only makes a branch (#52).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `update`: The new `--pr` flag: where the update starts from, what is asked, what is pushed and opened, and what happens when a repository fails.

## Impact

- `internal/update`, `internal/cli/update.go`, and one new fixed write each in `gitx.Writer` (push a new branch) and `ghx.Writer` (open a pull request).
- frip pushes for the first time. `AGENTS.md`, `README.md` and the user guide say that it never does, and change with this.
- Needs `gh` signed in, and git able to push to the repositories, as when pushing by hand.
