# Go

Shared, and managed by frip: don't edit this file here.

- `make lint` installs the pinned `golangci-lint`; format with `gofmt` and `goimports`.
- Group imports: stdlib, external, internal.
- Short doc comments only for non-obvious exported identifiers.
- No `init()` or mutable globals.
- Prefer meaningful type parameters over `any`.
- Justify every `//nolint`; use sparingly.

### Tests

- Stdlib `testing`; table-driven for multiple cases.
- Keep helpers in `_test.go`, local until needed by three packages.
- Use `httptest` for HTTP and in-memory SQLite.
- ≥85% coverage overall and per package; `make qa` checks it.
