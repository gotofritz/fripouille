# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-unit-versions` is archived.

## 1. Git writer (`internal/gitx`)

- [ ] 1.1 Add `MergeFile` over temp files, returning merged content or conflict ranges; verify clean, conflicting and identical-input tests
- [ ] 1.2 Add `HashObject`, `CommitFiles` (temporary index) and `CreateBranch` (refuses existing refs); verify tests that HEAD, index and working tree are unchanged and the branch holds the expected tree
- [ ] 1.3 Add `AddWorktree`; verify a test with a worktree created next to a `main` checkout

## 2. Content lookup

- [ ] 2.1 Read a version's content from its instance, else a clone with the same GitHub repo, else re-point to the newest same-fingerprint commit (atomic hub write) or skip with a warning; verify the Moved repository and Lost commit scenarios and the skip case

## 3. Update

- [ ] 3.1 Choose scope from the current folder with `--here` / `--all`, printing it first; verify the Update scope scenarios
- [ ] 3.2 Select managed, behind units; verify the Behind unit and Seeded unit scenarios
- [ ] 3.3 Plan 3-way merges from head (noting uncommitted edits), with conflicts skipped and reported; verify the Local edit survives and Conflict scenarios
- [ ] 3.4 Apply the plan as one commit per instance on `frip/update-<date>-<n>`, plus a worktree when `root_subpath` is set, and nothing when nothing changed; verify the branch and worktree scenarios
- [ ] 3.5 Add `frip update` with the terminal review, plan-only without a terminal and `--yes`; verify the Piped output scenario with a scripted prompter

## 4. Docs and integration

- [ ] 4.1 Update `AGENTS.md` Architecture (writer, which command may write) and `README.md` (update, branches, worktrees); verify both match the code
- [ ] 4.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
