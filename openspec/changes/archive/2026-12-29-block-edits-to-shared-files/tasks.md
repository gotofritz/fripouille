# Tasks

## 1. Hook

- [x] 1.1 Write `.claude/hooks/test-check-shared-files.sh` with a case for each scenario, see it fail, then write `check-shared-files.sh`; `make test-hooks` passes, also with `HOOK_BASH` set to bash 3.2
- [x] 1.2 Add a Go test that runs the hook on every `Scope` entry of every unit in every strand, and see it fail when a unit is taken out of the hook's table

## 2. Unit

- [x] 2.1 Test and add the hook to the row of `common` in `internal/strand/agents.go`: `frip status` names the script where the settings do not run it, and `frip setup agents` writes it in first settings
- [x] 2.2 Run the hook in this repository's `.claude/settings.json`; an edit to `mk/go.mk` on another branch is refused

## 3. Rule and headers

- [x] 3.1 Add the section in the design to `.agents/rules/common.md`
- [x] 3.2 Change the headers of `mk/common.mk` and `mk/go.mk`; `make help` prints what it did before
- [x] 3.3 Update `docs/user-guide.md` (Agent setup, Shared includes, "Improve something once and copy it everywhere") and `AGENTS.md`

## 4. Integration

- [x] 4.1 `make qa` and `openspec validate --all --strict` pass

## Workflow follow-up

- After the merge: `frip adopt agents/common make/common make/go --pr`, then `frip update --pr` over every repository
- One pull request in each of the other 14 repositories: the hook in `.claude/settings.json`, and `AGENTS.md` without what the rule says
- miyagi and anklipper: the header of `mk/python.mk` and of `mk/typescript.mk`, then `frip adopt`
