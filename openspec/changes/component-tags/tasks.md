# Tasks

Test first (see the `tdd` skill).

## 1. Tags of a component

- [ ] 1.1 `stack`: every matching rule gives its tag; the known tags; a test for each scenario, and one in `strand` that every tag has a unit
- [ ] 1.2 `instance`: read `tags`, tell an empty list from none, and write a new file with tags and `{}`
- [ ] 1.3 `instance`: read `function` as tags; a test that `synced` and `not_needed` of such a file still apply
- [ ] 1.4 `scan` and `report`: declared over detected, the warnings, and the three fields; a test for each scenario

## 2. What the tags decide

- [ ] 2.1 `strand`: units by any matching tag; required targets and groups by language
- [ ] 2.2 `status` and `setup`: places with every tag; the summary and the verbose report
- [ ] 2.3 `cli`: the summary line, the registration and its pull request

## 3. The HTMX and Starlette rules

- [ ] 3.1 `agents/htmx` and `agents/starlette` in the table, with their tests
- [ ] 3.2 `.agents/rules/htmx.md` and `starlette.md`, and shorter `django.md` and `fastapi.md`; check that nothing they said is lost, and that `check-shared-files.sh` knows the files

## 4. Integration

- [ ] 4.1 By hand, on copies of the real repositories: with `function` unchanged, `frip status` reports the same units as before; with the tags of the migration plan, what is new is only what the tags bring
- [ ] 4.2 User guide, glossary and Architecture in `AGENTS.md`; check each command shown against the built `frip`
- [ ] 4.3 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- Close #18.
- After the merge: the migration plan in the design.
