# Pull a copy that has extra files

## Why

`frip status --pull` refuses copies that `git pull` updates without a word. On the first real run it left several alone:

- those with an untracked file, which a pull does not touch
- `luthor`, where an ignored `infra/.terraform.lock.hcl` was in the way of the same file, now tracked on GitHub

## What Changes

- An untracked file no longer stops `--pull`. When a new commit adds a file of the same name, git refuses, and frip says so, as today.
- An ignored file no longer stops it either. When a new commit adds a file of the same name, that one replaces it, as with `git pull`.
- Changed or staged tracked files, another branch, and commits that GitHub does not have still stop it.

## Open to change

1. **The old content of a replaced ignored file is gone**, without a warning. This is what `git pull` does. It matters when someone commits, say, a `.env` where you have your own.
2. **Changed tracked files still stop the pull**, although `git pull` goes on when the new commits do not touch those files.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `status`: which copies `--pull` leaves alone.

## Impact

- `internal/refresh` and `internal/gitx` (the puller, and a check that looks at tracked files only).
- `frip discover` still counts untracked files as uncommitted changes.
