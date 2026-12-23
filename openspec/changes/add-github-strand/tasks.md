# Tasks

Test first (see the `tdd` skill). Needs `add-make-strand` built and
archived first. No design document: this strand follows the pattern
`add-make-strand` sets.

## 1. GitHub strand (`internal/strand/github`)

- [ ] 1.1 Implement `Includes` for workflows, local actions, Dependabot, pull request templates, issue templates and `CODEOWNERS` under the root `.github/` only, case-insensitive where the spec says so, and register it in `strand.All()`; verify a table test covers every `strand-github` scenario
- [ ] 1.2 Add a survey fixture where the same workflow differs between two projects; verify `by_strand.github` shows two variants and that `--github` selects only this strand

## 2. Docs and integration

- [ ] 2.1 Mention the github strand in `README.md`; verify the example output matches
- [ ] 2.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
