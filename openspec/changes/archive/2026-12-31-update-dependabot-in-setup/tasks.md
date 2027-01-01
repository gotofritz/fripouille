# Tasks

Test first (see the `tdd` skill).

## 1. The planner

- [x] 1.1 Move what works out a block that is there from `internal/update` to `internal/scan`, with its tests, and no change in behaviour
- [x] 1.2 `internal/setup`: a setup of any strand writes the block again when its files change it, with and without `--pr`
- [x] 1.3 No block added where there is none, broken markers left alone, and nothing written when the setup adds nothing
- [x] 1.4 The pull request still merges by itself, and a pull request that only records `not_needed` does not change the block

## 2. What the user sees

- [x] 2.1 The question and the pull request's description say that the block is worked out again
- [x] 2.2 The Dependabot section of the user guide, and the Architecture section

## 3. Integration

- [x] 3.1 On a copy of a repository with the block and without `github/retry`: after `frip setup github` and the merge, `frip status` has no line about `dependabot`
- [x] 3.2 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
