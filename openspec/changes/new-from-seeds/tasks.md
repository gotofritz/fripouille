# Tasks

Test first (see the `tdd` skill).

## 1. Seeds

- [ ] 1.1 `seeds` in `internal/instance`, with warnings; tests for both scenarios
- [ ] 1.2 Finding seeds over the hub's instances: names, two with the same name, an instance whose folder is gone
- [ ] 1.3 Reading a seed from the head commit: links, files that can be run, binary files, uncommitted changes
- [ ] 1.4 Refusing one that reaches outside its folder, by a `Makefile` or a link

## 2. The new files, as pure functions

- [ ] 2.1 The name: the rule, and its four styles
- [ ] 2.2 Replacing it in paths and texts; a test for each scenario, and one that no style of `seed-app` is left
- [ ] 2.3 Leaving out the units the seed holds, blocks included
- [ ] 2.4 The first `.fripouille.yml`: components and `not_needed`, with paths from the seed's folder

## 3. The repository

- [ ] 3.1 `internal/gitx`: a new repository, a first commit without a parent that keeps which files can be run, and its checkout; never in a folder that is a repository already
- [ ] 3.2 `internal/setup`: every strand for one repository, each on top of the one before, without units that need something on GitHub; `frip setup` itself unchanged
- [ ] 3.3 Building in a hidden folder and renaming it; tests that a failure at each step, and an interrupt, leave nothing
- [ ] 3.4 The hub entry, with `root_subpath`, and a hub that cannot be written

## 4. The command

- [ ] 4.1 `frip new` in `cli`: the list, the result, the lines left for the user, the commands for GitHub; help that says what it changes
- [ ] 4.2 Each refusal, with a message that says what to do

## 5. Integration

- [ ] 5.1 End to end with a small Go seed and a small Python one: one commit, no changes, no unit missing in `frip status` but `github/settings`, no network
- [ ] 5.2 By hand, on copies: a Python and a Go seed with the units of the real repositories, and `make qa` in what comes out
- [ ] 5.3 User guide ("Seed a new repository", the command, `seeds` in the instance file), glossary (seed), Architecture in `AGENTS.md`; check each command shown against the built `frip`
- [ ] 5.4 `make qa`

## Workflow follow-up

- Archive the change in the same pull request, then mark it ready.
- After the merge: the migration plan in the design.
