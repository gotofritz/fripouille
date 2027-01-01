# Tasks

Test first (see the `tdd` skill). Start once #123 is merged, from the new `main`.

- [ ] 1.1 The unit `agents/share-improvement` in `internal/strand/agents.go`: tests for its files, for who should have it, and that it needs no import or hook
- [ ] 1.2 `check-shared-files.sh` knows the unit; its test and `TestSharedFilesHook_knowsEveryUnit` pass
- [ ] 1.3 A test in `internal/cli` that every `frip <command>` in `.agents/rules/` and `.agents/skills/` is a command frip has
- [ ] 1.4 The skill with its link in `.claude/skills/`, and the line in `common.md`, as in the design
- [ ] 1.5 Try the skill in a copy of `music-tools`, with the scroll position as the lesson: once without `agents/htmx`, and once with it. The agent gets no other explanation of frip. Push nothing. Correct the text where the agent goes wrong
- [ ] 1.6 User guide: the table in "Agent setup", and "Improve something once and copy it everywhere" starts with the skill
- [ ] 1.7 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the rollout in the design.
