# Add the tooling strand

## Why

`make/python` and `make/go` share the commands, such as `make lint`, but each repository keeps its own copy of the settings those commands read, and the copies have drifted. Four of the six Python repositories have nearly the same 140-line `.ruff.toml`; the other two check far less. The three Go repositories have two sets of linters. A rule improved in one does not reach the others (#47).

## What Changes

- New strand `tooling`: `frip status --tooling`, `frip setup tooling`, `frip adopt tooling <unit>`, and `frip update` as for the other strands.
- Two units to start with:

  | Unit | File | For | A repository's own exceptions |
  |---|---|---|---|
  | `tooling/ruff` | `ruff.shared.toml` | Python components | in its own `.ruff.toml`, which extends the shared file |
  | `tooling/golangci-lint` | `.golangci.yml` | Go components | `//nolint` in the code; the file is the same everywhere |

- **One ruff file for every Python repository**, with the rules for Django, FastAPI and Airflow in it. They find nothing in a project that does not use the framework.
- frip checks that `.ruff.toml` extends the shared file, and writes a first one only where ruff has no settings yet.
- fripouille's `.golangci.yml` becomes the first version of its unit.

Not part of this, each a change of its own:

- `.gitignore` and `.pre-commit-config.yaml`, which cannot include another file. frip will own a marked block in each.
- pytest, coverage and ty: a first version that frip writes once and then leaves alone, and moving the settings out of `pyproject.toml`.
- ESLint, Prettier, TypeScript and Vitest, which only two repositories use, and Swift and Rust, with one each.
- The versions of the tools.

## Capabilities

### New Capabilities

- `strand-tooling`: the files, the units, which components should have them, and what makes a shared file used.

### Modified Capabilities

- `versions`: where a tooling unit's content is kept in the store.
- `setup`: tooling works on one component, as make does, and replaces a file that is not recorded, as github does.

## Impact

- `internal/strand` (the new strand and its table), `internal/status` and `internal/setup` (wiring in a component other than `.`), and a `--tooling` flag, which the CLI makes from the list of strands.
- `.claude/hooks/check-shared-files.sh`: where a repository's own tool settings go. This is a new version of `agents/common`.
- fripouille's `.golangci.yml`, the user guide, the glossary and the Architecture section.
- After the merge, a pull request in each Python and Go repository: see the migration plan in the design.
