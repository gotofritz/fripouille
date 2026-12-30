# setup Delta

## MODIFIED Requirements

### Requirement: Setup of every repository
With `--pr` and a strand that has units belonging to the whole repository, `frip setup` SHALL cover every instance under the root when it is run outside an instance or with `--all`. For tooling, it SHALL then set up component `.` of each instance: its two blocks, and the units of its languages. The user chooses among them as "Choosing the repositories" says. `--all` SHALL be refused without `--pr`, for make, and together with `--component`, `--renew`, `--org` or `--workspace`.

#### Scenario: Ten lack the unit
- **WHEN** ten of 14 instances lack a unit of the github strand and the user runs `frip setup github --pr` in the root, leaves all ten ticked and agrees
- **THEN** those ten get a pull request, and the others are left alone

#### Scenario: Make
- **WHEN** the user runs `frip setup make --pr --all`
- **THEN** frip refuses and says to run it in one repository

#### Scenario: Tooling everywhere
- **WHEN** `nutrisho` has the components `server` and `extension` and neither block, and the user runs `frip setup tooling --pr` in the root
- **THEN** its pull request puts in the two blocks, and nothing in `server` or `extension`

### Requirement: Setting up tooling in one component
`frip setup tooling`, run inside an instance, SHALL work on the component holding the current folder, or `--component`, as for make. A unit that is a block belongs to component `.`: named, as in `frip setup tooling gitignore`, it SHALL be set up from any folder of the instance.

#### Scenario: Tooling of one component
- **WHEN** `nutrisho` has the components `server`, in Python, and `extension`, in TypeScript, and the user runs `frip setup tooling` in `server`
- **THEN** `server/ruff.shared.toml` is added, and nothing outside `server` but `.fripouille.yml` changes

#### Scenario: Block from inside a component
- **WHEN** the user runs `frip setup tooling gitignore` in `server`
- **THEN** the block goes in the repository's top `.gitignore`, and is recorded under `.`
