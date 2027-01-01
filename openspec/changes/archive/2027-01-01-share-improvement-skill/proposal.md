# Add the share-improvement skill

## Why

A lesson is learned in one repository, such as "a list that HTMX swaps must keep its scroll position" in `music-tools`. Sharing it takes frip's vocabulary today: which file it belongs in, whether the repository has that file, and which commands to run after the merge. The agent there has the context but is told only that it may propose an improvement, so the user has to remember the rest, or explain the lesson again elsewhere.

## What Changes

- **New skill `share-improvement`**, in every repository. The user types `/share-improvement`, or says "every repository should get this", where the work is being done. The agent then:
  1. takes the lesson from the conversation and the diff, without asking for it again
  2. picks the shared file it belongs in
  3. writes it there as a general rule, in the pull request in progress or in one of its own
  4. ends with the exact `frip` commands to run after the merge
- **It assumes no knowledge of frip.** The skill says what frip is, which files are shared and how a change travels.
- **It handles a repository without that shared file**, such as `music-tools`, which has the tag `htmx` and not `agents/htmx`. It says which command adds the file, and goes on once that is merged.
- **New unit `agents/share-improvement`**, which holds the skill.
- **`common.md` points to the skill** in place of its own short version of the steps, so they are in one place.

Not part of this:

- Running `frip adopt` or `frip update`. They write to the store and open pull requests in every repository, so the user runs them.
- A new frip command. The ones there are enough.
- Making a new kind of unit. The skill says so when no shared file fits, and puts the lesson in the repository's own `AGENTS.md`.
- The HTMX scroll rule. It is the first use of the skill, in `music-tools`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `strand-agents`: one more unit, `share-improvement`, a skill without a rule or hook.

## Impact

- `.agents/skills/share-improvement/SKILL.md` with its link in `.claude/skills/`, and one line of `.agents/rules/common.md`.
- One row in `internal/strand/agents.go` and one in `check-shared-files.sh`.
- The user guide.
- Needs #123 first: the skill names `frip update` for a missing file, and both change the same lines of `common.md`.
