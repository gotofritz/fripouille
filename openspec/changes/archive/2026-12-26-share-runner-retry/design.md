# Design

## Context

- luthor's `retry.yml` starts when `CI` or `Release` ends, and calls `scripts/retry-without-runner.sh`. A job without a runner is one that was cancelled and never had a runner. The script starts the failed jobs again, waits, and stops after three retries, when a check failed, or when a newer run replaced this one.
- `strand` decides which units a repository should have from its languages and file names. It never opens files: callers give it the text.
- macOS jobs today: `runs-on: macos-latest` in fripouille, `macos-latest` in a matrix in timbuktu, and `runs-on: xcode-27` in luthor.

## Goals / Non-Goals

**Goals:** the same files in every repository, and no list of repositories to keep by hand.

**Non-Goals:** retrying other failures, such as a network error or a flaky test. That would hide real problems.

## Decisions

**Detect from the workflows, not from the language.** Swift would find luthor only: fripouille and timbuktu are in Go. A job counts when a label in its `runs-on` starts with `macos-` or `xcode-`, the names GitHub gives its macOS runners. When `runs-on` uses the matrix, the matrix's values count too. A macOS name anywhere else, such as in a step or a comment, does not.

**The caller finds out once.** `strand` gets a function from workflow texts to "has a macOS job", and `Place` a field for the answer. `status` and `setup` already read workflows for the settings, and now do for every repository. A label that comes from a variable, or from a workflow in another repository, is not seen. No repository has one today.

**A label of any kind would do for the workflow, but not for the question.** The script retries whichever runner was missing. Only macOS ones are scarce, so only those make frip suggest it.

**It listens to `CI` and `Release`.** GitHub wants the names of the workflows, and does not document a pattern for them. The file has to be the same everywhere, so the names are a convention, as `release-go` already has with `CI`. All macOS jobs are in workflows with these names today. The alternative, a file that frip fills in for each repository, would end units being whole files.

**The script is a file, in `.github/scripts/`.** Inside the workflow it could not be tested. It is part of the unit, and its test stays in fripouille.

**A retry still leads to a release.** `Auto Release` starts when `CI` ends. GitHub's rule that its own token starts no workflow does not apply here: in luthor, both retries were followed by a new `workflow_run`. The retry workflow therefore ignores runs that it started itself.

**Unit name `retry`**, file `retry.yml`, as in luthor. Its copy there is not recorded, so `frip setup` replaces it, and leaves that pull request open.

## Risks / Trade-offs

- [The retry job waits, up to three hours, on a Linux runner] → free in public repositories.
- [The unit needs permission to write Actions] → only its job has it, it runs from the default branch, and it runs no code from the pull request.
- [A repository renames its workflow] → no retry, and nothing says so. The user guide names the convention.
