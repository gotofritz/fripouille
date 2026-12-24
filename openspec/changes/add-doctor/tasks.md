# Tasks

Every task is test first (`red -> green -> refactor`, see the `tdd`
skill). Apply after `add-unit-versions` is merged.

## 1. Doctor

- [ ] 1.1 Exempt `doctor` from the store check; verify the Doctor before init scenario
- [ ] 1.2 Add `frip doctor` printing the config, store, root and strands lines with `~/` paths; verify the Set up machine and Moved store scenarios
- [ ] 1.3 Report a missing store and a bad config on their own lines, print the rest, and exit non-zero; verify the Not initialised and Old root setting scenarios

## 2. Docs and integration

- [ ] 2.1 Add a Doctor section to the README and `doctor` to the glossary if it names commands
- [ ] 2.2 Run `make check-ci`, then archive the change
