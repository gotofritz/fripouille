# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-unit-versions` and `add-make-includes` (both merged).

## 1. Git writer (`internal/gitx`)

- [x] 1.1 Add `MergeFile` over temp files, returning merged content or conflict ranges; verify clean, conflicting and identical-input tests
- [x] 1.2 Add `HashObject`, `CommitFiles` (temporary index, writes and deletions) and `CreateBranch` (refuses existing refs); verify tests that HEAD, index and working tree are unchanged and the branch holds the expected tree
- [x] 1.3 Add `AddWorktree`; verify a test with a worktree created next to a `main` checkout

## 2. Content lookup

- [x] 2.1 Read base and latest version folders from the store, checking fingerprints, and skip a unit with a warning when its folder is missing or does not match; verify the Source repository gone and Damaged store scenarios

## 3. Update

- [x] 3.1 Choose scope from the current folder with `--here` / `--all`, printing it first; verify the Update scope scenarios
- [x] 3.2 Select managed, behind units; verify the Behind unit and Seeded unit scenarios
- [x] 3.3 Merge a unit's files per the design's table from head (added, removed and local helper files), all or nothing per unit, naming files with uncommitted changes, skipping a unit whose include is gone; verify the Local edit survives, Helper file added and removed, Local helper file kept, Conflict, Removed file changed locally, Include removed locally and Edit in progress scenarios
- [x] 3.4 Apply the plan as one commit per instance on `frip/update-<date>-<n>`, plus a worktree when `root_subpath` is set, and nothing when nothing changed; verify the branch and worktree scenarios
- [x] 3.5 Add `frip update` with the terminal review, plan-only without a terminal and `--yes`; verify the Piped output scenario with a scripted prompter

## 4. Docs and integration

- [x] 4.1 Update `AGENTS.md` Architecture (writer, which command may write) and `README.md` (update, branches, worktrees); verify both match the code
- [x] 4.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
