# Open the pull requests that register repositories

## Why

`frip discover` writes a new `.fripouille.yml` in each repository it registers and leaves it uncommitted. The user makes a branch, commits, pushes, opens a pull request and merges it in every one. `frip update`, `frip setup` and `frip adopt` do all of that with `--pr` (#70).

## What Changes

- `frip discover --pr` opens a pull request with `.fripouille.yml` in each new repository you answer "create" for, instead of writing the file in the folder. `frip discover --create --pr` does it for every new repository, without a terminal.
- The components in the file are the ones on GitHub's default branch. Nothing changes in the local copy, so uncommitted changes there do not matter.
- The pull request stays open for the user to look at, because the functions in it are guesses. Its description names the ones frip could not work out.
- Until the file is in the folder, frip calls the repository `waiting`, does not ask about it again, and says which pull request to merge and then to pull. The hub remembers the address.
- `frip update --pr`, `setup --pr` and `adopt --pr` count such a pull request as one of frip's.
- Without `--pr`, `frip discover` does what it does today, and stays offline.

## Open to change

These choices are for the reviewer to confirm or change. The design has the alternatives.

1. The pull request always stays open, even when frip worked out every function.
2. The file is not written in the folder too, so the repository waits until the user pulls.
3. The repository goes in the hub at once, marked with its pull request.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `discover`: `--pr`, the `waiting` status, and what is pushed and opened.
- `hub`: an instance can hold the address of the pull request it waits for.
- `update`, `setup`, `adopt`: they also wait for an open pull request from `frip discover`.

## Impact

- `internal/cli/discover.go` and `register.go`, `internal/scan`, `internal/instance`, `internal/hub`, and the branch prefixes in `internal/pulls`.
- `frip discover --pr` uses the network and `gh`.
- No new kind of write: the same new branch and pull request as the other commands.
