# Spec Delta

## Purpose

The make strand tells the survey which files in a project are Makefiles, so
Makefile setups can be compared across repositories.

## ADDED Requirements

### Requirement: Make strand flag
`frip survey --make` SHALL survey the make strand. Combined with other strand flags, it SHALL survey the strands named.

#### Scenario: Make only
- **WHEN** the user runs `frip survey --make`
- **THEN** the report's `strands` is `[make]`

### Requirement: Makefile files
The make strand SHALL include every file named `Makefile`, `makefile` or `GNUmakefile`, and every file ending in `.mk`, anywhere in the project outside the directories the survey skips.

#### Scenario: Root Makefile and include
- **WHEN** a project has `Makefile` and `mk/go.mk`
- **THEN** its `make` strand lists both files

#### Scenario: Similar names are not Makefiles
- **WHEN** a project has `Makefile.bak` and `docs/makefiles.md`
- **THEN** neither file is listed under the `make` strand

### Requirement: Makefiles are only read
The make strand SHALL read Makefiles as plain bytes and SHALL NOT run `make`, expand variables or follow `include` directives.

#### Scenario: Include of a missing file
- **WHEN** a project's `Makefile` contains `include does-not-exist.mk`
- **THEN** the survey lists `Makefile` and reports no error
