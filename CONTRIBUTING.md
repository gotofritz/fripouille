# Contributing

## One-time setup

The repository enforces formatting, linting, tests, and commit-message
conventions through [pre-commit](https://pre-commit.com) hooks. Install them
once after cloning:

```bash
# Python tooling for the commit-msg gate (pipx keeps them isolated)
pipx install pre-commit
pipx install commitizen

# Go tooling used by the hooks
go install golang.org/x/tools/cmd/goimports@latest
make lint-install   # pinned golangci-lint, built with this module's Go toolchain

# Wire the hooks into .git/hooks (installs both pre-commit and commit-msg)
pre-commit install --install-hooks
```

`commitizen`, `pre-commit`, and `goimports` must be on your `PATH` — the hooks
run them as system commands. (This is the one place the project needs Python
tooling; everything else is the standard Go toolchain.)

OpenSpec's command-line tool, which the `openspec-*` skills call:

```bash
npm install -g @fission-ai/openspec
```

## Commit messages

Commits follow [Conventional Commits](https://www.conventionalcommits.org):

```
<type>(<optional scope>): <imperative subject ≤ 72 chars>
```

Common types: `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`,
`ci`, `chore`. The `feat`/`fix` prefixes drive the GoReleaser changelog
grouping, so they are not cosmetic.

The `commit-msg` hook runs `cz check` and **rejects** any subject that does not
match. Examples:

```
feat(cli): add a version command
fix(cli): report an unknown command once
ci: run the test suite on macOS as well as Linux
```

## Before opening a PR

```bash
make check-ci   # golangci-lint + build + coverage ≥ 85% (total and per package)
```

A change to what `frip` does starts as an OpenSpec change; see the Workflow
section of [AGENTS.md](AGENTS.md). Keep PRs focused and include tests for
behaviour changes.
