## Context

`internal/add` plans the files of the units to add. For the agents strand, `wiringStarters` writes a first `AGENTS.md` when there is none. Otherwise it asks the strand's `Gaps` what the file lacks and puts the lines in `Plan.Leave`, which makes `LeaveOpen` keep the pull request open.

The `AGENTS.md` of every repository has its imports as one run of lines, `@.agents/rules/<name>.md`, near the top.

## Goals / Non-Goals

**Goals:** a rule that frip adds is read by agents as soon as the pull request is merged, with no step for the user.

**Non-Goals:** rewriting or sorting `AGENTS.md`, taking out text that repeats a rule, removing imports, editing JSON or a `Makefile`.

## Decisions

- **The new lines go below the first run of imports**, in the order of `Gaps`. A run is consecutive lines that are an import of a file in `.agents/rules/`, which may start with `- `, as `Gaps` already accepts. The new lines copy the last one's indent, `- ` and line ending. The first run, because a later one may be an example in the text. Sorting was rejected: it changes lines that frip did not add.
- **No run means no edit.** frip would have to guess where in someone's text the imports go, so this stays as it is today. So does a link: writing would replace it or change another file.
- **Only the rules added now.** This is what `wiringStarters` handles already. An import that is missing for an older rule may have been taken out on purpose, and `frip status` names it.
- **It does not keep the pull request open.** The line is needed for the rule to count, the repository's own text wins over a shared rule, and the checks still run. The alternative, leaving it open for a look, is the step that was missed five times.
- **The plan lists the lines**, as `adds @.agents/rules/cli.md to AGENTS.md`, in the terminal, the commit and the description, which also says to take out what the rules now repeat, when the user gets to it.
- **The edit is a pure function in `internal/strand`**, next to `Gaps`, with an optional interface for the planner to ask for. `internal/add` does not learn what an import looks like.

## Risks / Trade-offs

- [The own text contradicts a new rule, and nobody looked before the merge] → the own text wins, by the line that stands above the imports; the description says to look.
- [The first run is inside an example] → only when the example comes before the real imports. `frip status` takes such a line for an import too.
