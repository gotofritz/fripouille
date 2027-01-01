# Tasks

Test first (see the `tdd` skill).

- [ ] 1.1 `internal/cli`: `frip forget [<name>]`, with help that says what stays; a test for each scenario, and that it uses no network and changes nothing under the root
- [ ] 1.2 "Ignore" in `frip discover`, by answer and by `--ignore`, removes the entry; a test for both
- [ ] 1.3 `status`, `setup`, `update` and `adopt` in an ignored repository; a test for each, with an entry with wildcards too
- [ ] 1.4 User guide ("Stop managing a repository", the command's reference), glossary and Architecture in `AGENTS.md`; check each command shown against the built `frip`
- [ ] 1.5 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready. It closes #39.
