# Design

## Context

- A component's tags in `.fripouille.yml` have the names of agents units, because a tag exists only while a unit is for it. So an agent can tell that a shared rule is missing without frip: `tags: [htmx]` and no `agents/htmx` under `synced`. The same goes for languages.
- `frip adopt` refuses a unit that the repository has not recorded and that differs from the store's latest version. So a lesson cannot be written into a file copied or made by hand: `frip update` has to add the file first.
- An agent in a cloud session has neither `frip` nor the store. The skill works from the repository's files alone.

## Decisions

- **A unit of its own, not part of `agents/common`.** It is one row in the table, a repository can do without it, and a new version of the skill is not a new version of the rules.
- **Asking for the skill is the agreement** to change the shared file that `common.md` requires. When the agent has the idea itself, it proposes it first, as now.
- **The commands also go in the pull request's description**, because the merge can come long after the conversation.
- **The names of units are not listed in the skill**, which would be a second copy of the table in `agents.go`. The agent reads `synced` and the tags.
- **A test checks the commands.** #123 removed `frip setup`, which a shared rule named. A test in `internal/cli` finds each `frip <command>` in the shared rules and skills, and fails when there is no such command.

## The skill

The text to review. The implementation uses it as it is here.

`````markdown
---
name: share-improvement
description: >
  Share what was learned in this repository with every repository frip manages.
  Use for /share-improvement, "every repository should get this", "share this
  rule", or once the user agrees to your proposal to change a shared file.
---

Turn a lesson from this session into a change to a shared file, in a pull
request here. frip copies it to the other repositories after the merge. You need
neither frip nor its repository.

If the user asked for this, they agreed to the change to the shared file. If it
is your own idea, propose it in one sentence and wait.

## 1. Find the lesson

Take it from the conversation and the diff. Don't ask the user to explain it
again. Ask only when there are several and you can't tell which one they mean.

## 2. Choose the file

| The lesson is about | File | Unit |
|---|---|---|
| a language or framework | `.agents/rules/<name>.md` | `agents/<name>` |
| how agents work in any repository | `.agents/rules/common.md` | `agents/common` |
| a skill or hook | its own file | the `agents/` unit it belongs to |
| a make target | `mk/<name>.mk` | `make/<name>` |
| a linter, CI or another shared file | that file | its key under `synced` |

`.fripouille.yml` lists the shared files this repository has under `synced`, and
its frameworks under `tags`. Use the narrowest file that fits: a lesson about
HTMX goes in `htmx.md`, not in the rule for the language.

**It is missing** when the language or tag is there and its unit is not under
`synced`. Don't write the file or copy it from elsewhere: frip would refuse it.
Ask the user to run this here and merge the pull request it opens:

```bash
frip update agents <name> --pr
```

Carry on with the rest of your work. Once it is merged, merge the default branch
into yours, add the line `@.agents/rules/<name>.md` to `AGENTS.md` if it is not
there, and go on with step 3.

**No shared file fits** when nothing like it exists for that subject. Put the
lesson in this repository's `AGENTS.md`, and tell the user that sharing it needs
a new unit in frip.

## 3. Write it

- Read the whole file first. Change a line that is nearly right, rather than add
  another.
- Say what to do, and why if that is not obvious. One or two lines in a rule.
- Make it true in every repository that has the file. Name no repository, and
  none of its files, classes or functions.
- What is true only here goes in this repository's `AGENTS.md`.

> In this repository: `_log.html` loses `#log-list`'s scrollTop after a delete.
>
> Shared: A swap keeps the user's place. When it replaces a scrolling list,
> restore the scroll position, or swap only the row that changed.

## 4. Put it in a pull request

Use the one in progress, if the lesson comes from it. Otherwise open one of its
own. Add to its description:

````text
## After the merge

Shared with every repository: <unit>, <the lesson in one sentence>.

1. Here: `git switch <default branch> && git pull && frip adopt <strand> <name> --pr`
2. When that is merged, in the folder with all the repositories: `frip update --pr`
````

## 5. Tell the user

Give them the new text, the pull request and the two commands, with the names
filled in. If `frip adopt` says to update first, this repository was behind: run
`frip update <strand> <name> --pr`, merge it, and adopt again.

Don't run `frip adopt` or `frip update` yourself: they change every repository.
`````

And in `common.md`, in place of the line that starts "An improvement that every repository should get":

```markdown
- An improvement that every repository should get: propose it to the user. If they agree, or ask for it themselves, use the `share-improvement` skill (`.agents/skills/share-improvement/SKILL.md`).
```

## Risks

- **The agent writes a rule that is too specific.** The user sees the text in the pull request, and `frip adopt --pr` shows the difference again before it asks.
- **A repository gets the new `common.md` without the skill.** Only if it lists the skill under `not_needed`: `frip update` brings both.

## Rollout

After the merge, with the new `frip` installed:

1. In fripouille: `git pull && frip adopt agents/common agents/share-improvement --pr`
2. When that is merged, in the root: `frip update --pr`. This also gives `music-tools` its `agents/htmx`.
3. In `music-tools`, `/share-improvement` for the scroll position.
