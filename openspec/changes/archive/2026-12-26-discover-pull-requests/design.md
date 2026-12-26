# Design

## Context

`scan.Run` calls a project `known` when its folder has a `.fripouille.yml`, and `new` otherwise. `registration` asks about each new one, writes the file with `instance.Write`, and records every project that is not new in the hub. `update --pr` and `setup --pr`, run in the root, go through the hub's instances and read `.fripouille.yml` from GitHub, so they do not need the file in the folder.

`pulls.Find` gives a repository's default branch, its newest commit and any open pull request of frip's. `pulls.Open` pushes one commit on a new branch and opens the pull request.

## Goals / Non-Goals

**Goals:** from a folder of new repositories to a pull request in each, with no commit by hand, and no second offer while one waits.

**Non-Goals:** what `--create` does on a terminal (#36), making repositories on GitHub, taking a repository out again (#39), and `frip status`, which goes on listing a repository with no `.fripouille.yml` in its folder under `new`.

## Decisions

- **`--pr` changes how "create" is done, not who decides.** On a terminal frip asks about each new repository as today, with "create" worded as opening a pull request. That answer is the consent, so there is no further question at the end. Without a terminal, `--create` is still needed.
- **The components come from the default branch on GitHub**, as in the other commands with `--pr`, so each new repository is fetched before its question. `scan.LocateAt` refuses a commit without an instance file, so its part that finds the components becomes a function of its own. *Alternative:* the folder's components. They could name folders of a branch that is not merged.
- **It always stays open.** Detection goes by file names. The user guide tells the user to review the functions, and `frip setup --pr` leaves every first file of a repository's own open for the same reason. A new repository rarely requires checks yet, so most would stay open anyway. *Alternative:* merge by itself when no function is `unknown`. That is less work, but a wrong guess gets onto `main` unseen.
- **The file is only on GitHub until the user pulls.** *Alternative:* write it in the folder too. `git pull` then refuses to overwrite an untracked file, in every one of them.
- **The hub remembers the pull request**, as `pull` in the instance's entry. Without it, a plain `frip discover`, which is offline, could not tell a waiting repository from a new one, and would offer to create the file again. An instance in the hub without the mark cannot be taken as waiting: that is how a repository looks after its file was deleted to stop managing it. The mark goes when the file is in the folder.
- **It is an instance from the start**, so once the pull request is merged, `frip setup github --pr` in the root covers the repository, pulled or not.
- **`frip discover --pr` checks what is waiting.** The pull request is open: it still waits. The file is on the default branch: it only needs a pull. Neither, so it was closed: the mark goes and the repository is offered as new.
- **One failure does not stop the rest.** The hub is committed with the ones that worked, and the exit status is not zero.

## Risks / Trade-offs

- [A pull request closed without merging leaves the repository waiting] → the line about it names the address and says to run `frip discover --pr`, which offers it again.
- [frip stops after opening a pull request and before the hub is saved] → `frip discover --pr` finds the open one, and records it.
- [An older frip refuses a `hub.yml` with `pull`] → the hub is on one machine, with one frip. Nothing to do.
