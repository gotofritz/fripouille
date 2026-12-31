# Update Dependabot's block in every setup

## Why

`frip setup github --pr` gave `podcast-creator` the workflow `retry.yml`. After the merge, `frip status` said that `tooling/dependabot` was behind, and it took `frip update` and a second pull request to add one line: the block of `.github/dependabot.yml` lists the shared workflows, and only `frip update` and the first `frip setup tooling` work it out. One change to a repository should take one pull request, and a setup should not leave behind an issue that it caused.

## What Changes

- **A setup of any strand also writes the block of `tooling/dependabot` again**, when the repository has it and the files that the setup adds make it different. It goes in the same commit, and so in the same pull request.
- **The pull request still merges by itself** when that is all it does besides adding units. frip works the block out, so there is nothing in it for the user to look at.
- The question and the description of the pull request say so:

  ```text
  - adds github/retry version 2
  - works out the block of tooling/dependabot again
  ```

What stays as it is: a setup with nothing to add does not touch the block, a repository without the block gets it only from `frip setup tooling`, and `frip update` still corrects a block that is behind for another reason, such as a new component.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `setup`: a setup writes the computed block again, and still merges by itself.
- `strand-tooling`: when `frip status` lists the block as `behind`.

## Impact

- `internal/setup`: the files planner. `internal/update`: shares the code that works a block out again.
- The user guide's Dependabot section, and the Architecture section of `AGENTS.md`.
