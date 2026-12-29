# Block edits to shared files

## Why

An agent that works in a repository frip manages is told what not to touch, and not how to do things properly: that is only in frip's user guide. In music-tools, an agent put a setting below the `include` lines, and it was moved only once the user had given an agent the fripouille repository. What the repositories do say disagrees: `AGENTS.md` says not to edit `mk/`, and the header of `mk/common.mk` says "change it here". And nothing stops an agent that edits a shared file anyway: the next `frip status` reports it, after the merge.

## What Changes

- The shared rule `common.md` gets a section on the files frip shares: which they are, how to use the shared make targets, and what to do when a shared file should change. The text is in [design.md](design.md).
- A new hook in `agents/common`, `check-shared-files.sh`, refuses an edit to a shared file by Claude Code's `Write` and `Edit` tools, and says what to do instead.
- A shared file can be edited on a branch made for that, such as `chore-frip-make-python`, and on frip's own `frip/…` branches.
- The headers of `mk/common.mk` and `mk/go.mk` say the same as the rule.

After the merge, each repository gets the new version through `frip update --pr`, and a pull request that adds the hook to its `.claude/settings.json`. frip does not share that file. The headers of `mk/python.mk` and `mk/typescript.mk` change in miyagi and anklipper, where they start.

Not part of this:

- Edits made through shell commands, or by an agent other than Claude Code. The rule covers them, and `frip status` reports them.
- A check in each repository's CI: the store with the shared versions is only on the user's machine (#20).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-agents`: which edits the hook of `agents/common` refuses, and when it lets them through.

## Impact

- `.agents/rules/common.md`, `.claude/hooks/check-shared-files.sh` with its test, `.claude/settings.json`, `mk/common.mk` and `mk/go.mk` here.
- `internal/strand/agents.go`: one more hook in the row of `common`. `frip status` then names each repository whose settings do not run it.
- User guide: the agent setup, and "Improve something once and copy it everywhere".
