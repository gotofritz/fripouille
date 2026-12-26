# Tasks

Each task starts with its failing tests.

## 1. Units of a language

- [ ] 1.1 Give the github units' table languages, and `status` and `setup` the languages of every component; verify the scenarios of "Missing github units" and "Units of a language"
- [ ] 1.2 Add `audit-python`, `audit-go`, `audit-javascript` and `release-go` to the table; verify the scenarios of "Audit units", "release-go unit" and "Unit identity"

## 2. The workflows

- [ ] 2.1 Add `make audit` to `mk/go.mk`, with `mk/go/audit.sh`; verify with recorded `govulncheck` output that a called dependency fails, one in the standard library warns, and none passes
- [ ] 2.2 Add `audit-go.yml`; verify that it finds the projects in a repository with a subfolder, that it goes on after one fails, and that it passes on this pull request
- [ ] 2.3 Make `auto-release.yml` and `release.yml` name no repository, with their actions named by commit
- [ ] 2.4 Take the `Vulnerability scan` job out of fripouille's `ci.yml` and require the shared one in `infra/main.tf`; verify that the Terraform plan shows only that

## 3. The units that start elsewhere

- [ ] 3.1 In anklipper, a pull request with `mk/typescript.mk`, used by its Makefile, and `audit-javascript.yml`; verify with recorded `pnpm audit` output that a high one fails, a moderate one is counted, and an audit of no packages fails
- [ ] 3.2 In anklipper, update the packages with a high or critical vulnerability, as far as there is a fix
- [ ] 3.3 In miyagi, a pull request that turns `audit.yml` into `audit-python.yml`; verify that it finds a project in a subfolder

## 4. Documents

- [ ] 4.1 Update the user guide (the github units, `make audit`, the rollout) and `AGENTS.md`
- [ ] 4.2 Run `make qa`

## Workflow follow-up

- Archive the change in the same PR and mark it ready.
