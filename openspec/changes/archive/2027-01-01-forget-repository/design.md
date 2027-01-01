# Design

## Context

The hub has the `instances` frip knows and the `ignored` folders. A scan leaves out an ignored folder, with or without a `.fripouille.yml`. So for frip alone, the hub would be enough.

## Goals / Non-Goals

**Goals:** nothing of frip's own is left in the repository, in one command.

**Non-Goals:** removing what frip copied there.

## Decisions

### `.fripouille.yml` is deleted

It says that the repository is managed, and that is no longer true. Coding agents read it too: the hook reminds them that a file is shared, and the rule tells them not to change it. With the file gone, the files are the repository's own.

An earlier version of this proposal left the file, so that there was nothing to commit. That left the repository half managed.

### The deletion is not committed without `--pr`

As with the file that `frip discover` writes, frip changes it in the folder and the user commits. With `--pr` it is the other way round: the change is made on GitHub's default branch, and the folder gets it with the next `git pull`. Until then the file is still in the folder, which does no harm, as the folder is ignored.

### It asks

The repository can be taken back with `frip discover`, but the record of its versions is only in git then. So frip asks once, and refuses when the file has changes that git does not have.

### Which comes first

- In the folder: the hub, then the file. When the file cannot be deleted, frip says so, and it is the only thing left to do.
- With `--pr`: the pull request, then the hub. When GitHub refuses, as it does for an archived repository, nothing has changed, and frip suggests the command without `--pr`.

### The pull request merges by itself

It deletes one file that no check and no program of the repository reads, and the user has just agreed to it. The conditions are those of `frip update --pr`: the default branch has to require checks.

## Risks / Trade-offs

- [The user closes the pull request] → the file stays on GitHub, and frip ignores the repository all the same.
- [The ignored list keeps a folder that is deleted later] → harmless. A new repository in the same place is ignored too, and `frip discover` says so when run in it.
