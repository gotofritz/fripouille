# strand-make Specification

## Purpose

The make strand tells `frip status` which files in an instance are Makefiles
and splits them into targets, so each target can be compared across
repositories, and checked against the targets every project must have.

## Requirements

### Requirement: Make strand flag
`frip status --make` SHALL report the make strand. Combined with other strand flags, it SHALL report the strands named.

#### Scenario: Make only
- **WHEN** the user runs `frip status --make`
- **THEN** the report's `strands` is `[make]`

### Requirement: Makefile files
The make strand SHALL include every file named `Makefile`, `makefile` or `GNUmakefile`, and every file ending in `.mk`, anywhere in the instance outside the directories `frip status` skips.

#### Scenario: Root Makefile and include
- **WHEN** an instance has `Makefile` and `mk/go.mk`
- **THEN** its `make` strand lists both files

#### Scenario: Similar names are not Makefiles
- **WHEN** an instance has `Makefile.bak` and `docs/makefiles.md`
- **THEN** neither file is listed under the `make` strand

### Requirement: Makefiles are only read
The make strand SHALL read Makefiles as plain text and SHALL NOT run `make`, expand variables or follow `include` directives. Targets come only from the text of the strand's own files.

#### Scenario: Include of a missing file
- **WHEN** an instance's `Makefile` contains `include does-not-exist.mk`
- **THEN** `frip status` lists `Makefile` and reports no error

### Requirement: Makefile targets
The make strand SHALL split each Makefile into targets. A target SHALL be a rule line naming one or more targets (`name:` or `a b:`, not a variable assignment such as `:=`, `::=`, `?=` or `+=`), together with the recipe lines that follow it, the comment lines directly above it, and a `##` help comment on the rule line. Special targets (names starting with `.`) and pattern rules (names containing `%`) SHALL NOT be targets.

#### Scenario: Targets in one file
- **WHEN** a component's `Makefile` defines `test:` with a two-line recipe and `## Run tests` on the rule line, and `VERSION := 1.0`
- **THEN** the make strand lists target `test` from `Makefile`, and no target `VERSION`

#### Scenario: Special and pattern rules
- **WHEN** a `Makefile` has `.PHONY: test` and `%.o: %.c`
- **THEN** neither is a target

### Requirement: Targets of a component
The targets of a component SHALL be gathered from all its Makefiles, including `.mk` files, keyed by target name, so single-file and include layouts are read the same way. A target defined in more than one file of a component SHALL be reported with a warning naming both files, keeping the first in path order.

#### Scenario: Targets across includes
- **WHEN** a component's `Makefile` defines `help` and its `mk/go.mk` defines `test`
- **THEN** the component's targets are `help` from `Makefile` and `test` from `mk/go.mk`

#### Scenario: Target defined twice
- **WHEN** a component's `Makefile` and `mk/go.mk` both define `test`
- **THEN** a warning names both files, and `test` is reported from `Makefile`

### Requirement: Target fingerprint
Each target SHALL have its own fingerprint, over its rule line, recipe and comments, with CRLF and LF line endings and trailing whitespace treated as equal. Two components whose `test` targets are the same SHALL have the same `test` fingerprint even when the rest of their Makefiles differ.

#### Scenario: Same target, different files
- **WHEN** instances `api` and `worker` have the same `test` target but different `build` targets
- **THEN** their `test` targets have the same fingerprint and their `build` targets do not

### Requirement: Required targets
frip SHALL hold, in its code, a table of required targets. Each row SHALL name a target and the languages and functions it applies to, each list possibly `any`. A component SHALL require every target whose row matches one of its languages and its function. The first table SHALL require `help`, `qa`, `lint` and `test` for any language and function, and `install` for go, rust and swift components of any function. Targets with no matching row SHALL be `local`.

#### Scenario: Missing required target
- **WHEN** go cli component `api` has `help`, `lint` and `test` but no `qa` and no `install`
- **THEN** `frip status` reports `qa` and `install` as missing for `api/.`

#### Scenario: Language-specific target
- **WHEN** typescript spa component `yarkie/ui` has no `install` target
- **THEN** `install` is not reported missing for `yarkie/ui`

#### Scenario: Local target
- **WHEN** component `api` has a `seed-db` target that no row names
- **THEN** `seed-db` is listed for `api` as `local`

### Requirement: Targets compared like with like
Under `by_strand.make`, frip SHALL compare required targets only between components with the same languages and function, grouped as `<languages>/<function>` (languages in name order, joined with `+`), listing for each target its variants by fingerprint with the `instance/component` names in each, and for each required target the components missing it. Local targets SHALL be listed per instance only, never compared.

#### Scenario: Comparison per language and function
- **WHEN** go cli components `api/.` and `worker/.` have the same `test` target and typescript browser-extension component `anklipper/.` has a different one
- **THEN** `by_strand.make` has `go/cli` with one `test` variant listing `api/.` and `worker/.`, and `typescript/browser-extension` with `anklipper/.`'s `test`
