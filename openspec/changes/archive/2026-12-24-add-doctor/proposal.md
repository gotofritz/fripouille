# Proposal

## Why

frip keeps its hub in a store whose folder depends on the config,
`XDG_DATA_HOME` and the home folder, and nothing in the app shows which
folder it chose, or which root it will use. A user who wants to look at the
store, or wonders why `discover` looks where it does, has no way to ask.

## What Changes

- New command **`frip doctor`**, read-only. It prints:
  - `config`: the config file's path, or that there is none and defaults apply
  - `store`: the store folder, or that there is no store there and to run
    `frip init`
  - `root`: the root recorded in the store's hub
  - `strands`: the strands this build of frip supports, by name
- Paths under the home folder are shown as `~/…`, as `frip init` writes them.
- `doctor` runs without a store, like `init`, `version` and `help`. With no
  store, or a config it cannot read, it still prints every line it can and
  exits with a non-zero status, so a script can tell.

## Capabilities

### New Capabilities

- `doctor`: the `frip doctor` command, which reports where frip's config,
  store and root are and which strands it supports.

### Modified Capabilities

- `init`: the Store required requirement exempts `doctor`, which must run
  before the store exists.

## Impact

- `internal/cli`: a new `doctor.go` and its test; `needsStore` exempts
  `doctor`.
- README: a short Doctor section. No new package or dependency.
