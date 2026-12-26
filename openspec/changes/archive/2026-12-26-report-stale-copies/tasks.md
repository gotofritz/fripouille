# Tasks

## 1. Report copies behind GitHub

- [x] 1.1 `ghx`: the latest commit of a branch, tests first with the fake `gh`
- [x] 1.2 `gitx.Runner`: whether `HEAD` includes a commit, for one the copy has, lacks, and has never seen
- [x] 1.3 `status`: `copy` with its state and branches in the verbose report, for every strand, asking for each repository's default branch once
- [x] 1.4 The issue, first in the summary, and one warning with the number of copies
- [x] 1.5 `unchecked` copies: one warning for a common cause, shared with the setup check; nothing for an instance with no GitHub `origin`

## 2. Pull

- [x] 2.1 `gitx.Puller`: fetch and fast-forward, no hooks, ignored files kept, tested on real repositories
- [x] 2.2 `internal/refresh`: which copies to pull, and the reason for each one left alone
- [x] 2.3 `frip status --pull`: pull, one line for each copy, then the report; warnings; inside an instance, only that one

## 3. Documents and checks

- [x] 3.1 AGENTS.md: the architecture section, with `refresh`, `Puller` and the exception for `--pull`
- [x] 3.2 User guide and glossary
- [x] 3.3 Every scenario has a test; `make qa` passes
- [x] 3.4 Archive the change
