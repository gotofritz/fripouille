# Tasks

Test first (see the `tdd` skill). Needs `add-make-strand` built and
archived first.

## 1. Agents strand (`internal/strand/agents`)

- [ ] 1.1 Build the rules table (root folders, root files, anywhere names, Copilot globs) and `Includes`, and register it in `strand.All()`; verify a table test covers every `strand-agents` include scenario and at least one path per vendor
- [ ] 1.2 Add the excludes (`.local.` files, Aider history and cache, cache/tmp/logs/sessions/history folders in vendor folders), checked first; verify tests for both exclude scenarios
- [ ] 1.3 Check that no path is claimed by both the agents and the github strand; verify with a fixture holding both strands' files
- [ ] 1.4 Add the `tdd` survey fixture (same skill in two projects, different in a third); verify `by_strand.agents` shows two variants and that `--agents` selects only this strand

## 2. Docs and integration

- [ ] 2.1 Mention the agents strand and its vendor list in `README.md`; verify it matches the table
- [ ] 2.2 Run `make check-ci` and verify it passes

## Workflow follow-up

- Archive the change (`/openspec-archive-change`) in the same PR, then mark the PR ready for review.
