# Design

## Context

A github unit is a row in a table (`internal/strand/github.go`), and every repository is expected to have every unit. `strand.Missing` already passes a component's languages to `Expected`, but the github strand ignores them. Its units belong to component `.`, whose languages are not those of the repository: nutrisho's Python is in `server/`, yarkie's in `tools/`.

What the repositories have on `main`:

| Repository | Audit today | Release today |
|---|---|---|
| miyagi | `audit.yml` | its own, from `CHANGELOG.md` |
| nutrisho | `server-audit.yml`, skipped for changes to the extension | its own, for two parts |
| copier-python-template, crm-jobs, music-tools, yarkie | none | none |
| fripouille, timbuktu | `Vulnerability scan`, a job of `ci.yml` | `auto-release.yml`, `release.yml` |
| podcast-creator | none | `release.yml` only, for tags pushed by hand |
| anklipper, nutrisho's `extension`, yarkie's `ui`, the blog | none for JavaScript | not Go |

Every Python repository already has `make audit`, from `mk/python.mk`. The JavaScript projects all use pnpm. events-calendar has no code yet and will be one of them.

## Goals / Non-Goals

**Goals:** the same audit in every Python, Go and JavaScript repository, one copy of the Go release, shared make targets for TypeScript, and a languages column in the table of units.

**Non-Goals:** sharing `ci.yml`. The CI files differ in what they install and in the jobs they add, so a whole file cannot be shared. That is a separate change.

## Decisions

- **One unit for each language, not one audit for all.** It matches the make units, and each workflow stays short. The alternative, one file with a condition for each language, would change in every repository whenever one language's steps change.
- **A repository's languages are those of all its components.** For a unit that belongs to the whole repository, `status` and `setup` give `Expected` every component's languages.
- **The workflow finds the projects itself**: each folder with a tracked `uv.lock`, `go.mod` or `pnpm-lock.yaml`, in which it runs `make audit`. Every repository then has the same file, whatever its folders are called. The alternative, a setting in each repository, needs a place to keep it and a way to read it.
- **It runs on every pull request, with no filter on paths.** A required check that is skipped by a filter never reports. The job takes about half a minute. nutrisho loses its rule that skips changes to the extension.
- **The Go job is called `Vulnerability scan`**, the check timbuktu requires today, so nothing changes there. fripouille requires it through `CI passed` today and gets it by name in `infra/main.tf`. The others are called `Python audit` and `JavaScript audit`, and no repository requires them. Three names, so that nutrisho and yarkie, which have two languages, can tell them apart.
- **The Go rule moves to `mk/go/audit.sh`** so that `make audit` gives the same answer locally. `govulncheck` gets a fixed version; its list of vulnerabilities is always the latest. The script needs `jq`, and says so when it is not there.
- **One JavaScript audit for JavaScript and TypeScript**, since the packages are the same. The make include is `make/typescript`, by the name frip gives the language. The one plain JavaScript project, the blog, uses pnpm only for Prettier and has its own targets.
- **Everything installed is audited, not only `dependencies`.** The extensions list what they ship, such as Svelte, under `devDependencies`, so `pnpm audit --prod` finds nothing in anklipper, which has 128 known vulnerabilities.
- **High and critical ones fail; the rest are counted.** Most of the moderate ones are deep inside tools such as `web-ext` and cannot be acted on. A repository can set `AUDIT_LEVEL` to be stricter.
- **An audit of nothing fails.** yarkie's `ui` has a lockfile in an older format, and `pnpm audit` answers "No known vulnerabilities found" after reading no package at all. The target checks that pnpm counted at least one.
- **`mk/typescript.mk` runs the scripts of `package.json`** that anklipper and nutrisho both have: `format`, `format:check`, `lint`, `check` and `test`. `build`, `dev`, `preview`, `sign` and `zip` differ, or are for browser extensions only, and stay in each Makefile, which adds `build` to `qa`.
- **Each unit starts where it runs.** A Python workflow in fripouille would have nothing to check, so it could not be tried there. miyagi's `audit.yml` becomes `audit-python.yml`.
- **`release-go` is `auto-release.yml` and `release.yml` together.** The first tags and publishes after CI, the second serves a tag pushed by hand, and both publish the same way. The unit exists when `auto-release.yml` does, so podcast-creator, with a `release.yml` of its own, does not count as having it. The workflow called `CI` and `.goreleaser.yaml` stay the repository's own.
- **podcast-creator does without `release-go`** for now: it would start to release after every merge. The user unticks it in the list.
- **The shared files name their actions by commit**, as `pr-title.yml` does, since the release one can write to the repository.

## Risks / Trade-offs

- [A new vulnerability blocks every pull request in fripouille and timbuktu] → as today; the way out is updating the module. Elsewhere the check is not required.
- [In fripouille the scan was part of `CI`, which the release waits for] → it still blocks a merge, but one published after the merge no longer stops the release from `main`. The weekly run reports it.
- [A vulnerability has no fix that works, as two in `domutils` under anklipper's `web-ext`] → the project names the advisory in its own `package.json`, with `auditConfig.ignoreGhsas`, and says why in its documents.
- [A repository gets the Go audit before a `mk/go.mk` with `make audit`] → its check fails with "No rule to make target". The migration does the include first.
- [anklipper, nutrisho's extension, copier-python-template, yarkie and podcast-creator fail from the first day] → that is the point. One `pillow` vulnerability in yarkie has no fix yet, so its check stays red until there is one.
- [yarkie's `ui` has no Makefile, no tests and a lockfile from 2023] → its JavaScript audit stays red until the lockfile is renewed; until someone works on it, `make/typescript` can go under `not_needed`.
- [The blog has no `make audit`] → it gets a one-line target of its own, or does without the unit.
- [An older audit runs next to the shared one] → frip replaces only files at the unit's paths, so the old files are deleted by hand, once.

## Migration Plan

After the merge, the user:

1. merges the pull requests in anklipper and miyagi, which add the units that start there
2. adopts each unit where it starts: `make go`, `github audit-go` and `github release-go` in fripouille, `github audit-python` in miyagi, `make typescript` and `github audit-javascript` in anklipper; and commits and pushes each `.fripouille.yml`
3. runs `frip update --pr` in the root, which brings `make audit` to the Go repositories, and merges the pull requests
4. runs `frip setup make --pr --component extension` in nutrisho, whose Makefile then drops the targets the include has
5. adds `github/release-go` to podcast-creator's `not_needed`, then runs `frip setup github --pr` in the root, which adds to each repository every unit it lacks in one pull request

Then, by hand or by an agent: delete `server-audit.yml` in nutrisho, with what mentions them in nutrisho's tests and guide, and the `Vulnerability scan` job in timbuktu's `ci.yml`. Undoing any of it is reverting a pull request.
