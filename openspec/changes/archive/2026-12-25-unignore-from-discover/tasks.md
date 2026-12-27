# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill).

## 1. Hub

- [x] 1.1 Add `IgnoredBy(path)` (in `scan`) (the matching entry, for the path or a folder above it) and `Unignore(entry)`; verify exact, parent-folder and wildcard matches

## 2. Discover

- [x] 2.1 Before the scan, name a matching entry on standard error; on a terminal ask `AskUnignore`, remove the entry on yes and commit it with the run (`unignore <entry>` in the message); verify the Ignored by mistake, Keep ignoring and Wildcard entry scenarios with a scripted prompter
- [x] 2.2 Without a terminal, only say so with a hint; verify the Without a terminal scenario

## 3. Docs and integration

- [x] 3.1 Add a line to the README's Discover section
- [x] 3.2 Run `make qa`, then archive the change
