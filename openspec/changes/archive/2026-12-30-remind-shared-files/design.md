# Design

## Decisions

- **The hook answers with `additionalContext` and no `permissionDecision`.** Claude Code gives that text to the agent and otherwise handles the edit as usual. The alternative, `ask`, would leave an agent waiting while the user is away.
- **It stays a `PreToolUse` hook with the same file name.** So no repository has to change its `.claude/settings.json`.
- **It reminds at every edit.** To do it once for each session, the hook would have to keep state, to save a few lines.
- **It reminds on every branch**, also on `frip/…` ones. Without the exception the hook need not look at the branch at all.

The text the agent gets:

> mk/python.mk is shared between repositories by frip (make/python). [Where the repository's own changes go.] Change it only if the user agreed to a change for every repository. If they did not, undo this edit. See "Files shared through frip" in .agents/rules/common.md.

In `common.md`, the first and fourth points become:

```markdown
- Never change a shared file, or `synced`, unless the user agreed to that change.
- An improvement that every repository should get: propose it to the user. If they agree, make it in the PR it belongs to, or in one of its own, and name no repository in it. Tell them to run `frip adopt make python --pr` after the merge.
```

## Risks / Trade-offs

- [An agent ignores the reminder] → the edit shows in the pull request, and `frip status` reports the unit as `modified`.
- [`frip adopt` takes a shared file as it is on the default branch] → so an unwanted edit that was merged is shared only if the user adopts it.

## Migration Plan

1. Merge after #93, which adds two lines to the same hook.
2. `frip adopt agents/common make/common make/go --pr` here, then `frip update --pr` over every repository.
