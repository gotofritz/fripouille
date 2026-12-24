# fripouille

`frip` helps one developer keep the tooling in their repositories in sync.

It is at the very start: today it can discover which projects live under a
folder and register them, and report how their Makefiles compare. What it will do next is being worked out as OpenSpec changes under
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

## Discover

`frip discover` lists the projects under a folder with their GitHub
repository, branch, head commit, status and components. The folder is
`--root`, else `root` from the config, else the current one. Nothing from a
project is run and no network is used.

```bash
frip discover --root ~/work            # YAML on stdout
frip discover --root ~/work --format json
```

A project with a `.fripouille.yml` is `known`; one without is `new`. On a
terminal, frip asks for each new project whether to **create** its
`.fripouille.yml` (from the detected components), **ignore** it from now on,
or **skip** it. It never creates the file in a repository with uncommitted
changes (it offers retry or skip instead), and never commits it: the run ends
with the list of repositories whose new file needs your review and commit.

Without a terminal (piped, in a script) frip does not ask: new projects are
listed on stderr and nothing under the root is written. `--create` creates
the file in every new project, `--ignore` ignores them all.

Known and created projects are recorded in the **hub**,
`~/.config/fripouille/hub.yml`, next to the config. A recorded repository
whose folder is gone is reported, not removed.

The hub also holds the one **ignore list**, `ignored`. Answering "ignore"
adds the repository's path, and you can edit the list by hand, for example
deleting an entry to undo an "ignore". Entries are absolute or `~/` paths
and may use gitignore-style wildcards. A matching folder is left out with
everything under it, whichever `--root` you use:

```yaml
# ~/.config/fripouille/hub.yml
ignored:
  - ~/work/archive
  - ~/work/clientA/*/old
  - /home/me/work/scratch   # added by "ignore"
```

frip rewrites the hub, sorted, only when it has something to add; comments
are lost when it does.

A project is a folder holding `.git`, searched for in each folder under the
root and up to `max_depth` levels below it. Folders with no project are listed
under `skipped`; warnings go to stderr.

Settings live in `~/.config/fripouille/fripouille.yml` (or
`$XDG_CONFIG_HOME/fripouille/fripouille.yml`), the only place frip looks.
frip never writes it. The settings sit at the top level because every
command will share them. All are optional:

```yaml
root: ~/work       # used when --root is not given; ~/ and relative paths work
root_subpath: main # a folder with this name is a project (worktree layouts)
max_depth: 2       # levels to search below each folder under the root
```

`ignore` is no longer a config setting: frip stops with an error until its
entries move to the hub's `ignored` list.

With `root_subpath: main`, `~/work/project1/main/` is the project `project1`,
and sibling worktrees such as `~/work/project1/feature-x/` are left out.

### Components

Each project is split into **components**: folders holding a manifest
(`go.mod`, `package.json`, `pyproject.toml`, `Package.swift`, `Cargo.toml`, a
Lean lakefile, an Xcode project, Terraform files), the project root included.
For each one the report gives its languages, tools (package managers, make,
docker), function and the files that gave them away:

```yaml
by_project:
  yarkie:
    components:
      tools:
        exists: true
        languages: [python]
        tools: [uv]
        function: cli               # declared in .fripouille.yml
        function_detected: unknown
        function_declared: cli
        evidence: [tools/pyproject.toml, tools/uv.lock]
      ui:
        exists: true
        languages: [typescript]
        tools: [pnpm]
        function: spa               # vite.config.ts
        function_detected: spa
        function_declared: ""
        evidence: [ui/package.json, ui/pnpm-lock.yaml, ui/tsconfig.json, ui/vite.config.ts]
```

Detection uses file names only, and only the files git reports (so
`.gitignore` applies). Functions are `cli`, `rest-server`, `spa`,
`browser-extension`, `app`, `library`, `github-settings` or `unknown`. A
repository can declare them in its own `.fripouille.yml`; a declaration wins
over detection (except `unknown`, which means "not decided"), and a declared
component that does not exist yet is reported with `exists: false`:

```yaml
# .fripouille.yml, at the repository root
components:
  tools:  { function: cli }
  server: { function: rest-server }
```

## Status

`frip status` looks at the instances under the root (repositories with a
`.fripouille.yml`, or only the current one when run inside it) and reports
each instance's components (languages and function) and, for each strand,
the files of each component with their last commit date
and a fingerprint of their content. It never shows file content and never
writes anything.

```sh
frip status                    # every strand, YAML on stdout
frip status --make --format json
```

The make strand reads every `Makefile`, `makefile`, `GNUmakefile` and
`*.mk` file and splits it into targets. Some targets are required:
`help`, `qa`, `lint` and `test` everywhere, and `install` for go, rust and
swift. Each component lists its targets as `required` or `local`, and the
required ones it lacks under `missing`. Under `by_strand`, components with
the same languages and function (for example `go/cli` or
`typescript/browser-extension`) are compared: each file path and required
target lists its variants, most shared first, with the components that
have each one.

Terms used here and in the specs are defined in
[docs/glossary.md](docs/glossary.md).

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
