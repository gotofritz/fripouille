# Proposal

## Why

Answering "ignore" by mistake hides a repository from `frip discover` for
good: the only way back is editing `hub.yml` in the store by hand, which
also leaves the store with an uncommitted change that blocks frip's next
write. The user is usually standing in that repository when they notice.

## What Changes

- Run inside a folder that the hub's `ignored` list matches, `frip
  discover` says so first, naming the entry that matches.
- On a terminal it then asks whether to remove that entry. Yes removes it,
  commits the hub in the store, and discover carries on, so the repository
  is found and offered like any new one. No changes nothing.
- When the entry has wildcards, the question says that removing it also
  stops ignoring everything else it matches.
- Without a terminal it only says so on standard error, with the hint to
  run `frip discover` on a terminal there. Nothing is written.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `discover`: a new requirement, Ignored current folder.

## Impact

- `internal/cli/discover.go` and `register.go`: one more question on the
  prompter; the hub change is committed with the rest of the run.
- `internal/hub`: a way to find the entry matching a path and remove it.
- README: one line under Discover.
