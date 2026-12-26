# Share the retry for jobs without a runner

## Why

GitHub cancels a job that has waited 15 minutes for a runner, and the run then counts as failed. It happens often with macOS runners: 18 of the last 37 runs of `CI` on fripouille's `main` failed, and the ones looked at had all failed this way. No release follows such a run. In timbuktu, pull requests wait for a macOS check.

luthor has a workflow that runs such jobs again, up to three times. On its first day it saved a `CI` run there. Other repositories need it too, and frip cannot tell which (#76).

## What Changes

- The github strand gets the unit `github/retry`: a workflow and its script. It runs a job again only when GitHub had no runner for it, never when a check really failed.
- frip reads the workflows of each repository to see whether a job runs on macOS. Only those repositories are expected to have the unit. Today: luthor, fripouille and timbuktu.
- fripouille gets the first version, for you to adopt. It is luthor's, moved to files that work anywhere.

Not part of this: anything that makes GitHub's macOS runners less scarce, and any change to what the workflows check.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-github`: the unit `retry`, and which repositories should have it.
- `setup`: leaving it out of a repository with no macOS job.
- `versions`: the list of github units.

## Impact

- `internal/strand` (a row in the table, and finding macOS jobs), `internal/status` and `internal/setup` (both give it the workflows' text). User guide and AGENTS.md.
- fripouille: `.github/workflows/retry.yml`, `.github/scripts/retry-without-runner.sh` and its test.
- After the merge: adopt it here, then `frip setup github --pr` for luthor and timbuktu. luthor's own copy of the script and its test then go, in a pull request there.
