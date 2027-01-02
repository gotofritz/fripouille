# Tasks

Each behaviour starts with a failing test, and each scenario in the specs has one.

## 1. The store on GitHub

- [ ] 1.1 `gitx` and `store`: push the store's branch when `origin` lacks commits, never by force; tests with a bare repository as `origin`, one of them ahead
- [ ] 1.2 The commands with `--pr` call it once the store has what they save, and warn when it fails; a test for each scenario in `specs/store`
- [ ] 1.3 User guide, "Back up the store": a private repository, and what pushes it; the commands there run as written

## 2. Without the user's folders

- [ ] 2.1 `gitx`: clone a GitHub repository without a checkout; a test that reads a commit's files from the clone
- [ ] 2.2 `update`: every instance of the hub by its GitHub name, in clones that are deleted at the end, also after a failure; tests for "Unattended update without local folders"
- [ ] 2.3 `cli`: `--unattended`, what it cannot be combined with, and the exit status after a conflict; tests for "Unattended update" and "Conflicts in an unattended update"
- [ ] 2.4 Help text, and `frip update` in the user guide; `frip update --help` shows the flag

## 3. Its own pull requests

- [ ] 3.1 The description of an update's pull request says what it offers; a test that the same plan gives the same text after `main` moved
- [ ] 3.2 `ghx`: the newest pull requests with their state, commits and auto-merge, and closing one with a comment and deleting its branch; tests against a fake `gh`
- [ ] 3.3 `pulls`: leave, replace or close the open one; a test for each scenario of "Outdated pull requests are replaced" and "Pull requests the user has added to"
- [ ] 3.4 Nothing for what the user closed; tests for "Closed pull requests are not offered again"

## 4. The job

- [ ] 4.1 `docs/nightly-update.yml`: by hand, for all units or one, and every night at an odd minute; actions pinned, and the checksum of frip checked. `actionlint` passes
- [ ] 4.2 User guide, a how-to: the repository, the app with its permissions, the two settings, the first run, and what to do about a failed one
- [ ] 4.3 Glossary, the Architecture in `AGENTS.md`, and the context in `openspec/config.yaml`; they say that frip also runs in a job

## 5. Checks

- [ ] 5.1 `make qa`
- [ ] 5.2 `frip update --unattended` with a copy of the hub whose paths do not exist, against the real repositories and a fake `gh`, without pushing: the plans are those of `frip update --pr`

## Workflow follow-up

- After the release, with the user: migration steps 2 to 4 in `design.md`.
