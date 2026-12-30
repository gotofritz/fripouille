# Tasks

## 1. Hook

- [x] 1.1 Change the cases in `.claude/hooks/test-check-shared-files.sh` and `TestSharedFilesHook_knowsEveryUnit` to expect a reminder, see them fail, then change the hook and take out its branch check; `make test-hooks` passes
- [x] 1.2 Check in Claude Code's documentation that `additionalContext` alone reaches the agent, with the tool's result. Not tried in a session: the container had no signed-in Claude Code (see the follow-up)

## 2. Texts

- [x] 2.1 The two points in `.agents/rules/common.md`, and the headers of `mk/common.mk` and `mk/go.mk`
- [x] 2.2 `AGENTS.md`, and the user guide's Agent setup and "Improve something once and copy it everywhere"; no text still asks for a `frip-` branch

## 3. Integration

- [x] 3.1 `make qa` and `openspec validate --all --strict` pass

## Workflow follow-up

- In the first session after the merge: an edit to `mk/go.mk` goes through, and the agent sees the reminder
- After the merge: the migration plan in the design
