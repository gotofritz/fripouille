# Python

Shared, and managed by frip: don't edit this file here.

## Tools

- `uv` for everything: `uv run <command>`, or a tool in `.venv/bin/`. Never a bare
  `python` or `python3`: the system's may be older than the code needs
- `ruff` for format and lint, `ty` for types, `pytest`

`except ValueError, TypeError:` without parentheses is valid from Python 3.14
(PEP 758), and `ruff format` writes it that way for a project on that version. A
`SyntaxError` about it means that the wrong interpreter ran. Don't add the
parentheses back.

## Code

- Type hints everywhere, with the built-in types (`list[str]`, `str | None`)
- Named arguments for a function with more than one parameter
- Imports at the top of the file, absolute from the package's root
- Docstrings only for what is public or not obvious, and short
- Few suppressions of lint or type errors, each with its reason

## Tests

- `pytest`, in `tests/`, which mirrors the code: `test_<module>.py` for
  `<module>.py`
- Functions or classes, never both in one repository
- Shared fixtures and fakes in `conftest.py`
- `make test ARGS="<path or -k expression>"` is the fast loop. `make qa` measures
  coverage, so it is only for the whole suite
