# Design

## Context

`strand.Block.Text` works the block out from a `strand.Repository`, the repository as it will be. `internal/update` calls it for every strand after the other units (`planComputed`). `internal/setup` calls it only for the units of its own strand that are missing (`addAllComputed`), so a setup of another strand, or of tooling where the block is there already, never looks at it.

## Goals / Non-Goals

**Goals:** after the merge of a setup, `frip status` does not list `tooling/dependabot` as `behind` because of it.

**Non-Goals:**

- Adding the block from another strand. The first one may ask the user to delete entries of their own, which belongs in `frip setup tooling`.
- `frip adopt` and `frip discover`. They add no files, and a unit that is adopted usually started in that repository, so its block stays the same.

## Decisions

- **The last step of the files planner, for every strand.** Once all components are done and something is on the branch, frip works out each computed block that the repository has. If the block differs from the one there, it goes on the branch too. `strand.Held` decides whether the block is there, as in `update`, so a file with broken markers or named `dependabot.yaml` is left alone.
- **Never on its own.** A setup with nothing to add says so, even when the block is behind. Correcting it is what `frip update` is for.
- **All of the block is right afterwards**, also when it was behind before for another reason. Writing only the lines this setup causes would need a second way to work the block out, and leave a block that is still wrong.
- **It is not a reason to leave the pull request open.** Today a block that is written into a user's file is (`filesPlanner.blocks`), because the user should take out what it repeats. This one was there before, and nothing outside the markers changes, so it is kept in a list of its own.
- **`update` and `setup` share one function** for working out a block that is there. Neither imports the other, so it goes below both, in `internal/scan`, beside `Located.Repository`.

## Risks / Trade-offs

- [Two setups of different strands are open at once, and both change the block] → The second one to merge has a conflict, or leaves the block behind. Before, the block was always behind. `frip status` still says so, and `frip update` corrects it.
