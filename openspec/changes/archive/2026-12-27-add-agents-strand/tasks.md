# Tasks

Test first (see the `tdd` skill).

## 1. Links

- [x] 1.1 Read a link's target when a unit is adopted, store and fingerprint it as a link, and refuse one that is absolute or leaves the repository
- [x] 1.2 Write a link in `gitx.Writer`, also where a folder was; `update` compares links by target

## 2. The strand (`internal/strand`)

- [x] 2.1 Files of the strand, and the personal ones left out; a test that no path belongs to two strands
- [x] 2.2 The table of units, with the languages and functions each is for; `Place` gets the component's function
- [x] 2.3 `--agents` in `status`, `setup`, `adopt` and `update`

## 3. Wiring

- [x] 3.1 Find the imports missing from `AGENTS.md` and the hooks missing from `.claude/settings.json`, and report them in `status`
- [x] 3.2 Starters for `AGENTS.md`, `CLAUDE.md` and `.claude/settings.json`; lines to add in the output and the pull request's text

## 4. The first versions, in fripouille

- [x] 4.1 `common.md`, `tdd.md`, `openspec.md`, `go.md`, `python.md`, `rust.md`, `typescript.md` and `cli.md`, naming no repository
- [x] 4.2 `tdd` with no language in it, and a file for each of Go, Python, Rust, Swift and TypeScript, from the eight versions
- [x] 4.3 One `check-tdd.sh` for those languages, with the tests of the six versions; bash 3.2
- [x] 4.4 Skills moved to `.agents/skills/` with links; `ponytail` from griot, `deai` from gotofritz.github.io
- [x] 4.5 The status line and its reminder removed
- [x] 4.6 `AGENTS.md` reduced to what is about fripouille, with the imports

## 5. Docs and checks

- [x] 5.1 User guide (the strand, moving a repository over, a status line in the home folder), glossary, Architecture in `AGENTS.md`
- [x] 5.2 `make qa`
- [x] 5.3 Archive the change, then mark the pull request ready

## After the merge

- Adopt each unit, then move the repositories over in the design's order
