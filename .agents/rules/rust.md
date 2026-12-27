# Rust

Shared, and managed by frip: don't edit this file here.

- `cargo fmt` for formatting, `clippy` with `-D warnings` for linting; both run in `make lint`.
- No `unwrap()`, `expect()` or `panic!` outside tests, unless a failure is a bug that must crash; say so in a comment.
- `anyhow` with `.context(...)` in binaries and at I/O boundaries; `thiserror` only when callers must tell errors apart.
- Prefer the standard library, then crates already in the tree; justify each new dependency.
- Async only where something needs it.
- Keep `main` thin: parse arguments, call the library, print.
- Short doc comments (`///`, `//!`), only for public or non-obvious items.
- Justify every `#[allow(...)]`; use sparingly.

### Tests

- Unit tests in `#[cfg(test)] mod tests`, beside the code; integration tests in the crate's `tests/`.
- No mock framework: a trait with a fake is enough.
- In-memory SQLite; no network, real clock or files in `$HOME`.
- Drive a CLI with `assert_cmd`.
- Targeted tests: `make test ARGS="<name filter>"`.
