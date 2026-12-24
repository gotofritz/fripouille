# Design

## Context

After `add-unit-versions`: the store (a git repository frip owns) holds the
hub and one file per unit version (`units/<key>/<N>`, the text of one
required target); `.fripouille.yml`
has `synced`; `frip status`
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
- Pushing branches or opening PRs (the v2 PR mode is issue #15).
- `frip doctor` (issue #14).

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
    for component, unit in synced (managed, behind):
        base   = store.Version(key, synced)   # plain file read
        theirs = store.Version(key, latest)
        file   = git show HEAD:<path>          # head, not the working file
        ours   = the target's block in file (strand Items; missing -> warn, skip)
        merge -> clean: file with that block replaced | conflict
    plan = changed files + new .fripouille.yml
show plan (diff) -> confirm (tty) | --yes | print only
apply: CommitFiles -> CreateBranch -> AddWorktree (root_subpath only)
```

Using `HEAD:<path>` as ours means uncommitted edits are not included; the
plan says so when the working file differs from head. Replacing a block
needs the parser to give each item's line range in the file, so the make
strand's `Items` gains start and end lines; several units in one file are
replaced from the bottom up so earlier ranges stay valid.

### Content from the store

Base and theirs are plain file reads from the store, checked against the
hub's fingerprint. No user repository is read for them, so a moved,
rewritten or deleted source repository does not matter. That is why the
lookup-and-repair step of the first draft is gone. A missing or mismatched
store file skips the unit with a warning. Repairing it is left to a later
`frip doctor` (issue #14).

## Risks / Trade-offs

- [frip now writes git objects and refs] → only through the writer's
  fixed methods, only after review or `--yes`, only new refs; tests assert
  that HEAD, index and working tree are byte-identical afterwards.
- [Worktree folder name collides] → the same `<n>` suffix as the branch;
  an existing folder is never reused.

## Migration Plan

`AGENTS.md` Architecture is updated in the same PR. `gitx` holds a
read-only runner and a write-limited writer, and only `update` uses the
writer, in users' repositories. `store`'s commits, from
`add-unit-versions`, stay the other, separate exception.
