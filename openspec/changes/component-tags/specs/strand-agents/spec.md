## ADDED Requirements

### Requirement: Agents units reported as missing
`frip status` SHALL list an agents unit as missing, under component `.`, from every instance that should have it, does not, and does not declare it under `not_needed`, when the hub has a version of it. "Who should have which agents unit" says which units an instance should have.

#### Scenario: Language and tag
- **WHEN** the hub has versions of every agents unit, and `timbuktu` has one component, in Go with the tag `cli`, and none of the units
- **THEN** `go` and `cli` are among the units it is missing, and `python` is not

#### Scenario: Two languages
- **WHEN** the hub has versions of every agents unit, and `nutrisho` has a component in Python, one in TypeScript, and none of the units
- **THEN** `python` and `typescript` are among the units it is missing, and `rust` is not

#### Scenario: Nothing declared
- **WHEN** `miyagi`'s component `.` is declared `{}`, and nothing in its files gives it a tag
- **THEN** `cli` is not listed as missing

#### Scenario: Not needed
- **WHEN** `gotofritz.github.io` declares `not_needed: { .: [agents/tdd] }`
- **THEN** `tdd` is not listed as missing from it

#### Scenario: Django app
- **WHEN** the hub has versions of every agents unit, `crm-jobs` has a component in Python with the tag `django`, `yarkie` has one in Python without tags, and neither has any of the units
- **THEN** `django` is among the units `crm-jobs` is missing, and not among those `yarkie` is missing

## REMOVED Requirements

### Requirement: Missing agents units
**Reason**: components have tags in place of one function.
**Migration**: see "Agents units reported as missing".

## MODIFIED Requirements

### Requirement: Agents units
The agents units, held by component `.` for the whole instance, SHALL be `common`, `go`, `python`, `rust`, `swift`, `typescript`, `cli`, `django`, `fastapi`, `starlette`, `htmx`, `browser-extension`, `tdd`, `openspec`, `troglodyte`, `ponytail` and `deai`. A unit SHALL be its rule `.agents/rules/<name>.md` and, where it has them, its skills in `.agents/skills/` with their links in `.claude/skills/`, and its hooks in `.claude/hooks/`. Its rule makes it exist or, without one, its `SKILL.md`.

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

### Requirement: Who should have which agents unit
An instance SHALL be expected to have a unit named after a language when one of its components is in that language, and each of the units `cli`, `django`, `fastapi`, `starlette`, `htmx` and `browser-extension` when one of its components has the tag of that name. It SHALL be expected to have every other unit always.

#### Scenario: FastAPI app
- **WHEN** the hub has versions of every agents unit, and `music-tools` has one component, in Python and declared with the tags `fastapi`, `starlette` and `htmx`, and none of the units
- **THEN** `fastapi`, `starlette`, `htmx` and `python` are among the units it is missing, and `django` is not

#### Scenario: Command line with a web page
- **WHEN** the hub has versions of every agents unit, and `miyagi` has one component, in Python and declared with the tags `cli`, `starlette` and `htmx`, and none of the units
- **THEN** `cli`, `starlette`, `htmx` and `python` are among the units it is missing, and neither `django` nor `fastapi` is

#### Scenario: Browser extension
- **WHEN** the hub has versions of every agents unit, `anklipper` has a component in TypeScript with `wxt.config.ts`, `site` has one in TypeScript without tags, and neither has any of the units
- **THEN** `browser-extension` is among the units `anklipper` is missing, and not among those `site` is missing
