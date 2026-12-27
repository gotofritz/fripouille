# Go

Shared, and managed by frip: don't edit this file here.

## Tools

- The version of Go is in `go.mod`
- `gofmt` and `goimports`; `golangci-lint`, set up in `.golangci.yml`. `make lint`
  installs the version to use

## Code

- Group imports: standard library, external, internal
- Doc comments only for exported identifiers that are not obvious, and short
- Wrap errors: `fmt.Errorf("context: %w", err)`
- No `init()` functions and no global mutable state
- Type parameters rather than `interface{}`, where they mean something
- Named return values only when they make it clearer
- Few `//nolint`, each with its reason

## Tests

- `testing` from the standard library, in `<file>_test.go` beside the file.
  Table-driven where there is more than one case
- Helpers in `_test.go` files, marked `t.Helper()`. No package for them until three
  packages use it
- Fake HTTP with `net/http/httptest`, and use an in-memory database for SQLite
- At least 85% coverage, in total and in each package. `make qa` checks it
