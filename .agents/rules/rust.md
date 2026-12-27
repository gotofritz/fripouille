# Rust

Shared, and managed by frip: don't edit this file here.

- `make lint`: `cargo fmt` and Clippy with `-D warnings`.
- No `unwrap()`, `expect()` or `panic!` outside tests except documented fatal invariants.
- `anyhow` with `.context(...)` in binaries and at I/O boundaries; `thiserror` only for errors callers must distinguish.
- Prefer stdlib, then existing crates; justify new dependencies.
- Use async only when needed.
- Short doc comments only for public or non-obvious items.
- Justify every `#[allow(...)]`.

### Tests

- Trait-based fakes; no mocking frameworks.
- In-memory SQLite; no network, real clock or `$HOME` files.
- CLI tests with `assert_cmd`.
- Targeted tests: `make test ARGS="<name filter>"`.
- Name tests `<unit>_<scenario>_<expected>`.
- Use integration tests for cross-module behavior and CLI tests.
