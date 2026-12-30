# Tasks

Test first (see the `tdd` skill).

## 1. Blocks (`internal/strand`)

- [ ] 1.1 Take a block out of a text, with its place and indentation, or say what is wrong with its markers; table tests, with CRLF
- [ ] 1.2 Put a block into a text: replace one, at the top, or below `repos:`; tests that every other byte is the same
- [ ] 1.3 Units that belong to the repository, in a strand of components; tests with `ruff` and `golangci-lint` unchanged
- [ ] 1.4 The two rows, with `Units`, `Expected` and `Main`; tests for each scenario of the strand's requirements

## 2. The commands

- [ ] 2.1 `status`: fingerprints of blocks, missing units under `.`, broken markers
- [ ] 2.2 `adopt`: the block as the version's content
- [ ] 2.3 `setup`: the block in a file that is there, a new file, and the text about duplicates
- [ ] 2.4 `update`: the merge of the block, and conflicts with the line in the whole file

## 3. The first blocks

- [ ] 3.1 fripouille's `.gitignore` and `.pre-commit-config.yaml`, naming no repository. Check that the patterns match no committed file of any repository, and that `pre-commit run --all-files` passes
- [ ] 3.2 `check-shared-files.sh`: an edit to a file with a block gets a reminder that says which lines are shared; its tests

## 4. Documents and integration

- [ ] 4.1 User guide, glossary (**block**), the Architecture section
- [ ] 4.2 On copies of all repositories: set up, merge, change the block, update
- [ ] 4.3 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
