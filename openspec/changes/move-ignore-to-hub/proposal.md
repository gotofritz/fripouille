# Proposal

## Why

There are two ignore lists today. The config has `ignore` patterns written
by hand, relative to the root. The hub has the `ignored` list that
`frip discover` adds to when the user answers "ignore". The user expects
one list, kept in one place, that they can also edit to undo a decision.
Two lists with different forms, in two files, make "why is this repo not
showing up?" hard to answer.

## What Changes

- **One list:** the hub's `ignored`. It holds the paths frip leaves out,
  both added by "ignore" in `frip discover` and written by hand.
- **BREAKING** `ignore` is removed from the config. A config that still
  has it fails, and the error says to move its entries into the hub's
  `ignored` list.
- Entries are absolute paths or `~/` paths, and may use gitignore-style
  wildcards (`*`, `**`). They are matched against folders' absolute paths,
  so they stay right whichever `--root` is used. A folder that matches is
  ignored, along with everything under it.
- The list applies wherever `ignore` did: discover does not enter matching
  folders and does not report matching projects, and component detection
  leaves out matching files.
- **The hub can be edited by hand.** frip keeps whatever the user writes in
  `ignored` (and the rest of the hub), and checks it strictly as today. It
  rewrites the file, sorted, only when it has something to add, and
  comments are not kept when it does.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `config`: no `ignore` setting.
- `hub`: `ignored` holds path patterns, and hand edits are allowed.
- `discover`: folders and projects are left out by the hub's `ignored`
  list.
- `stack`: files are left out by the hub's `ignored` list.

## Impact

- `internal/config`: `ignore` becomes a rejected key, with a hint.
- `internal/scan` builds the matcher from the hub's raw `ignored`
  entries. `hub` does not import `ignore`, so leaf packages still do not
  depend on each other.
- `internal/scan` and `internal/discover`: match absolute paths instead of
  paths relative to the root.
- `README.md`: the ignore list moves from the config section to the hub.
- No new dependencies. This change goes in the same PR as
  `rename-survey-to-discover` (#10), which is not merged yet. The config's
  `ignore` did ship in #3, so the error for an old config says exactly what
  to do.
