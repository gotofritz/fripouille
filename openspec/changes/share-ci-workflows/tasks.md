# Tasks

## 1. Units

- [ ] 1.1 Test and add the rows `ci-go`, `ci-javascript`, `ci-python`, `ci-swift` and `pr-template` to `internal/strand/github.go`, with a test for each scenario about who should have them and which files they hold
- [ ] 1.2 Test and add their files to `.claude/hooks/check-shared-files.sh`

## 2. CI for Go, here

- [ ] 2.1 Test and move the version of golangci-lint into `mk/go/install-golangci-lint.sh`
- [ ] 2.2 Write `ci-go.yml`; run its scripts by hand on copies of the three Go repositories, for each scenario of `ci-go` and of the requirements for every CI workflow
- [ ] 2.3 Make the tests of the scripts in `.github/scripts/` part of this repository's `make qa`, since `ci.yml` runs them today
- [ ] 2.4 Leave `ci.yml` and `quality-check.yml` in place, and take their checks out of `infra/main.tf`

## 3. Settings

- [ ] 3.1 Make the module require the checks of the CI units, and `terraform.yml` run when their files change; check the scenarios with `terraform console` or a plan

## 4. Template

- [ ] 4.1 Write `.github/PULL_REQUEST_TEMPLATE.md`

## 5. The other languages

- [ ] 5.1 Write `ci-python.yml`, take `coverage-badge` out of `mk/python.mk`, and run the scripts on copies of the five Python repositories
- [ ] 5.2 Write `ci-javascript.yml`, and run its scripts on a copy of anklipper
- [ ] 5.3 Write `ci-swift.yml`, move `select-xcode.sh` to `mk/swift/`, where the release workflow uses it too, and run what Linux can
- [ ] 5.4 Run `actionlint` on the four workflows, and check with a search that none names a repository

## 6. Releases of a repository with two parts

- [ ] 6.1 Test and make `release-go` and `release-python` wait for every `CI` of the commit
- [ ] 6.2 Test and make `release-python.sh` look at `legacy_tag_formats`
- [ ] 6.3 Write `release-extension.yml` and its script anew after nutrisho's, with a test and a fake `gh`; add the script to the unit and the hook's table
- [ ] 6.4 Add `make release` to `mk/typescript.mk`, and try it on copies of anklipper and nutrisho

## 7. Finish

- [ ] 7.1 Update `docs/user-guide.md` (the units, what a repository adds, the badge's line to copy), `docs/developer-guide.md` and `AGENTS.md`
- [ ] 7.2 Run `make qa`

## Workflow follow-up

- After the merge: the steps of the migration plan in `design.md`. The files of parts 5 and 6 go to miyagi, anklipper and luthor on the branches waiting there, not in this pull request
