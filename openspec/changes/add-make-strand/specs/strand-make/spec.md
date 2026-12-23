# Spec Delta

## Purpose

The make strand tells `frip status` which files in an instance are Makefiles, so
Makefile setups can be compared across repositories.

## ADDED Requirements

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
The make strand SHALL read Makefiles as plain bytes and SHALL NOT run `make`, expand variables or follow `include` directives.

#### Scenario: Include of a missing file
- **WHEN** an instance's `Makefile` contains `include does-not-exist.mk`
- **THEN** `frip status` lists `Makefile` and reports no error
