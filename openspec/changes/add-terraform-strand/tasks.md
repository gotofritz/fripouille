# Tasks

Test first (see the `tdd` skill). Needs `add-make-strand` built and
archived first. No design document: this strand follows the pattern
`add-make-strand` sets, plus the existing `DirReporter` hook.

## 1. Terraform strand (`internal/strand/terraform`)

- [ ] 1.1 Implement `Includes` for `*.tf`, `*.tf.json`, `*.tfvars` and `.terraform.lock.hcl`, and register it in `strand.All()`; verify a table test covers every `strand-terraform` path scenario
- [ ] 1.2 Implement `DirReporter` and fill `dirs` in the report; verify the two-configurations scenario
- [ ] 1.3 Add a survey fixture with the griot layout (`terraform/github/`) next to the `infra/` layout; verify both are found with the right `dirs` and that `--terraform` selects only this strand

## 2. Docs and integration

- [ ] 2.1 Mention the terraform strand in `README.md`; verify the example output matches
- [ ] 2.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
