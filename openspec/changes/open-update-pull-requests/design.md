# Design

## Context

`update.Make` plans from each instance's `HEAD`, and `update.Apply` commits on a new local branch through `gitx.Writer`, which has no push. `ghx.Runner` already reads a repository's default branch. `gitx.GitHubRepo` turns an origin into `owner/name`.

## Goals / Non-Goals

**Goals:** one command from a new unit version to open pull requests, whatever state the local copies are in.

**Non-Goals:** merging (#51), `frip setup` (#52), updating a pull request that is already open, and hosts other than GitHub.

## Decisions

- **Fetch, never pull.** A pull changes the user's branch and can fail or conflict with work in progress. `git fetch origin <default branch>` only downloads the commits and moves git's own record of GitHub's branch (`origin/main`). The update is planned from the fetched commit. Alternative: require an up-to-date `main` and stop otherwise, which leaves the laborious part to the user.
- **No local branch.** The commit is made with the existing `CommitFiles`, which moves no branch, and pushed by its id to the new name. The user has nothing to clean up afterwards. To fix something, they check the branch out from GitHub.
- **A flag, not the default.** Plain `frip update` stays offline and local. A config setting can come later if `--pr` turns out to be what is always typed.
- **The push cannot overwrite.** `n` is the first number free on GitHub (`git ls-remote`), and the push asks git to refuse if the branch exists (`--force-with-lease=<branch>:` with an empty expected value).
- **Skip when one is open.** Replacing an open pull request's branch could throw away the user's fixes to it.
- **Two fixed writes.** `gitx.Writer` gets a method that pushes one commit to one new branch of `origin`, with hooks off as for its other methods. `ghx.Writer` gets a method that opens a pull request through `gh api`, with the description on standard input. Neither takes free arguments. The fetch is a `gitx.Writer` method too, since it writes to the repository's `.git`.
- **git pushes with the user's own access**, as when they push by hand, so frip handles no token. Prompts stay off, so a missing key fails with a reason instead of hanging. Fetch and push get a longer timeout than local git calls.
- **`planInstance` takes the commit to plan from.** Today its helpers read `HEAD`; they get a revision instead. The merge code does not change.

## Risks / Trade-offs

- [`frip status` reads local files, so it says a repository is behind until the user pulls] → the user guide says so. `--pr` itself is not misled, because it looks at GitHub.
- [One question for many repositories] → the plan, with every diff, is printed before it, and nothing merges by itself.
- [One network call after another for 14 repositories] → slower than today, but simple. Fetches can run side by side later if it matters.
