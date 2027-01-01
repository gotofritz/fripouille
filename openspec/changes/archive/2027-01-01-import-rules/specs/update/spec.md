## MODIFIED Requirements

### Requirement: First files
With a unit it adds, `frip update` SHALL add a first version of each file of the repository's own that the unit works through and that is not there, and never change one that is, but SHALL print the lines it lacks. The imports of an `AGENTS.md` are the exception: `frip update` adds them, as the agents strand says. A first `Makefile` SHALL have an `include` line for each unit, also those in a folder above, and above them a commented line for every setting an include cannot do without.

#### Scenario: Setting needed
- **WHEN** `mk/go.mk` has `BIN ?= $(error BIN is not set...)` and there is no `Makefile`
- **THEN** the new `Makefile` has a commented `BIN` line above `include mk/go.mk`

#### Scenario: Makefile there
- **WHEN** `anklipper` has a `Makefile` without `include mk/common.mk` and gets `make/common`
- **THEN** its `Makefile` is unchanged and frip prints that line

#### Scenario: Include from above
- **WHEN** the top folder has `mk/common.mk`, and the Python component `tools` has no `Makefile` and no `mk/`
- **THEN** the first `Makefile` of `tools` has `include ../mk/common.mk` and `include mk/python.mk`, and `tools` gets no `mk/common.mk`

### Requirement: Merging an update that adds
With `--pr`, frip SHALL leave a pull request open, and say why, when it adds a first file, puts a block in a file without one, replaces or removes a file that was not recorded, or leaves something for the user to do. Adding units, `not_needed` entries or imports in `AGENTS.md`, and writing the block of `tooling/dependabot` again SHALL NOT keep it open.

#### Scenario: Only shared files
- **WHEN** a pull request updates one unit and adds another that needs nothing else, and `main` requires the check `qa`
- **THEN** it merges by itself after `qa` succeeds

#### Scenario: First Makefile
- **WHEN** an update adds a first `Makefile`
- **THEN** the pull request stays open, and frip says that the `Makefile` is for the user to look at

#### Scenario: First block
- **WHEN** an update puts the block of `tooling/gitignore` in a `.gitignore` without it
- **THEN** the pull request stays open, as the user may have the same lines above or below

#### Scenario: Import in AGENTS.md
- **WHEN** an update adds `agents/cli` and its import in `AGENTS.md`, nothing else is left to do, and `main` requires the check `qa`
- **THEN** the pull request merges by itself after `qa` succeeds
