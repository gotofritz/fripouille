# Tasks

Each task starts with its failing tests.

## 1. Includes from a folder above (#28)

- [ ] 1.1 Find the shared includes that a Makefile names in folders above, with the reading of `include` lines shared with `setup`; verify with unit tests in `internal/strand`
- [ ] 1.2 Read their targets as the component's shared ones in `status`; verify the scenarios of "Shared includes from a folder above"
- [ ] 1.3 User guide: which targets a component has; verify the text against `frip status --verbose` on nutrisho

## 2. Required targets under not_needed (#73)

- [ ] 2.1 Recognise the keys of required targets, and warn about the others; verify the scenarios "Required target declared", "Target that is not required" and "Misspelt unit", and that no key is both a unit and a target
- [ ] 2.2 Leave declared targets out of what is missing, list them under `not_needed`, and warn when they are there; verify the scenarios of "Required targets not needed in status" and "Declared target that is there"
- [ ] 2.3 User guide (the instance file), glossary (**not needed**) and AGENTS.md; verify the example in the guide gives no warning

## 3. Together

- [ ] 3.1 Run `make qa`, and `frip status` on nutrisho and on gotofritz.github.io with the entry added; verify that neither has an issue about targets

## Workflow follow-up

- Archive the change in the same PR and mark it ready.
- After the release: a pull request in gotofritz.github.io that adds `make/test` to `not_needed`.
