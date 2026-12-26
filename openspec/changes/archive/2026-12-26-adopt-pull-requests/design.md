# Design

## Context

`adopt.Run` finds the instance from the working folder, reads the unit's files at the local head commit, checks that the history is linear, commits the version to the store, and then writes `synced` in the working `.fripouille.yml`. It handles one unit and asks nothing.

`pulls.Find`, `pulls.Open` and `pulls.Merge` fetch the default branch, push one commit on a new branch, open the pull request and decide whether it merges. `scan.LocateAt` finds an instance and its components at a commit.

## Goals / Non-Goals

**Goals:** one command from a merged change in a unit to its version, in the store and on `main`.

**Non-Goals:** opening the pull request with the change to the unit itself, adopting from several repositories at once (a version comes from one), and `frip discover --create --pr` (#70).

## Decisions

- **The content comes from the default branch on GitHub.** A version is then always something that was merged and passed the repository's checks, and `--pr` means the same start in all three commands. *Alternative:* take it from the local commit and put the unit's files in the pull request too. That saves a pull request, but the version is in the store, and `frip update` can hand it out, before any check has passed. It would also leave behind other files that changed with the unit, such as the `Makefile`.
- **A local copy that differs stops the command.** The files of the unit in the folder are compared with those at the fetched commit by fingerprint, which ignores line endings. frip cannot tell an edit that was not pushed from a folder that is behind, so the message names both ways out: merge the edit, or pull. *Alternative:* a warning before the question. It is easy to miss, and `--yes` would go past it. A version cannot be taken back.
- **Several units are named by key.** When every argument has a slash, each is a unit's key, as in `.fripouille.yml` and `hub.yml`; else there are exactly two arguments, a strand and a name. One pull request at a time per repository means that units adopted one by one would each wait for the last to merge. *Alternatives:* `frip adopt github audit-go release-go`, which cannot mix strands as fripouille #63 did, or a list to tick, which can come later on top of this.
- **All or nothing.** Every unit is planned before anything is written. If one is refused, none is adopted. The store gets one commit.
- **Plan, then apply.** `adopt.Run` splits in two, as in `update` and `setup`, so that the command can show the plan and ask in between. Without `--pr` there is still no question: nothing leaves the machine.
- **The store first, then GitHub.** The pull request must not name a version that the store lacks. If the push fails, the version stays, and the same command run again finds it as the latest one and only opens the pull request.
- **No wait for a Terraform plan.** The pull request changes only `.fripouille.yml`, also for `github/settings`, so it never starts the Terraform workflow. `Change.Workflow` stays empty.
- **An open pull request from frip stops it**, before the store changes. It exits with a non-zero status, unlike `frip update --pr`, which goes on with other repositories: here nothing was done.

## Risks / Trade-offs

- [Until the user pulls, the local `.fripouille.yml` has the old version and `frip status` calls the unit `modified`] → frip says to pull after the merge.
- [The user closes the pull request without merging] → the version stays in the store, as it does today when `.fripouille.yml` is never committed. Running the command again opens a new one.
- [A folder on an old branch is refused although nobody edited the unit] → the message says to pull or switch, and nothing has changed.
