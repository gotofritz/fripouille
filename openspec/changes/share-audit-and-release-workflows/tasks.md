# Tasks

Each task starts with its failing tests.

## 1. Units of a language

- [ ] 1.1 Give the github units' table a language, and `status` and `setup` the languages of every component; verify the scenarios of "Missing github units" and "Units of a language"
- [ ] 1.2 Add `audit-python`, `audit-go` and `release-go` to the table; verify the scenarios of "Audit units", "release-go unit" and "Unit identity"

## 2. The workflows

- [ ] 2.1 Add `make audit` to `mk/go.mk`, with `mk/go/audit.sh`; verify with recorded `govulncheck` output that a called dependency fails, one in the standard library warns, and none passes
- [ ] 2.2 Add `audit-python.yml` and `audit-go.yml`; verify that they find the projects in a repository with a subfolder, and that the Go one passes on this pull request
- [ ] 2.3 Make `auto-release.yml` and `release.yml` name no repository, with their actions named by commit
- [ ] 2.4 Take the `Vulnerability scan` job out of fripouille's `ci.yml` and require the shared one in `infra/main.tf`; verify that the Terraform plan shows only that

## 3. Documents

- [ ] 3.1 Update the user guide (the github units, `make audit`, the rollout) and `AGENTS.md`
- [ ] 3.2 Run `make qa`

## Workflow follow-up

- Archive the change in the same PR and mark it ready.
