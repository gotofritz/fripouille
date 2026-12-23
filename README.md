# fripouille

`frip` helps one developer keep the tooling in their repositories in sync.

It is at the very start: today it can survey which projects live under a
folder. What it will do next is being worked out as OpenSpec changes under
`openspec/`.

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

## Survey

`frip survey` lists the projects under a folder with their GitHub repository,
branch and head commit. The folder is `--root`, else `root` from the
config, else the current one. It only reads: nothing
is written, nothing from a project is run, and no network is used.

```bash
frip survey --root ~/work            # YAML on stdout
frip survey --root ~/work --format json
```

A project is a folder holding `.git`, searched for in each folder under the
root and up to `max_depth` levels below it. Folders with no project are listed
under `skipped`; warnings go to stderr.

Settings live in `~/.config/fripouille/fripouille.yml` (or
`$XDG_CONFIG_HOME/fripouille/fripouille.yml`); `--config FILE` uses another
file instead. The settings sit at the top level because every command will
share them. All are optional:

```yaml
root: ~/work       # used when --root is not given; ~/ and relative paths work
ignore:            # gitignore-style patterns, relative to the root
  - archive/
root_subpath: main # a folder with this name is a project (worktree layouts)
max_depth: 2       # levels to search below each folder under the root
```

With `root_subpath: main`, `~/work/project1/main/` is the project `project1`,
and sibling worktrees such as `~/work/project1/feature-x/` are left out.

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
