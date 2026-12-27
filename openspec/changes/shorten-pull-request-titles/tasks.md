# Tasks

## 1. Subjects

- [ ] 1.1 Add the function that picks the long or the short text to `internal/pulls`, with tests at 72 and 73 characters
- [ ] 1.2 Use it in `internal/setup`, for the units, the starters and the units not needed, with a test for each scenario
- [ ] 1.3 Use it in `internal/update`, with a test for each scenario
- [ ] 1.4 Use it in `internal/adopt`, with a test for each scenario

## 2. Title check

- [ ] 2.1 Write a failing test in `internal/strand` that reads `pr-title.yml` and expects the limit of 72, and none for Dependabot
- [ ] 2.2 Add the limit to `.github/workflows/pr-title.yml`, with none for Dependabot
- [ ] 2.3 Run the pinned commitizen by hand on the titles of the four scenarios, and put the results in the pull request

## 3. Finish

- [ ] 3.1 Update `docs/user-guide.md`: the table under Shared workflows, and any title it shows
- [ ] 3.2 Run `make qa`

## Workflow follow-up

- After the merge: install the new frip, `frip adopt github pr-title --pr`, then `frip update --pr`
