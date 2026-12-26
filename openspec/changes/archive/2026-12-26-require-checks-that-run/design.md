# Design

## Context

What each `main` requires, and which of its workflows run on every pull request, on 26 December 2026:

| Repository | Title check required | Workflows `main` does not wait for, besides the title check and the audits |
|---|---|---|
| crm-jobs, luthor, miyagi, podcast-creator | yes | none |
| anklipper, copier-python-template, fripouille, music-tools, timbuktu, yarkie | no | none |
| nutrisho | no | `server-audit.yml`, which is to be deleted |
| events-calendar, gotofritz-joplin-clipper, griot | no | none: they have no other workflow |
| the blog | has no title check | `hugo.yaml`, on purpose |

`Conventional Commit title` ran on the newest pull request of each of them but the blog, so requiring it blocks nobody.

`status` reads the files of the github strand, and asks GitHub through `ghx`. `ghx.RequiredChecks` exists, for `internal/pulls`.

## Goals / Non-Goals

**Goals:** a pull request that can be merged before its checks pass is visible in `frip status`, with nothing to declare in a repository that is in order.

**Non-Goals:** reporting every job that is not required; editing an existing `infra/main.tf`.

## Decisions

- **The title check is required where its workflow is, instead of everywhere with a way out.** The module looks in `pr-title.yml` for the job's name. The issue proposed a variable that the blog turns off. That is one more line to keep, and a repository that gets the settings before the title check would have every pull request blocked. Terraform runs with the repository checked out, in Local mode, so it can read the file.
- **`terraform.yml` also runs when `pr-title.yml` changes**, or a title check added later would wait for the next change in `infra/`.
- **A workflow is reported, not a job.** Naming every job that is not required would list eleven for fripouille, where `CI passed` stands for them, and `Detect code changes` for luthor and nutrisho. A workflow with one required job has been thought about. The price: a job that was forgotten next to a required one is not reported, such as `make test-linux` in luthor.
- **frip reads the workflow files, not the checks of recent pull requests.** The files say whether a filter can skip a workflow, which a few past runs cannot: luthor's `release.yml` ran on three pull requests in a row. They also work in a repository with no pull request yet, and need no request.
- **A required check matches a job by its name**, or its key when it has no name. `${{ … }}` in a name matches any text. A job with a matrix also matches its name followed by ` (…)`, and one that calls another workflow its name followed by ` / …`.
- **The audits are left out.** They fail when a vulnerability is published, not because of the pull request, and several repositories have one with no fix. A repository can still require one, as fripouille and timbuktu do.
- **`not_required` is a list of file names in `.fripouille.yml`**, next to `not_needed`. A comment in `infra/main.tf` is what the blog has today, and frip cannot read it.
- **It is part of the settings' `setup`.** Without `github/settings` a repository's rules are not frip's business. The states of the setup stay as they are: they say whether Terraform works.
- **The default branch's name comes from GitHub**, with the request `ghx.Repository` makes.
- **Setup lists the job names it can be sure of.** A matrix makes names that the file does not have. Its pull request is one the user reads and merges, so a comment there is enough.

## Risks / Trade-offs

- [A workflow's job is renamed and not in `infra/main.tf`] → every pull request waits for ever, as today; `frip status` now also names the workflow when that was its only required job.
- [Repositories with no other checks now require the title check, so `frip update --pr` merges there by itself] → that is what the check allows; a change to the settings still waits for an empty Terraform plan.
- [Dependabot changes `pr-title.yml`] → the plan fails on its pull request, which gets no secrets, as for `terraform.yml` today. The plan is not required.
- [A bad `ci.yml`] → a warning, no failure.

## Migration Plan

After the merge, the user:

1. installs the new `frip`, runs `frip adopt github settings` in fripouille and pushes `.fripouille.yml`
2. runs `frip update --pr` in the root. crm-jobs, luthor, miyagi and podcast-creator merge by themselves, as their plans have no changes. The others show one change, the title check, and are merged by hand; so is the blog, which requires no checks
3. adds `not_required: [hugo.yaml]` to the blog's `.fripouille.yml`

Undoing it is reverting a pull request.

## Open Questions

- Should `frip status` also name the shared audits? This proposal leaves them out.
