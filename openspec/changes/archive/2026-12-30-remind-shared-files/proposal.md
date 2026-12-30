# Remind instead of refuse, for shared files

## Why

The hook `check-shared-files.sh` refuses every edit to a shared file, unless the branch has `frip-` after its type. The user finds that rule in the way, most of all here, where most shared files start: a change that touches a strand and a shared file needs two pull requests (#92 and #93). It protects little, since an agent can pick such a branch.

## What Changes

- The hook lets every edit through. For a shared file it tells the agent so, and where the repository's own changes go.
- Branch names no longer matter to it. `frip-` in a name means nothing special.
- `common.md` still says not to change a shared file as part of other work. A change the user agreed to can go in the pull request it belongs to.

Not part of this: `check-branch-name.sh` and `check-tdd.sh`, which still refuse.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-agents`: what the hook of `agents/common` does with an edit to a shared file.

## Impact

- `.claude/hooks/check-shared-files.sh`, its test, and `internal/strand/shared_files_hook_test.go`.
- `.agents/rules/common.md`, and the headers of `mk/common.mk` and `mk/go.mk`, which ask for a pull request of its own.
- `AGENTS.md` here, and the user guide: Agent setup, and "Improve something once and copy it everywhere".
- The other repositories get it with `frip update --pr`. Their `.claude/settings.json` stays as it is.
