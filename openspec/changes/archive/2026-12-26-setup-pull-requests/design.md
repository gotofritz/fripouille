# Design

## Context

`setup.Make` plans for one instance, found by `scan.Locate` from the working files, and its steps end with a commit on a local branch. `update.Open` and `update.Merge` push a commit, open the pull request, and decide whether it merges by itself.

## Goals / Non-Goals

**Goals:** one command from a new unit to a pull request in every repository that lacks it, whatever state the local copies are in.

**Non-Goals:** `--all` for make, setting up several repositories in HCP Terraform at once, replacing a file a repository made itself with the shared one (#44 decides that for `pr-title.yml`), and hosts other than GitHub.

## Decisions

- **One package for pull requests.** Opening, branch numbering and merging move from `internal/update` to `internal/pulls`, which `update` and `setup` call. Copying them would let the two drift apart on what merges by itself. Its behaviour for `update` does not change, and the existing tests show it.
- **Scan a commit, not the folder.** With `--pr`, the file list and contents come from the fetched commit, through `gitx.Runner.FilesAt` and `FileAt`. Finding components needs only a path list, so `scan` gets a variant of `Locate` that takes one. The planner reads files through one function, which is either the folder or the commit.
- **The same scope rule as `frip update`:** inside an instance that one, outside or with `--all` every instance. Only with `--pr`, since 14 local branches to push by hand help nobody.
- **`--all` skips a repository that needs an answer.** Creating a GitHub token takes a form in the browser. A run over 14 repositories that stops for that in the middle is worse than a line naming the command to run there. A repository with nothing to add is not mentioned one by one.
- **Merge only when nothing is left to look at.** Adding shared files a repository lacks is as safe as updating them. Starters and replaced files hold guesses about the repository, and lines to add by hand mean that the branch is not finished. `github/settings` also stays open: a first plan always has changes, because it imports what is there.
- **Numbered branches**, `frip/setup-<strand>[-<component>]-<date>-<n>`, as for updates. The fixed name of today would be refused when an old branch is still on GitHub.
- **Outside first, as today.** The workspace, variables and secrets come before the push, so the pull request's plan can run.

## Risks / Trade-offs

- [An open update and an open setup of one repository both change `.fripouille.yml`, so the second to merge may conflict] → frip skips the setup when an update is open, and the other way round, with the address of the open one.
- [A pull request that adds a workflow merges with only the required checks to stop it] → the diff is of a version the user adopted, and the question comes before the push.
- [Moving code out of `update` right after writing it] → a commit of its own, with no change in behaviour.
