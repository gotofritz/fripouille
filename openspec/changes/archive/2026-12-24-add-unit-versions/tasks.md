# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-make-strand` is archived.

## 1. Store

- [x] 1.1 Add `store` to the config, and refuse `root` like `ignore`; verify the Store with home folder, Relative store, Defaults, All settings given and Old root setting scenarios
- [x] 1.2 Add `root` to the hub (`~/` or absolute, relative refused) and take discover's and status's root from `--root`, else the hub, else the current folder; verify the Hub root and Discover root folder scenarios
- [x] 1.3 Resolve the store folder (config, `XDG_DATA_HOME`, default) and refuse one that is or holds the config folder; verify the three Store location scenarios
- [x] 1.4 Add `internal/store`: create (`git init` plus a committed hub holding the root), refuse a dirty store, write and commit with a fixed author, restore on failure; verify the Every change committed and Hand-edited store scenarios and a failed-commit test
- [x] 1.5 Keep the hub in the store and switch `discover` to `Store.Commit`; verify the First run and Registration committed scenarios and that the discover tests still pass
- [x] 1.6 Check for the store before every command except `init`, `version` and `help`; verify the Not initialised and No config, default store scenarios

## 2. Init

- [x] 2.1 Offer (hub root, else old config root, else current folder) and ask for the store and root on a terminal, or take `--store`, `--root` or `--yes` without one; verify the Init asks and Init without a terminal scenarios with a scripted prompter
- [x] 2.2 Create a new store with the root in its hub, use an existing one (setting a new root), refuse a folder in use, and bring in an earlier `hub.yml`; verify the New store, Existing store, Existing store new root, Folder in use and Hub from an earlier version scenarios
- [x] 2.3 Write the config only when there is none and the store is moved, printing the lines to change otherwise; verify the Default store no config, Moved store no config and Existing config kept scenarios

## 3. Model

- [x] 3.1 Compute unit keys from strand, component group and required item name, refusing local items; verify the Unit key, Same target other group and Local target scenarios
- [x] 3.2 Add `units` to the hub (versions keyed by number, strict decoding, sorted output) and `Store.Version`; verify a load/save round trip and the Version entry, Content kept and Source repository gone scenarios
- [x] 3.3 Add `synced` (by component, then unit key) to `.fripouille.yml` read and write (default mode `managed`, warnings for unknown keys or modes); verify the Synced entry scenario and a round-trip test

## 4. Adopt

- [x] 4.1 Find the instance and component from the current folder (or `--component`) and resolve a target to its unit from the committed Makefiles, failing outside an instance, for a missing target or a local one; verify the Component from the folder, Local target and No such target scenarios
- [x] 4.2 Refuse when the file holding the target is untracked or uncommitted, using read-only git queries; verify the Uncommitted edit scenario
- [x] 4.3 Apply the linear-history and same-content rules, then commit the store and write the instance file; verify the First version, Behind the hub, Never synced and Already canonical scenarios
- [x] 4.4 Add the `frip adopt <strand> <item> [--component <path>]` command, refusing an unknown strand or one without units; verify exit codes, that the instance file change is left uncommitted, and that the user's repository has no new commits or refs

## 5. Status

- [x] 5.1 Report unit key and version state per required target; verify the Behind, Modified locally and Not a unit yet scenarios plus `current` and `unsynced`

## 6. Docs and integration

- [x] 6.1 Update `README.md` (init, store, adopt, version states, `synced`) and `AGENTS.md` Architecture (`store`, the store as the one place frip commits); verify both match the code
- [x] 6.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
