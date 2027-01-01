# Design

## Context

The hub has the `instances` frip knows and the `ignored` folders. A scan leaves out an ignored folder, with or without a `.fripouille.yml`. This was tried with frip as it is: with the entry gone and the folder ignored, `frip status` and `frip discover` in the root no longer see the repository, although its file is still there.

## Goals / Non-Goals

**Goals:** one command, which also works for an archived or deleted repository, and can be undone.

**Non-Goals:** cleaning up the repository.

## Decisions

### `.fripouille.yml` stays

#39 would delete it. Then there is a change to commit in the repository, frip has to look for unsaved ones first, and an archived repository cannot take it. It would also lose which versions the files have, which is needed when the repository is taken back. With the file there, `frip discover` finds it as it was.

What the file still does is for coding agents: the hook goes on to remind them that a file is shared. Whoever wants to change the shared files there deletes `.fripouille.yml`.

### No question

Nothing is lost: `frip discover` in the folder brings it back. So frip says what it did and how to undo it, and does not ask.

### The name `forget`

The command does more than the ignored list, and for a deleted folder it does not touch that list at all.

### A repository that frip does not know

`frip forget` refuses it, and names `frip discover`, which has `--ignore`. A second way to ignore a folder is not needed.

## Risks / Trade-offs

- [The ignored list keeps a folder that is deleted later] → harmless. A new repository in the same place is ignored too, and `frip discover` says so when run in it.
