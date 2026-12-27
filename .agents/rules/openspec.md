# Specifications

Shared, and managed by frip: don't edit this file here.

- `openspec/specs/` says what the app does today
- `openspec/changes/` has what is proposed and not built yet
- `openspec/changes/archive/` has every built change with its reasoning. Read it
  only when asked why something is the way it is

## The change cycle: explore, propose, apply, archive

A change to what the app does starts as an OpenSpec change
(`openspec/changes/<name>/`: proposal, design, tasks, delta spec) and takes these
steps in this order. Use the skill for each, rather than doing its work by hand.
A user's "go", or answers to your questions, is not a reason to skip a step.

1. **Explore** (`/openspec-explore`): read the issue, the code and the specs, and
   report findings and open questions. No code, no OpenSpec files, no branch and
   no pull request. Asked to "explore" or "look at" an issue, stop here
2. **Propose** (`/openspec-propose`): write the proposal, delta spec, design and
   tasks. OpenSpec files and a **draft** pull request only: no code and no tests,
   in this step or in the same turn. Then **stop and wait for the user's review**
3. **Iterate** (`/openspec-update-change`) for as many rounds as the user wants,
   on the same branch and pull request. A changed requirement changes the spec
   first, never only the code
4. **Apply** (`/openspec-apply-change`), only once the user has accepted the
   proposal: tests first, then the code, ticking `tasks.md` as you go
5. **Archive** (`/openspec-archive-change`) in the pull request that builds the
   change, so that its scenarios are in `openspec/specs/`. Then mark the pull
   request **ready for review**. One with its change still in `openspec/changes/`
   stays a draft

About to write code for a change in behaviour with no accepted proposal? Go back
to step 1 or 2. A bug fix that makes the app do what its spec already says needs
no change: say so, and go to step 4.

- **One change for each pull request.** When the user changes their mind while it
  is open, update that change instead of adding a second one, also after it is
  built. If it is archived already, edit the archived change and the main specs
  together
- **Every scenario in `openspec/specs/` has at least one test**
- **Work left for later becomes an issue**, in the same turn, labelled
  `enhancement` or `bug`, with its number where it was left out. One that is only
  in a proposal or a chat gets lost
