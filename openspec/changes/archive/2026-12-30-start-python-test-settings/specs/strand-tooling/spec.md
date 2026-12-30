# strand-tooling Delta

## ADDED Requirements

### Requirement: Starters for tests and types
When `frip setup tooling` adds `tooling/ruff` to a component, it SHALL also add those of `pytest.toml`, `.coveragerc.toml` and `ty.toml` whose tool has no settings in the component. It SHALL NOT record them, and neither `frip status` nor `frip update` SHALL mention or change them.

#### Scenario: New project
- **WHEN** a Python component has no settings for pytest, coverage or ty, and the user runs `frip setup tooling`
- **THEN** the new branch has all three files, and `.fripouille.yml` records only `tooling/ruff`

#### Scenario: Settings in pyproject.toml
- **WHEN** `music-tools` has `[tool.pytest.ini_options]` and `[tool.coverage.run]` in `pyproject.toml`, and nothing about ty
- **THEN** the branch has a `ty.toml`, and neither of the other two

#### Scenario: Settings in another file
- **WHEN** `yarkie`'s component `tools` has a `.coveragerc`
- **THEN** the branch has no `.coveragerc.toml`

#### Scenario: Deleted later
- **WHEN** a component has `tooling/ruff`, its `ty.toml` was deleted, and the user runs `frip setup tooling`
- **THEN** no `ty.toml` is added

### Requirement: Where the tools keep their settings
A tool SHALL count as having settings in a component when one of these is in its folder:

- pytest: `pytest.toml`, `.pytest.toml`, `pytest.ini`, `.pytest.ini`, a `[tool.pytest` table in `pyproject.toml`, `[pytest]` in `tox.ini`, or `[tool:pytest]` in `setup.cfg`
- coverage: `.coveragerc`, `.coveragerc.toml`, a `[tool.coverage.` table in `pyproject.toml`, or `[coverage:` in `tox.ini` or `setup.cfg`
- ty: `ty.toml`, or a `[tool.ty` table in `pyproject.toml`

#### Scenario: New form of the table
- **WHEN** `pyproject.toml` has `[tool.pytest]` and no `[tool.pytest.ini_options]`
- **THEN** no `pytest.toml` is added

#### Scenario: Older file
- **WHEN** a component has `setup.cfg` with `[tool:pytest]`
- **THEN** no `pytest.toml` is added
