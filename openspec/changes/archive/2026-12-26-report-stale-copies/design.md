# Design

## Context

`status` reads the working copy and never fetches. It already asks GitHub, through `ghx`, about instances that have `github/settings`. `gitx.Writer` can fetch, but by rule never changes `HEAD`, the index or a working file.

## Goals / Non-Goals

**Goals:**

- An old copy is impossible to miss, before its other issues are read.
- One command brings every copy up to date, and can lose nothing.

**Non-Goals:**

- Reporting on GitHub's content instead of the copy's. `update --pr` and `setup --pr` already work from GitHub, and `status` is also for work not pushed yet.
- `--pull` on other commands.
- Hiding the other issues of an old copy: some are real, and frip cannot tell which.

## Decisions

**Ask GitHub, do not fetch.** `ghx` gets the default branch (it already asks for it) and that branch's latest commit. `gitx` then checks whether that commit is an ancestor of `HEAD`; a commit the copy has never seen means behind. A fetch would move `origin/main` in a command that is read-only. The cost is that frip cannot say how many commits are missing.

**Compare with what is checked out, not with the local `main`.** The report reads the checked out files, so those are what can be old. This covers another branch and a detached head without a rule of their own.

**Every strand.** `--make` did not run `gh` until now. It does, for this check only: two requests for each repository, all at the same time. The github strand uses the same answer for the default branch, so it asks once.

**Fast-forward only, and no question.** The flag is the consent, and a fast-forward can always be undone. The pull is `fetch`, then `merge --ff-only --no-overwrite-ignore`, with hooks off. Without the last option git silently replaces an ignored file, such as `.env`, that the new commits add.

**Another branch: leave it, with a warning.** Alternatives:

- Switch to `main`, pull and stay: the user finds a repository on another branch than they left it.
- Move only the local `main`: harmless, but the report would still read the other branch, so the copy would still be behind after a pull that says it worked.

**Unsaved changes include untracked files**, as in `discover --create`. Stricter than git, which refuses only for the files it would change, and easier to explain. A copy that is not behind gets no warning, since there is nothing to pull.

**A type of its own.** `gitx.Puller` has one method. `Writer` keeps its promise, so `update` and `setup` still cannot touch a checkout. `internal/refresh` decides and pulls, `status` still only reads, and `cli` runs one after the other. `refresh` rather than `pull`, because `internal/pulls` is about pull requests.

**Warnings, not a failure.** A copy left alone changes neither the exit status nor the other copies. The report then still lists it as behind.

## Risks / Trade-offs

- [`frip status --make` becomes slower and needs `gh`] → without `gh`, one warning and the same report as before.
- [Git filters that the user has set up, such as Git LFS, run when files change] → the same as with `git pull`; hooks from the repository do not run.
- [The copy changes between the check and the pull] → git refuses a fast-forward that would overwrite a change, and frip reports the refusal.
