# Design

## Context

`hub.Hub.IsIgnored(path)` matches a path against `ignored` (absolute or
`~/`, gitignore wildcards). Discover runs the scan with `Ignored:
h.Ignored`, asks through a `Prompter` on a terminal, and commits hub
changes with `store.Commit` and `commitMessage(before, after)`.

## Goals / Non-Goals

**Goals:**
- Undo a mistaken "ignore" from where the user stands, in one answer.

**Non-Goals:**
- A general `frip unignore` command or editing the list from elsewhere.

## Decisions

- **Match on the working folder, before the scan.** `scan.IgnoredBy(entries,
  path)` returns the first entry that matches the working folder (or a
  folder above it), with the same matcher the scan uses (`~/` expansion,
  wildcards); it lives in `scan` because `hub` and `ignore` are leaf
  packages that must not depend on each other. `hub.Unignore(entry)`
  removes it. The question comes
  before the scan, so a yes makes the scan find the repository at once.
- **The prompter gains `AskUnignore(path, entry, wildcard bool)`**, answered
  y/N (empty is no). The wording for a wildcard entry adds that other
  folders it matches will be found again too.
- **Commit with the rest.** The removal goes in the hub with this run's
  other changes, in one store commit; `commitMessage` gains
  `unignore <entry>`. The store's clean check already runs first on a
  terminal.
- **The folder must also be under the root to be found.** When it is not,
  frip still offers the removal and then notes that the folder is outside
  the root it looks in.

## Risks / Trade-offs

- A wildcard entry removed by a yes un-ignores more than the current
  repository. The question says so; the user can decline.
