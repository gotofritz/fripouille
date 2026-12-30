# Share part of .gitignore and .pre-commit-config.yaml

## Why

Every repository ignores the same caches, secrets and editor files, and the seven with pre-commit run nearly the same basic hooks, at different versions. Each list is a copy that has drifted, and eight repositories have no hooks at all (#47). Neither file can include another, so frip cannot share them as it shares a linter's settings.

## What Changes

- **A new kind of unit: a block inside a repository's own file.** frip owns the lines between two markers and nothing else:

  ```gitignore
  # frip:begin tooling/gitignore
  .DS_Store
  .env
  __pycache__/
  # frip:end tooling/gitignore

  # this repository's own
  output/
  ```

- Two units, for every repository whatever its languages:

  | Unit | File | Place of the block |
  |---|---|---|
  | `tooling/gitignore` | `.gitignore` | at the top, so that a line of the repository's own wins |
  | `tooling/pre-commit` | `.pre-commit-config.yaml` | first under `repos:` |

- `frip setup tooling` puts the block in, or makes the file. **It is the first time that frip adds lines to a file of the repository's own.** The pull request stays open, to take out what the block now says.
- `frip update` changes the block only. `frip adopt` takes the block only.

Not part of this:

- The hook that checks commit messages. Seven repositories have it in five forms, because it needs a tool that each installs in its own way.
- `toml-sort`, linters and tests as hooks: they depend on the language, and `make qa` runs them.
- `infra/.gitignore`, which is part of `github/settings`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-tooling`: block units, the two units, where a block goes, and markers that are broken.
- `setup`: setting up tooling in every repository at once, and a block from inside a component.
- `versions`: what the store keeps of a block unit, and its fingerprint.

## Impact

- `internal/strand` (blocks, and units of the whole repository in a strand of components), and every place that reads or writes a unit's files: `status`, `setup`, `adopt`, `update`.
- `.claude/hooks/check-shared-files.sh`, which is part of `agents/common`: what to say about an edit to a file with a block.
- fripouille's two files, which become the first versions.
- The user guide, the glossary and the Architecture section.
