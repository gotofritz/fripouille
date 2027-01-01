## Why

When `frip update` adds a shared rule, it never touches an `AGENTS.md` that is there. It asks the user to add the import line on the branch before merging. On 1 January 2027 that step was missed in all five repositories that got new rules: in four, agents do not read the rules, and in nutrisho a test failed on the missing line. The line is always the same, and frip knows where it goes.

## What Changes

- `frip update` adds the import line of each rule it adds to the repository's `AGENTS.md`, below the imports that are there. It changes no other line.
- Such a pull request no longer waits for the user: when nothing else is left to do, it merges by itself once the checks pass. Its description names the lines.
- An `AGENTS.md` that imports no shared rule yet, or that is a link, is left alone as today: frip prints the lines, and the pull request stays open.

Not part of this:

- `.claude/settings.json`, a `Makefile` and the tools' own files stay with the user. A hook has to be merged into JSON, and an `include` often means taking targets out.
- Imports that are missing for rules a repository already has. `frip status` names them, as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-agents`: a missing import is added to an `AGENTS.md` that already imports shared rules
- `update`: the one exception to never changing a file of the repository's own, and it does not keep a pull request open

## Impact

- `internal/strand` gets a pure function that puts imports in a text, and `internal/add` uses it where it now leaves the lines to the user.
- `frip provision` and `frip new` share that code, and do not change: the first adds no rules, and the second writes a new `AGENTS.md`.
- The user guide and `AGENTS.md`, which say that frip never edits an `AGENTS.md`.
- No shared file changes, so nothing has to be adopted.
