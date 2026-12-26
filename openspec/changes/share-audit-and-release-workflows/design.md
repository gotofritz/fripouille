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

Every Python repository already has `make audit`, from `mk/python.mk`.

## Goals / Non-Goals

**Goals:** the same audit in every Python and Go repository, one copy of the Go release, and a language column in the table of units.

**Non-Goals:** sharing `ci.yml`. The CI files differ in what they install and in the jobs they add, so a whole file cannot be shared. That is a separate change.

## Decisions

- **One unit for each language, not one audit for all.** It matches the make units, and each workflow stays short. The alternative, one file with a condition for each language, would change in every repository whenever one language's steps change.
- **A repository's languages are those of all its components.** For a unit that belongs to the whole repository, `status` and `setup` give `Expected` every component's languages.
- **The workflow finds the projects itself**: each folder with a tracked `uv.lock` or `go.mod`, in which it runs `make audit`. Every repository then has the same file, whatever its folders are called. The alternative, a setting in each repository, needs a place to keep it and a way to read it.
- **It runs on every pull request, with no filter on paths.** A required check that is skipped by a filter never reports. The job takes about half a minute. nutrisho loses its rule that skips changes to the extension.
- **The Go job is called `Vulnerability scan`**, the check timbuktu requires today, so nothing changes there. fripouille requires it through `CI passed` today and gets it by name in `infra/main.tf`. The Python job is called `Dependency audit`, and no repository requires it. Two names, so that a repository with both languages can tell them apart.
- **The Go rule moves to `mk/go/audit.sh`** so that `make audit` gives the same answer locally. `govulncheck` gets a fixed version; its list of vulnerabilities is always the latest. The script needs `jq`, and says so when it is not there.
- **`release-go` is `auto-release.yml` and `release.yml` together.** The first tags and publishes after CI, the second serves a tag pushed by hand, and both publish the same way. The unit exists when `auto-release.yml` does, so podcast-creator, with a `release.yml` of its own, does not count as having it. The workflow called `CI` and `.goreleaser.yaml` stay the repository's own.
- **podcast-creator does without `release-go`** for now: it would start to release after every merge. The user unticks it in the list.
- **The shared files name their actions by commit**, as `pr-title.yml` does, since the release one can write to the repository.

## Risks / Trade-offs

- [A new vulnerability blocks every pull request in fripouille and timbuktu] → as today; the way out is updating the module. Elsewhere the check is not required.
- [A repository gets the Go audit before a `mk/go.mk` with `make audit`] → its check fails with "No rule to make target". The migration does the include first.
- [copier-python-template, yarkie and podcast-creator fail from the first day] → that is the point. One `pillow` vulnerability in yarkie has no fix yet, so its check stays red until there is one.
- [An older audit runs next to the shared one] → frip replaces only files at the unit's paths, so the old files are deleted by hand, once.

## Migration Plan

After the merge, the user:

1. runs `frip adopt make go` in fripouille, then `frip update --pr` in the root, and merges the pull requests
2. runs `frip adopt github audit-python`, `audit-go` and `release-go` in fripouille, and commits and pushes `.fripouille.yml`
3. runs `frip setup github audit-python --pr`, then `audit-go`, then `release-go`, in the root, merging in between, since a repository takes one of frip's pull requests at a time; podcast-creator is unticked for `release-go`

Then, by hand or by an agent: delete `audit.yml` in miyagi and `server-audit.yml` in nutrisho, with what mentions them in nutrisho's tests and guide, and the `Vulnerability scan` job in timbuktu's `ci.yml`. Undoing any of it is reverting a pull request.
