# Say when a repository's copy is behind GitHub, and pull it

## Why

After a rollout that was merged on GitHub, `frip status` listed 14 of 15 repositories as behind or missing units. The local copies had not been pulled; on fresh copies only 2 repositories had issues. Nothing in the report said so (#72). Pull requests opened with `--pr` make this normal: they change GitHub and never the local copy.

## What Changes

- `frip status` asks GitHub for the latest commit of each instance's default branch. When the copy lacks it, that is the instance's first issue: `behind GitHub: main has newer commits`. One warning gives the number of such repositories and suggests `frip status --pull`.
- `frip status --pull` pulls the default branch of each copy that is behind, then reports. It only moves the branch forward (a fast-forward), so nothing of the user's is merged, moved or lost.
- It leaves a copy alone, with a warning that says why, when it has unsaved changes, when its branch has commits that GitHub does not, or when it is on another branch. The others are still pulled.
- `frip status` now runs `gh` for every strand, `--make` included, because an old copy misleads for all of them.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `status`: reports copies that are behind GitHub, and can pull them with `--pull`.

## Impact

- `internal/ghx`: a question for a branch's latest commit. `internal/gitx`: whether a commit is in the copy's history, and a pull of its own type, apart from `Writer`. A new package, `internal/refresh`, decides which copies to pull. `internal/status` and `internal/cli`.
- The architecture rule that frip never changes a user's checkout gets one exception, `--pull`: AGENTS.md says so.
- User guide and glossary. No change to the hub, `.fripouille.yml` or the other commands.
- PR #71 (`frip adopt --pr`) touches the same paragraphs of AGENTS.md and the same user guide, but no code this needs. Whichever merges second takes in the other.
