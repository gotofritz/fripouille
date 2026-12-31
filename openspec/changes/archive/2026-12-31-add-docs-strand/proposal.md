# Add the docs strand

## Why

People outside the project now open pull requests, and only two of the 15 repositories have a `CONTRIBUTING.md`. Neither asks which problem a change solves. The other documents differ in what there is and where: four repositories have no licence, five have a `docs/user-guide.md`, and the READMEs run from 2 lines to 1032.

## What Changes

- New strand `docs`: `frip status --docs`, `frip setup docs`, `frip adopt docs <unit>`, and `frip update` as for the other strands. It belongs to the whole repository.
- Two units, the same text in every repository:

  | Unit | File | For |
  |---|---|---|
  | `docs/contributing` | `CONTRIBUTING.md` | every repository |
  | `docs/license` | `LICENSE` | repositories with no licence of their own |

- Documents that every repository should have and writes itself. `frip status` says which are missing, and `frip setup docs` starts the first three:

  | Key | What | For |
  |---|---|---|
  | `docs/readme` | `README.md` | every repository |
  | `docs/user-guide` | `docs/user-guide.md` | those with code |
  | `docs/developer-guide` | `docs/developer-guide.md` | those with code |
  | `docs/screenshot` | an image in the README, from the repository itself | those with code |
  | `docs/changelog` | a link in the README to the changelog or the releases page | those with code |

- `README.md` has one shape: a short paragraph, a screenshot, and links to the other documents. `frip status` names the links it lacks.
- What a repository does without goes under `not_needed`, such as `docs/screenshot`.
- fripouille's `CONTRIBUTING.md` becomes the first version of its unit. It starts with "say which problem you are solving". The setup steps in it move to `docs/developer-guide.md`.

Not part of this:

- Rewriting the READMEs that are there. frip never changes one, and cannot judge a text. Each needs a pull request of its own.
- A `CHANGELOG.md` for Go and Swift, whose changelog is the text of each GitHub release.
- `SECURITY.md` and issue templates.

## Capabilities

### New Capabilities

- `strand-docs`: the files, the units, the documents a repository should have, and what its README links to.

### Modified Capabilities

- `setup`: a `CONTRIBUTING.md` that is not recorded is replaced, a licence never is.
- `versions`: where the content of a docs unit is kept.

## Impact

- `internal/strand` (new strand), `internal/status` and `internal/setup` (documents that are missing), `internal/cli` (help).
- `CONTRIBUTING.md`, `README.md`, `docs/developer-guide.md`, the user guide, the glossary, `AGENTS.md` and `check-shared-files.sh`.
- Closes the `CONTRIBUTING.md` half of #35.
