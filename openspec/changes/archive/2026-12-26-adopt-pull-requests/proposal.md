# Open the pull request that records an adopted version

## Why

`frip adopt` saves a new version in the store and leaves its line in `.fripouille.yml` uncommitted. The user makes a branch, commits, pushes, opens a pull request and merges it, each time for that one file: fripouille #63 and #68, anklipper #35 and miyagi #27, all on one day. `frip update --pr` and `frip setup --pr` already do this for their own changes (#69).

## What Changes

- `frip adopt make go --pr` adopts the unit as it is on the default branch on GitHub, and opens a pull request that records the version in `.fripouille.yml`. It changes nothing in the local copy, and the pull request merges by itself when its required checks pass.
- It asks once, after showing what is new in the unit. `--yes` skips the question.
- It stops, changing nothing, when the local copy of the unit differs from the default branch's, so that an edit that was never pushed is not left out without a word.
- `frip adopt make/go github/audit-go` adopts several units at once, with or without `--pr`: one commit in the store, and one pull request. The names are the ones in `.fripouille.yml`. `frip adopt make go` still works.
- `frip update --pr` and `frip setup --pr` wait for an open adopt pull request, as they do for each other's.
- Without `--pr`, adopting one unit does what it does today.

`frip discover --create --pr` is a change of its own (#70).

## Open to change

Three choices were made to get this written, and are for the reviewer to confirm or change:

1. The content comes from the default branch on GitHub, not from the local commit.
2. A local copy that differs stops the command, instead of giving a warning.
3. Several units are named as `make/go github/audit-go`.

The design has the alternatives.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `adopt`: several units in one run, and `--pr`: where the content comes from, what is asked, and what is opened.
- `update`: `frip update --pr` also skips a repository with an open adopt pull request.
- `setup`: `frip setup --pr` does the same.

## Impact

- `internal/adopt`, `internal/cli/adopt.go`, and the branch prefixes in `internal/pulls`.
- `frip adopt --pr` uses the network. `frip adopt` without it stays offline.
- No new kind of write: the same new branch, pull request and merge as `frip update --pr`.
