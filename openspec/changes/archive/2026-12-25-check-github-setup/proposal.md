# Proposal

## Why

`frip status` says `github/settings` is `current` when a repository has the
right files. That is not enough for it to work: the Terraform workflow also
needs two Actions variables, two Actions secrets and an HCP Terraform workspace.
Without them nothing is applied, and the user finds out only from a failed
workflow. A token that expires months later fails just as quietly.

## What Changes

- `frip status` checks, for each repository that has `github/settings`, that
  the variables and secrets exist on GitHub, and how the last run that applied
  the settings ended. No new command and no new flag.
- Problems appear in the `issues` of the summary, next to the others:

  ```yaml
  griot:
    - 'github .: setup lacks secrets TF_API_TOKEN, TF_GITHUB_TOKEN'
  miyagi:
    - 'github .: settings never applied'
  luthor:
    - 'github .: applying the settings failed on 2027-03-02: https://github.com/...'
  ```

- The verbose report has the details under the unit's `setup`.
- It asks GitHub through the user's own `gh`, so frip never sees a token. Without
  `gh`, a login or a network, status still prints its whole report, with one
  warning that the setup was not checked.
- **frip's promise never to use the network changes**: `frip status` now reads
  from GitHub, for these repositories only. `frip status --make` stays offline,
  and so do `discover`, `adopt` and `update`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `status`: the GitHub setup check, and the rules on network use, external
  programs and repeatable output
- `strand-github`: what the settings unit needs on GitHub

## Impact

- A new package that runs `gh api` with read-only requests, `internal/status`,
  and the github strand.
- `gh` becomes an optional tool, for this check only.
- `docs/user-guide.md` (main idea, status), `docs/glossary.md` and `AGENTS.md`.
- Creating the workspace, variables and secrets stays in #42.
