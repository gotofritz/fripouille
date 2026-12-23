# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-make-strand` is archived.

## 1. Model

- [ ] 1.1 Compute unit keys from strand, component function and component-relative path; verify the Unit key scenario and a root-component case
- [ ] 1.2 Add `units` to the hub (versions keyed by number, strict decoding, sorted output); verify load/save round-trip and the Version entry scenario
- [ ] 1.3 Add `synced` to `.fripouille.yml` read and write (default mode `managed`, warnings for unknown keys or modes); verify the Synced entry scenario and a round-trip test

## 2. Adopt

- [ ] 2.1 Find the instance from the current folder and resolve a file to its unit, failing outside an instance or for non-strand files; verify the Not a strand file scenario
- [ ] 2.2 Refuse untracked or uncommitted files using read-only git queries; verify the Uncommitted edit scenario
- [ ] 2.3 Apply the linear-history and same-content rules, then write hub then instance file atomically; verify the First version, Behind the hub, Never synced and Already canonical scenarios
- [ ] 2.4 Add the `frip adopt <file>` command; verify exit codes and that the instance file change is left uncommitted

## 3. Status

- [ ] 3.1 Report unit key and version state per strand file; verify the Behind, Modified locally and Not a unit yet scenarios plus `current` and `unsynced`

## 4. Docs and integration

- [ ] 4.1 Update `README.md` (adopt, version states, `synced`) and `AGENTS.md` Architecture; verify both match the code
- [ ] 4.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
