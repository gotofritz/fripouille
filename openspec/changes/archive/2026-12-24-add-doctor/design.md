# Design

## Context

`internal/cli/setup.go` already finds everything doctor reports:
`configPath()`, `config.Load`, `storeDir` and `store.Open`, then the hub's
`Root`. `strand.All()` lists the strands. `init.go` has `tidy()`, which
writes paths under home as `~/…`.

## Goals / Non-Goals

**Goals:**
- Show the folders frip uses, without writing anything.
- Work, and say what is wrong, when there is no store or the config is bad.

**Non-Goals:**
- Checking repositories, instances or unit versions.
- Machine-readable output (`--json`).

## Decisions

- **Plain aligned lines**, one per item:

  ```text
  config:  none (defaults)
  store:   ~/.local/share/fripouille
  root:    ~/work
  strands: make
  ```

  With no store: `store:   no store at ~/.local/share/fripouille: run frip init`
  and `root:    unknown (no store)`.
- **The config line is included** because the store folder depends on it:
  without it a moved store looks like a bug.
- **Non-zero exit when something is wrong** (no store, unreadable config,
  unreadable hub). Every line still prints; a failing item says why on its
  own line instead of stopping the command.
- **A config with the old `root:` line** is reported on the config line
  (with the `frip init` hint) and its other settings are still used to find
  the store, as `config.Load` already allows.

## Risks / Trade-offs

- Exiting non-zero for "no store" makes `frip doctor` fail on a fresh
  machine. That is the point of a doctor, but it means it cannot be used as
  a plain "where is everything" query in `set -e` scripts before `init`.
