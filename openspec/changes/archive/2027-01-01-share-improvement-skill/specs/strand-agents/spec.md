## MODIFIED Requirements

### Requirement: Agents units
The agents units, held by component `.` for the whole instance, SHALL be `common`, `go`, `python`, `rust`, `swift`, `typescript`, `cli`, `django`, `fastapi`, `starlette`, `htmx`, `browser-extension`, `tdd`, `openspec`, `troglodyte`, `ponytail`, `deai` and `share-improvement`. A unit SHALL be its rule `.agents/rules/<name>.md` and, where it has them, its skills in `.agents/skills/` with their links in `.claude/skills/`, and its hooks in `.claude/hooks/`. Its rule makes it exist or, without one, its `SKILL.md`.

#### Scenario: Skill with its rule and hook
- **WHEN** an instance has `.agents/rules/tdd.md`, `.agents/skills/tdd/SKILL.md`, `.agents/skills/tdd/references/more.md`, the link `.claude/skills/tdd` and `.claude/hooks/check-tdd.sh`
- **THEN** all five belong to the unit `agents/tdd`

#### Scenario: Hook without a skill
- **WHEN** an instance has `.agents/rules/common.md` and `.claude/hooks/check-branch-name.sh`
- **THEN** both belong to the unit `agents/common`

#### Scenario: Skill without a rule
- **WHEN** an instance has `.agents/skills/share-improvement/SKILL.md` and the link `.claude/skills/share-improvement`
- **THEN** both belong to the unit `agents/share-improvement`, and no issue asks for an import or a hook

#### Scenario: Skill of the repository
- **WHEN** `luthor` has `.claude/skills/next-priority-issue/SKILL.md`
- **THEN** the file belongs to no unit

#### Scenario: Status line
- **WHEN** an instance has `.claude/hooks/troglodyte-statusline.sh`
- **THEN** the file belongs to no unit
