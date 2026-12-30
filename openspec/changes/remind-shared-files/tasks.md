# Tasks

## 1. Hook

- [ ] 1.1 Change the cases in `.claude/hooks/test-check-shared-files.sh` and `TestSharedFilesHook_knowsEveryUnit` to expect a reminder, see them fail, then change the hook and take out its branch check; `make test-hooks` passes
- [ ] 1.2 Check in a Claude Code session that an edit to a shared file goes through and that the agent sees the reminder

## 2. Texts

- [ ] 2.1 The two points in `.agents/rules/common.md`, and the headers of `mk/common.mk` and `mk/go.mk`
- [ ] 2.2 `AGENTS.md`, and the user guide's Agent setup and "Improve something once and copy it everywhere"; no text still asks for a `frip-` branch

## 3. Integration

- [ ] 3.1 `make qa` and `openspec validate --all --strict` pass

## Workflow follow-up

- After the merge: the migration plan in the design
