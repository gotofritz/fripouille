# Design

## Context

`refresh` asks `gitx.Runner.Dirty`, which counts untracked files, and skips the copy when there is anything. The puller then runs `merge --ff-only --no-overwrite-ignore`, which refuses to replace an ignored file.

## Goals / Non-Goals

**Goals:** `--pull` updates a copy on its default branch when `git pull` would, unless a tracked file has changes.

**Non-Goals:** `frip discover`, which shares `Dirty` and keeps its rule.

## Decisions

- **Git decides about untracked files.** A fast-forward stops before it changes anything when it would overwrite one. A check of frip's own could only be wrong.
- **An ignored file gives way.** Drop `--no-overwrite-ignore`. A file that is ignored here and tracked on GitHub usually means that the repository stopped ignoring it, as in luthor. *Alternatives:* keep refusing, which needs a `git pull` by hand that replaces the file anyway; or move the old file aside, which leaves an extra file in the repository for the user to find.
- **Changed tracked files still stop it.** The user may be in the middle of something, and the report would mix their edit with new commits. *Alternative:* let git decide here too, which is less code.

## Risks / Trade-offs

- [An ignored file with something you need, such as `.env`, is replaced] → only when GitHub's branch has a file at that very path, and the same as with `git pull`. The user guide says so.
