# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-make-strand` is archived.

## 1. Store

- [ ] 1.1 Add `store` to the config (expanded like `root`); verify the Store with home folder scenario
- [ ] 1.2 Resolve the store folder (config, `XDG_DATA_HOME`, default) and refuse one that is or holds the config folder; verify the three Store location scenarios
- [ ] 1.3 Add `internal/store`: create (`git init` plus an empty committed hub), refuse a dirty store, write and commit with a fixed author, restore on failure; verify the Every change committed and Hand-edited store scenarios and a failed-commit test
- [ ] 1.4 Keep the hub in the store and switch `discover` to `Store.Commit`; verify the Hub in the store and Registration committed scenarios and that the discover tests still pass
- [ ] 1.5 Check for the store before every command except `init`, `version` and `help`; verify the Not initialised and No config, default store scenarios

## 2. Init

- [ ] 2.1 Offer and ask for the store and root on a terminal, or take `--store`, `--root` or `--yes` without one; verify the three Init asks scenarios with a scripted prompter
- [ ] 2.2 Create a new store, use an existing one, refuse a folder in use, and bring in an earlier `hub.yml`; verify the New store, Existing store, Folder in use and Hub from an earlier version scenarios
- [ ] 2.3 Write the config only when there is none, printing the lines to change otherwise; verify the First config and Existing config kept scenarios

## 3. Model

- [ ] 3.1 Compute unit keys from strand, component function and component-relative path; verify the Unit key scenario and a root-component case
- [ ] 3.2 Add `units` to the hub (versions keyed by number, strict decoding, sorted output) and `Store.Version`; verify a load/save round trip and the Version entry, Content kept and Source repository gone scenarios
- [ ] 3.3 Add `synced` to `.fripouille.yml` read and write (default mode `managed`, warnings for unknown keys or modes); verify the Synced entry scenario and a round-trip test

## 4. Adopt

- [ ] 4.1 Find the instance from the current folder and resolve a file to its unit, failing outside an instance or for non-strand files; verify the Not a strand file scenario
- [ ] 4.2 Refuse untracked or uncommitted files using read-only git queries; verify the Uncommitted edit scenario
- [ ] 4.3 Apply the linear-history and same-content rules, then commit the store and write the instance file; verify the First version, Behind the hub, Never synced and Already canonical scenarios
- [ ] 4.4 Add the `frip adopt <file>` command; verify exit codes, that the instance file change is left uncommitted, and that the user's repository has no new commits or refs

## 5. Status

- [ ] 5.1 Report unit key and version state per strand file; verify the Behind, Modified locally and Not a unit yet scenarios plus `current` and `unsynced`

## 6. Docs and integration

- [ ] 6.1 Update `README.md` (init, store, adopt, version states, `synced`) and `AGENTS.md` Architecture (`store`, the store as the one place frip commits); verify both match the code
- [ ] 6.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
