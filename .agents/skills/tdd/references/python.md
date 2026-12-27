# TDD in Python

A test is in `tests/`, beside `src/` or the package: `test_<module>.py` for
`<module>.py`. Without it, `check-tdd.sh` refuses a new module.

## RED

<Good>

```python
def test_slug_from_title_basic():
    assert slug_from_title("Hello, World!") == "hello-world"
```

Clear name, tests real behavior, one thing.
</Good>

<Bad>

```python
def test_slug(mocker):
    mock_slugger = mocker.Mock()
    mock_slugger.slug.return_value = "hello-world"
    mock_slugger.slug("Hello, World!")
    mock_slugger.slug.assert_called_once()
```

Vague name, tests the mock, not the code.
</Bad>

- Name: `test_<unit>_<scenario>_<expected>`
- Can't import? Add an empty function, and run it again until it fails on the
  assertion

```bash
make test ARGS="tests/recipes/test_models.py::test_slug_from_title_basic -v"
```

## GREEN

<Good>

```python
def slug_from_title(title: str) -> str:
    return title.lower().replace(", ", "-").replace("!", "")
```

</Good>

<Bad>

```python
def slug_from_title(title: str, *, max_length: int = 50, separator: str = "-") -> str:
    # normalize unicode, handle RTL, truncate, strip special chars...
```

No test asks for any of that.
</Bad>

```bash
make test
```

`make qa` runs the suite with coverage. Don't use it for a part of the suite.

## Bug fix

```python
def test_slug_from_title_blank_input_is_empty():
    assert slug_from_title("  ") == ""
```

```text
FAILED tests/recipes/test_utils.py::test_slug_from_title_blank_input_is_empty
AssertionError: assert '  ' == ''
```

```python
    title = title.strip()
    if not title:
        return ""
```

## When stuck

- Huge setup: fixtures in `conftest.py`
- Must mock everything: pass the dependency in as an argument
