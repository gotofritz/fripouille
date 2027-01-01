# Developer guide

**[TBC]** How the code is laid out, how to try a change on a scratch root and store,
and how to add a strand
([#35](https://github.com/gotofritz/fripouille/issues/35)).

The architecture and the working rules are in [AGENTS.md](../AGENTS.md), and what
the app does today is in [openspec/specs/](../openspec/specs/).

[CONTRIBUTING.md](../CONTRIBUTING.md) says how to report a problem, and what a pull
request needs.

## Set up

The repository enforces formatting, linting, tests, and commit-message
conventions through [pre-commit](https://pre-commit.com) hooks. Install them
once after cloning:

```bash
# Python tooling for the commit-msg gate (uv keeps them isolated)
uv tool install pre-commit
uv tool install commitizen

# Go tooling used by the hooks
go install golang.org/x/tools/cmd/goimports@latest
make lint-install   # pinned golangci-lint, built with this module's Go toolchain

# Wire the hooks into .git/hooks (installs both pre-commit and commit-msg)
pre-commit install --install-hooks
```

`commitizen`, `pre-commit`, and `goimports` must be on your `PATH`: the hooks
run them as system commands. (This is the one place the project needs Python
tooling; everything else is the standard Go toolchain.)

OpenSpec's command-line tool, which the `openspec-*` skills call:

```bash
pnpm install -g @fission-ai/openspec
```

A change to what `frip` does starts as an OpenSpec change:
[.agents/rules/openspec.md](../.agents/rules/openspec.md) has the steps.

## Secrets

Building and testing `frip` needs no secret, and neither does a pull request that changes
`infra/`: the `Terraform` workflow plans it, with the secrets kept on GitHub
([infra/README.md](../infra/README.md) lists them). You need some only to run Terraform on your
own machine. [.env_template](../.env_template) has their names and says where each one comes
from. Everybody uses their own: no secret is ever shared, or committed.

Keep them in the macOS keychain with [envchain](https://github.com/sorah/envchain), so that no
file holds them. It gives them only to the command you run through it:

```bash
brew install envchain

# Once. It asks for each value, and does not show what you type
envchain --set --noecho fripouille \
  GITHUB_TOKEN TF_TOKEN_app_terraform_io TF_CLOUD_ORGANIZATION TF_WORKSPACE

envchain fripouille terraform -chdir=infra init
envchain fripouille terraform -chdir=infra plan
```

To change one, such as a token that expired, run `envchain --set` again with its name only.

On Linux, envchain works with GNOME Keyring or KeePassXC. Without it, use a file, which git
ignores:

```bash
cp .env_template .env   # fill it in
source .env
terraform -chdir=infra plan
```

A new secret goes in `.env_template` too, with its name, where to get one and never a value, and
in the GitHub secrets if a workflow needs it.

## Commit messages

Commits follow [Conventional Commits](https://www.conventionalcommits.org):

```
<type>(<optional scope>): <imperative subject ≤ 72 chars>
```

Common types: `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`,
`ci`, `chore`. The type decides the [release](#releasing), and the `feat`/`fix`
prefixes drive the GoReleaser changelog grouping, so they are not cosmetic.

The `commit-msg` hook runs `cz check` and **rejects** any subject that does not
match. Examples:

```
feat(cli): add a version command
fix(cli): report an unknown command once
ci: run the test suite on macOS as well as Linux
```

## Checks

Run `make` to list every target. The common ones:

```bash
make test        # all tests; narrow with ARGS="./internal/cli -run TestRoot"
make lint        # golangci-lint, installed on first use
make qa          # the full gate: lint, build, coverage of at least 85%
make test-hooks  # tests for the Claude Code hooks
```

`make lint` builds the golangci-lint version pinned in
`mk/go/install-golangci-lint.sh` with this module's Go toolchain, because
a linter built with an older Go refuses to lint a newer module.

CI runs the tests on Linux and Windows for every pull request, and on macOS
after merge to `main` (free macOS runners can queue for a day), so keep them
platform-neutral:
build paths with `filepath.Join`, and do not hardcode one system's error text.
A pull request that changes only documents, specs or `infra/` skips the Go
checks; `.github/scripts/code-changed.sh` has the list. After the merge
everything runs, because a release is made from whatever is on `main`.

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
