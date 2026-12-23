# Design

## Context

After `add-unit-versions`: the hub has numbered unit versions pointing at
(instance, commit, path); `.fripouille.yml` has `synced`; `frip status`
computes version states. `internal/gitx` is read-only by design and
`AGENTS.md` says so. See `proposal.md` for why.

## Goals / Non-Goals

**Goals:**

- The user's checkout is never touched: no checkout, no index change, no
  working-file change in the instance's own folder.
- Every write is reviewable as a normal git branch.
- A failed or conflicting unit never blocks the other units or instances.

**Non-Goals:**

- Adding units an instance does not have yet; templates; seeded/local
  behaviour beyond "skip".
- Pushing branches or opening PRs (the v2 PR mode is a later change).
- `frip doctor` (only the repair update needs is in scope).

## Decisions

### A separate git writer

```go
type Writer struct{ r *Runner }        // same flags, timeout, env as Runner

func (w *Writer) HashObject(ctx, dir string, content []byte) (string, error)
func (w *Writer) CommitFiles(ctx, dir, parent string, files map[string]string /*path->blob*/, msg string) (string, error)
func (w *Writer) CreateBranch(ctx, dir, name, commit string) error   // update-ref, refuses an existing ref
func (w *Writer) AddWorktree(ctx, dir, path, branch string) error
func MergeFile(ctx, base, ours, theirs []byte) (merged []byte, conflicts []LineRange, err error)
```

Only these methods exist; there is no generic "run any git command" on the
writer. The read-only `Runner` is unchanged, so `discover` and `status`
keep their guarantee by construction.

### Committing without a checkout

`CommitFiles` uses a temporary index (`GIT_INDEX_FILE` in a temp dir):
`read-tree <parent>`, then `update-index --add --cacheinfo` per file,
`write-tree`, `commit-tree -p <parent>`. The instance's real index and
working tree are never read or written. The branch is created with
`update-ref refs/heads/<name> <commit> ""` (the empty old value makes git
refuse if the branch exists; `<n>` is incremented until a free name is
found).

### Merge

`git merge-file -p --diff3 ours base theirs` on temp files outside every
repository (`os.MkdirTemp`). Exit status 0 is clean; a positive status is
the number of conflicts, whose ranges are parsed from the markers for the
report and then discarded.

### Plan, review, apply

```text
for instance in scope:
    for unit in synced (managed, behind):
        base   = content(version synced)   # git show, with repair
        theirs = content(latest)
        ours   = git show HEAD:<path>      # head, not the working file
        merge -> clean | conflict
    plan = clean merges + new .fripouille.yml
show plan (diff) -> confirm (tty) | --yes | print only
apply: CommitFiles -> CreateBranch -> AddWorktree (root_subpath only)
```

Using `HEAD:<path>` as ours means uncommitted edits are not included; the
plan says so when the working file differs from head.

### Content lookup and repair

`content(version)`: try `from`'s path in the hub; else any instance or
discovered project under the root with the same `github`; else scan
instances' history for a commit whose file at the version's path has the
version's fingerprint (`git log --format=%H -- <path>` then
`git show`, newest first); re-point the hub entry (atomic hub write) and
report it. Bounded by the existing per-call timeout.

## Risks / Trade-offs

- [frip now writes git objects and refs] → only through the writer's
  fixed methods, only after review or `--yes`, only new refs; tests assert
  that HEAD, index and working tree are byte-identical afterwards.
- [Worktree folder name collides] → the same `<n>` suffix as the branch;
  an existing folder is never reused.
- [Repair re-points to the wrong commit] → only on an exact fingerprint
  match, which identifies the content; the commit chosen is reported.

## Migration Plan

`AGENTS.md` Architecture is updated in the same PR: `gitx` holds a
read-only runner and a write-limited writer, and only `update` uses the
writer.
