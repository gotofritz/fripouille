# Nightly update

## Why

Once a shared file has a new version, `frip update --pr` is the same command every time, and still a person has to run it on the one machine that has the store. A job on GitHub can run it every night, as Dependabot does for dependencies. For that the store has to be on GitHub, and frip has to work without the user's folders and without anybody to answer.

This is the first of two steps. The second, adopting a shared improvement when its pull request is merged, is #129.

## What Changes

- **The store goes to GitHub.** The user gives it a remote, in a private repository. The commands with `--pr` then push it, so that the job has the latest versions. Without a remote nothing changes, and the commands that work offline still do.
- **`frip update --unattended`** is an update for a job. It opens pull requests, asks nothing, and covers every repository in the hub. It clones each from GitHub for the run, because the paths in the hub are those of the user's machine.
- **It keeps its pull requests in order.** It replaces one of its own that is out of date, leaves one the user has added to, and does not offer again what the user closed. Without the flag, `frip update --pr` skips a repository with an open pull request, as now.
- **A workflow to copy into the store's repository** runs it every night and from a button. The user guide says how to set it up, with a GitHub App that may write to the managed repositories.

Which pull requests merge by themselves does not change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `store`: the commands with `--pr` push it when it has a remote.
- `update`: `--unattended`, and what it does with its earlier pull requests.

## Impact

- `internal/update`, `internal/pulls`, `internal/ghx` (close a pull request, delete its branch), `internal/gitx` (clone, push the store), `internal/store`, `internal/cli`
- User guide: a how-to, the command, and the section about the store on another machine. Glossary and the Architecture in `AGENTS.md`, which says that frip is for the user's own machine
- Outside the code, by the user: a private repository for the store, a GitHub App, and its key as a secret there
- No new dependency
