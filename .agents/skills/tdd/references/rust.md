# TDD in Rust

Where a test goes:

- **Unit test**: a `#[cfg(test)] mod tests` at the bottom of the module it tests
- **Integration test**: `tests/<name>.rs` in the crate, which sees only its public
  API. Use it for behavior across modules, and for a command line

Without either, `check-tdd.sh` refuses a module under `src/`, except `main.rs`,
`lib.rs`, `mod.rs` and `build.rs`.

## RED

<Good>

```rust
#[test]
fn slug_from_title_basic() {
    assert_eq!(slug_from_title("Hello, World!"), "hello-world");
}
```

Clear name, tests real behavior, one thing.
</Good>

<Bad>

```rust
#[test]
fn slug() {
    let mut slugger = MockSlugger::new();
    slugger.expect_slug().returning(|_| "hello-world".into());
    assert_eq!(slugger.slug("Hello, World!"), "hello-world");
}
```

Vague name, tests the mock, not the code.
</Bad>

- Name: `<unit>_<scenario>_<expected>`, such as `redact_bearer_token_hides_value`
- A missing function is a compile error, not a failing test. Add the empty stub
  (`todo!()`) so it compiles, then watch it fail

```bash
make test ARGS="slug_from_title_basic"
```

## GREEN

<Good>

```rust
pub fn slug_from_title(title: &str) -> String {
    title.to_lowercase().replace(", ", "-").replace('!', "")
}
```

</Good>

<Bad>

```rust
pub fn slug_from_title(title: &str, opts: SlugOptions) -> Result<String, SlugError> {
    // normalise unicode, handle RTL, truncate, pluggable separators...
}
```

No test asks for any of that.
</Bad>

```bash
make test
make lint   # clippy, with warnings as errors
```

## Bug fix

```rust
#[test]
fn slug_from_title_blank_input_is_empty() {
    assert_eq!(slug_from_title("  "), "");
}
```

```text
assertion `left == right` failed
  left: "  "
 right: ""
```

```rust
    let title = title.trim();
```

## When stuck

- Huge setup: a builder or a helper in the test module
- Must mock everything: take a trait or a closure, and give it a fake. For
  SQLite, use an in-memory database
