# Design

## Context

With `--pr`, `internal/update` already plans from a commit fetched from GitHub and never reads the working files. What ties it to the user's machine is small: `hub.Under` picks the instances by their path, and `pulls.Find` fetches into the folder at that path.

`pulls.Find` stops at any open pull request of frip's. That is right for a person, who can merge it and run the command again, and wrong for a job, which would skip that repository every night.

The default branches require pull requests to be up to date (`strict_required_status_checks_policy` in the shared settings), and GitHub's auto-merge does not bring a branch up to date. So one that is set to merge can wait for ever once `main` moves.

## Goals / Non-Goals

**Goals:**
- The same plan, pull request and merge rules as `frip update --pr --yes`.
- The job only reads the store.

**Non-Goals:**
- Adopting on GitHub, and with it pulling the store on the user's machine (#129).
- A server, or a job in each managed repository.
- Creating the store's repository or the GitHub App: both need the user.
- Other places than GitHub.

## Decisions

**One flag, `--unattended`, not several.** Cloning, never asking, replacing and remembering what was closed are only useful together. Separate flags would allow combinations that nobody needs and the specs would have to cover.

**The hub in memory gets the clones' paths.** For the run, `update.Make` is given a hub where each path is that of the clone. The rest of the code finds an instance by path, as it does now. A clone has no checkout, since everything is read from commits. The alternative, reading files through GitHub's API, would be a second way to do what `gitx` does.

**git signs in through `gh`.** frip clones over HTTPS, and the workflow runs `gh auth setup-git`. So no token is in an address, an argument or a file of frip's.

**What a pull request offers is written in its description**, as a hidden comment: the units with their components and versions, the first files, and the computed blocks with a hash of their lines. Comparing that is simpler than comparing diffs, and holds when `main` moves. A pull request without the comment, from before this change, counts as outdated.

**Replace, rather than push to the branch.** frip only ever makes new branches on `origin`, and this keeps it so. The new pull request comes first, so that a failure in between leaves two and never none. The next run keeps the newest and closes the others. "Closed by the user" looks at the newest one only, so frip's own closing is not taken for it.

**The store is pushed by the commands with `--pr`.** They use the network already, so `frip new` and the rest stay offline. Each pushes all that `origin` lacks, and so catches up for them. Having an `origin` is the switch: there is no new setting. Pulling the store is not needed yet, as only the user's machine writes to it.

**A conflict fails the job.** Nobody reads the log of a job that passed, and GitHub sends an email about one that failed. It fails every night until the conflict is resolved, or the unit is set to `mode: local`.

**A GitHub App, not the job's own token or a personal one.** The job's own token reaches only its own repository. A personal token works, but its pull requests are in the user's name and it has to be renewed when it expires. The app needs to write contents, pull requests and workflows, and to read actions, for the Terraform plans. Its tokens last one hour.

**The workflow is a file in `docs/` that the user copies to the store.** It installs the latest release of frip and checks its checksum. A reusable workflow, called from here, would update itself, but what changes on this repository's `main` would then run with the key.

## Risks / Trade-offs

- [The app's key can write to every managed repository, workflows included] → it is a secret of one private repository with one workflow, whose actions are pinned to a commit. frip still gets around no rule of a repository.
- [A bad version reaches every repository overnight] → nothing is adopted without the user in this step, and the required checks still decide.
- [The hub names folders and ignored repositories of the user] → the guide says to make the repository private. frip does not check it.
- [Someone who already gave the store an `origin` as a backup gets pushes] → that is what the backup is for. The release notes say it.
- [A job missed or late] → GitHub does not promise the time. The next night makes up for it.
- [The app's rights are read from GitHub's documentation, not tried] → the first run is limited to one unit, and looked at, before the schedule is on.

## Migration Plan

1. Build and release it. Without an `origin` and a workflow nothing changes.
2. The user makes the private repository and the app, and pushes the store.
3. Run the workflow by hand for one unit, and look at the pull requests.
4. Turn the schedule on.

To go back, disable the workflow: `frip update --pr` works as before.
