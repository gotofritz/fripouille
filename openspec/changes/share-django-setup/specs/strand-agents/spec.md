## MODIFIED Requirements

### Requirement: Agents units
The agents units SHALL be `common`, `go`, `python`, `rust`, `swift`, `typescript`, `cli`, `django`, `tdd`, `openspec`, `troglodyte`, `ponytail` and `deai`, held by component `.` for the whole instance. A unit SHALL be its rule `.agents/rules/<name>.md`, its skills in `.agents/skills/` with their links in `.claude/skills/`, and its hooks in `.claude/hooks/`, where it has them. An instance SHALL have a unit when it has its rule or, for one without a rule, the `SKILL.md` of its name.

#### Scenario: Skill with its rule and hook
- **WHEN** an instance has `.agents/rules/tdd.md`, `.agents/skills/tdd/SKILL.md`, `.agents/skills/tdd/references/more.md`, the link `.claude/skills/tdd` and `.claude/hooks/check-tdd.sh`
- **THEN** all five belong to the unit `agents/tdd`

#### Scenario: Hook without a skill
- **WHEN** an instance has `.agents/rules/common.md` and `.claude/hooks/check-branch-name.sh`
- **THEN** both belong to the unit `agents/common`

#### Scenario: Skill of the repository
- **WHEN** `luthor` has `.claude/skills/next-priority-issue/SKILL.md`
- **THEN** the file belongs to no unit

#### Scenario: Status line
- **WHEN** an instance has `.claude/hooks/troglodyte-statusline.sh`
- **THEN** the file belongs to no unit

### Requirement: Missing agents units
`frip status` SHALL list an agents unit as missing, under component `.`, from every instance that should have it, does not, and does not declare it under `not_needed`, when the hub has a version of it. An instance should have a unit named after a language when one of its components is in that language, `cli` when the function of one is `cli`, `django` when the function of one is `django-app`, and every other unit always.

#### Scenario: Language and function
- **WHEN** the hub has versions of every agents unit, and `timbuktu` has one component, in Go with the function `cli`, and none of the units
- **THEN** `go` and `cli` are among the units it is missing, and `python` is not

#### Scenario: Two languages
- **WHEN** the hub has versions of every agents unit, and `nutrisho` has a component in Python, one in TypeScript, and none of the units
- **THEN** `python` and `typescript` are among the units it is missing, and `rust` is not

#### Scenario: Declared function
- **WHEN** `miyagi`'s component `.` is declared `unknown`, and nothing in its files tells its function
- **THEN** `cli` is not listed as missing

#### Scenario: Not needed
- **WHEN** `gotofritz.github.io` declares `not_needed: { .: [agents/tdd] }`
- **THEN** `tdd` is not listed as missing from it

#### Scenario: Django app
- **WHEN** the hub has versions of every agents unit, `crm-jobs` has a component in Python with the function `django-app`, `yarkie` has one in Python with the function `unknown`, and neither has any of the units
- **THEN** `django` is among the units `crm-jobs` is missing, and not among those `yarkie` is missing
