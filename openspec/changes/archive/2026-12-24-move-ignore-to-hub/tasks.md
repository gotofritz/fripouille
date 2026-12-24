# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Goes in the same PR as `rename-survey-to-discover` (#10).

## 1. Config

- [x] 1.1 Reject `ignore` in the config with an error naming the file and the hub's `ignored` list; verify the Old ignore setting, Defaults and All settings given scenarios

## 2. Hub ignore list

- [x] 2.1 Build a matcher from the hub's `ignored` entries (`~/` expanded, anchored at `/`, wildcards) in `scan`, matching absolute slash paths; verify the Wildcard entry and Independent of the root scenarios and a Windows-style path case
- [x] 2.2 Use it in discover (no entering, not reported, not skipped) and in component detection, with and without git; verify the Ignored folder, Ignored repository and Ignored folder inside a project scenarios
- [x] 2.3 Keep hand-edited entries and save only on change; verify the Undo an ignore and Hand edit kept scenarios

## 3. Docs and integration

- [x] 3.1 Update `README.md` (no `ignore` in the config; the hub's `ignored` list, its forms and hand edits); verify it matches the code
- [x] 3.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review again.
