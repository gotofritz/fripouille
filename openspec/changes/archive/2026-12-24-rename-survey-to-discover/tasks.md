# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-stack-detection` is archived.

## 1. Rename

- [x] 1.1 Rename the `survey` command to `discover`, `internal/survey` to `internal/scan` and `surveyed_at` to `discovered_at`; verify every existing test passes under the new names and `frip survey` is an unknown command
- [x] 1.2 Remove `--config`; verify the config tests for location, defaults and invalid files pass and `--config` is an unknown flag

## 2. Hub (`internal/hub`)

- [x] 2.1 Load `hub.yml` next to the config (missing means empty, strict decoding, corrupt fails naming the file); verify tests for each Hub location and Hub written only by frip scenario
- [x] 2.2 Save atomically with sorted instances and ignored paths; verify the stable-file test and that a failed write leaves the old file

## 3. Known, new and registration

- [x] 3.1 Mark projects `known` or `new` and drop hub-ignored ones from the report; verify the Known and new repositories scenarios
- [x] 3.2 Write `.fripouille.yml` from detected components in `internal/instance` (with `unknown` meaning undeclared on read); verify a round-trip test
- [x] 3.3 Add the prompter interface, terminal detection and the flag-driven non-interactive mode, rejecting `--create` with `--ignore`; verify the Registering new repositories and Discover without a terminal scenarios with a scripted prompter
- [x] 3.6 Refuse to create in a repository with uncommitted changes (read-only `gitx` status query), asking retry or skip on a terminal and skipping with a warning without one; verify the three Dirty repository scenarios
- [x] 3.7 End standard error with the list of created repositories needing review and commit; verify the Action list scenario and that nothing is printed when nothing was created
- [x] 3.4 Record known and created projects in the hub and warn about missing instance paths; verify the Hub registration scenarios
- [x] 3.5 Print the one-line summary per known project; verify the Summary line scenario

## 4. Docs and integration

- [x] 4.1 Verify the read-only snapshot test passes for a no-terminal, no-flag run
- [x] 4.2 Update `README.md` (discover, hub, `.fripouille.yml`, no `--config`) and `AGENTS.md` Architecture (`scan`, `hub`, discover's limited writes); verify both match the code
- [x] 4.3 Run `make check-ci` and verify it passes

## 5. One ignore list: config

- [x] 5.1 Reject `ignore` in the config with an error naming the file and the hub's `ignored` list; verify the Old ignore setting, Defaults and All settings given scenarios

## 6. One ignore list: hub

- [x] 6.1 Build a matcher from the hub's `ignored` entries (`~/` expanded, anchored at `/`, wildcards) in `scan`, matching absolute slash paths; verify the Wildcard entry and Independent of the root scenarios and a Windows-style path case
- [x] 6.2 Use it in discover (no entering, not reported, not skipped) and in component detection, with and without git; verify the Ignored folder, Ignored repository and Ignored folder inside a project scenarios
- [x] 6.3 Keep hand-edited entries and save only on change; verify the Undo an ignore and Hand edit kept scenarios
- [x] 6.4 Update `README.md` (no `ignore` in the config; the hub's `ignored` list) and run `make check-ci`

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
