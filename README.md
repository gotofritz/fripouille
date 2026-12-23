# fripouille

`frip` helps one developer keep the tooling in their repositories in sync.

It is at the very start: today the binary only prints its version. What it
will do is being worked out as OpenSpec changes under `openspec/`.

## Install

Requires Go 1.26+.

```bash
make install    # installs frip to $(go env GOPATH)/bin, ~/go/bin by default
frip version
```

If `frip` is not found, add Go's bin directory to your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Development

[CONTRIBUTING.md](CONTRIBUTING.md) has the one-time setup (git hooks, OpenSpec,
commit messages). Run `make` to list every target. The common ones:

```bash
make test        # all tests; narrow with ARGS="./internal/cli -run TestRoot"
make lint        # golangci-lint, installed on first use
make check-ci    # the full gate: lint, build, coverage of at least 85%
make test-hooks  # tests for the Claude Code hooks
```

`make lint` builds the golangci-lint version pinned in
`.github/workflows/quality-check.yml` with this module's Go toolchain, because
a linter built with an older Go refuses to lint a newer module.

CI runs the tests on Linux and Windows for every pull request, and on macOS
after merge to `main` (free macOS runners can queue for a day), so keep them
platform-neutral:
build paths with `filepath.Join`, and do not hardcode one system's error text.

## Releasing

The version comes from the git tag and is not stored in the source.

After CI passes on `main`, the Auto Release workflow looks at the commits since
the last tag, tags the next version and publishes binaries with
[GoReleaser](https://goreleaser.com):

| Commit prefix | Version bump |
|---|---|
| `feat!:` | major |
| `fix!:` / `refactor!:` / `perf!:` / `ci!:` | minor |
| `feat:` / `fix:` / `refactor:` / `perf:` / `ci:` | patch |
| anything else (`docs:`, `chore:`, `test:`, ...) | no release |

To release by hand from `main`, use `make release-patch`, `release-minor` or
`release-major`. `make release-snapshot` is a dry run into `dist/`.

## License

[MIT](LICENSE)
