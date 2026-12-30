# Start Python projects with settings for tests and types

## Why

Six Python repositories keep the settings of pytest, coverage and ty in `pyproject.toml`, among everything else, and each new project starts by copying them from an older one (#47). Most of these settings are the repository's own, such as its Django settings, so frip cannot keep them the same everywhere. It can give a project a good first version.

## What Changes

- When `frip setup tooling` gives a Python component `tooling/ruff`, it also writes the files that are missing among these, and never looks at them again:

  | File | First version |
  |---|---|
  | `pytest.toml` | tests in `tests/`, and pytest's strict mode |
  | `.coveragerc.toml` | branches count, and `if TYPE_CHECKING:` does not |
  | `ty.toml` | checks `src/` and `tests/` |

- It writes none that would hide settings which are there already, in `pyproject.toml` or elsewhere.
- The six repositories move these settings out of `pyproject.toml` into files of their own, in a pull request each. So does the Copier template, for the projects it makes.

Not part of this:

- commitizen's settings. They are in `pyproject.toml` too, and could move to `.cz.toml` in the same way later.
- The same for TypeScript and Swift, which "Share the settings for Swift and TypeScript" covers.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-tooling`: the three starters, and when each is written.

## Impact

- `internal/strand/tooling.go`: `Starters` only.
- The user guide and the glossary.
- After the merge, pull requests in crm-jobs, miyagi, music-tools, nutrisho, yarkie and copier-python-template.
