# Design

## Context

`update.Make` plans from each instance's `HEAD`, and `update.Apply` commits on a new local branch through `gitx.Writer`, which has no push. `ghx.Runner` already reads a repository's default branch. `gitx.GitHubRepo` turns an origin into `owner/name`.

## Goals / Non-Goals

**Goals:** one command from a new unit version to merged pull requests, with the user looking only at those that need it, whatever state the local copies are in.

**Non-Goals:** `frip setup` (#52), updating a pull request that is already open, and hosts other than GitHub.

## Decisions

- **Fetch, never pull.** A pull changes the user's branch and can fail or conflict with work in progress. `git fetch origin <default branch>` only downloads the commits and moves git's own record of GitHub's branch (`origin/main`). The update is planned from the fetched commit. Alternative: require an up-to-date `main` and stop otherwise, which leaves the laborious part to the user.
- **No local branch.** The commit is made with the existing `CommitFiles`, which moves no branch, and pushed by its id to the new name. The user has nothing to clean up afterwards. To fix something, they check the branch out from GitHub.
- **A flag, not the default.** Plain `frip update` stays offline and local. A config setting can come later if `--pr` turns out to be what is always typed.
- **The push cannot overwrite.** `n` is the first number free on GitHub (`git ls-remote`), and the push asks git to refuse if the branch exists (`--force-with-lease=<branch>:` with an empty expected value).
- **Skip when one is open.** Replacing an open pull request's branch could throw away the user's fixes to it.
- **Fixed writes.** `gitx.Writer` gets a method that pushes one commit to one new branch of `origin`, with hooks off as for its other methods. `ghx.Writer` gets one method that opens a pull request, with the description on standard input, and one that sets it to merge. None takes free arguments. The fetch is a `gitx.Writer` method too, since it writes to the repository's `.git`.
- **git pushes with the user's own access**, as when they push by hand, so frip handles no token. Prompts stay off, so a missing key fails with a reason instead of hanging. Fetch and push get a longer timeout than local git calls.
- **`--pr` includes merging.** The user asked for the whole round to go, and one flag is simpler than two. The repository's own required checks decide, as for any other pull request.
- **GitHub does the waiting for checks.** `gh pr merge --auto --squash --match-head-commit <commit>` hands it over, so frip can exit. That command merges at once when nothing is required, so frip first reads the rules of the default branch (`GET repos/<repo>/rules/branches/<branch>`) and does not call it when no check is required.
- **frip reads the plan itself.** It finds the pull request's run of the workflow the unit names, and looks in the log of its `plan` job for Terraform's `No changes.` line. That works with the workflow the repositories have now. Alternative: have the workflow report it, which needs a new version of the unit in every repository first. All pull requests are opened before frip starts to wait, so the plans run side by side.
- **Anything unclear stays open.** A failed, missing, late or unreadable plan is treated like one with changes.
- **`planInstance` takes the commit to plan from.** Today its helpers read `HEAD`; they get a revision instead. The merge code does not change.

## Risks / Trade-offs

- [`frip status` reads local files, so it says a repository is behind until the user pulls] → the user guide says so. `--pr` itself is not misled, because it looks at GitHub.
- [One question for many repositories] → the plan, with every diff, is printed before it, and merging still needs each repository's required checks.
- [Someone changes a setting on GitHub by hand between the plan and the merge, and the apply puts it back] → the same happens with any merge that touches `infra/`, and `infra/` is where settings are changed.
- [Terraform words its message differently in a later version] → the pull requests stay open, and the user sees it at once.
- [One network call after another for 14 repositories] → slower than today, but simple. Fetches can run side by side later if it matters.
