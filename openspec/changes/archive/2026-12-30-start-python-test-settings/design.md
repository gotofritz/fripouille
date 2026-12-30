# Design

## Context

All three tools can read a file of their own, tried with pytest 9.2, coverage 7.18 and ty 1.5:

| Tool | File | When `pyproject.toml` has settings too |
|---|---|---|
| pytest, from 9.0 | `pytest.toml`, table `[pytest]` | ignored, with a warning |
| coverage, from 7.13 | `.coveragerc.toml`, tables `[run]` and `[report]` | ignored, silently |
| ty | `ty.toml` | ignored, with a warning |

Every repository has versions that are new enough in its `uv.lock`.

## Goals / Non-Goals

**Goals:** a new project has these files from the start, and `pyproject.toml` is about the project and its packages.

**Non-Goals:** keeping the files the same later. Reporting a repository whose settings are elsewhere.

## Decisions

### Starters, and not units

frip has starters already: a first `Makefile` or `.ruff.toml`, written once, never recorded. The other way is a unit in `seeded` mode (#17), with versions in the store. That would let one repository's file become the start for the next, but every such file has settings that are the repository's own, such as `DJANGO_SETTINGS_MODULE`. It would also need a way to say that a unit is only a start in `status`, `adopt` and `update`.

The price is that a better first version needs a new release of frip.

### Together with `tooling/ruff`

Setting up `tooling/ruff` is when a Python component joins the strand. Afterwards frip does not write these files, so one that the user deletes stays deleted.

### What is in them

Little, because it has to suit every project:

- **pytest**: `strict = true` refuses unknown settings and markers, two tests with the same id, and an `xfail` that passes. Tried on the six repositories by collecting their tests: five have no problem, and nutrisho has two tests with the same id in `test_json_ld.py`.
- **coverage**: `branch = true`, which miyagi and nutrisho have. The lowest coverage allowed stays in the `Makefile`.
- **ty**: the six have nothing in common to share, and ty's defaults are strict enough: a warning fails the check. The file names the two folders, so that an editor and a plain `ty check` look at what `make typecheck` does.

### Moving the settings is done by hand

For six repositories, once, a command is not worth having. In `pytest.toml` some values have another form: `addopts` has to be a list. Each pull request shows that the same number of tests is collected and that coverage counts the same lines. The lower limits in `pyproject.toml` go up to pytest 9 and coverage 7.13.

## Risks / Trade-offs

- [A project with its code in another folder than `src/`] → its `ty.toml` names a folder that is not there. The pull request stays open, as it does for every starter, so there is a moment to correct it.
- [coverage does not say that it ignores `pyproject.toml`] → the starter is not written when that table is there.

## Migration Plan

1. Merge this.
2. A pull request in each of the six repositories that moves the settings. They do not depend on this change or on each other.
3. The template of copier-python-template gets the same three files.
