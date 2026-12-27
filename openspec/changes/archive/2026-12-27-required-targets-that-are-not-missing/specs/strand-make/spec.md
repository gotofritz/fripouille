# Spec Delta

## MODIFIED Requirements

### Requirement: Makefiles are only read
The make strand SHALL read Makefiles as plain text and SHALL NOT run `make` or expand variables. It SHALL NOT follow `include` directives, except to a shared include in a folder above the component. Targets come only from the text of the strand's own files.

#### Scenario: Include of a missing file
- **WHEN** an instance's `Makefile` contains `include does-not-exist.mk`
- **THEN** `frip status` lists `Makefile` and reports no error

## ADDED Requirements

### Requirement: Shared includes from a folder above
When a component's Makefile has an `include` line whose path, read from the component's folder, is a shared include of a folder above it in the same instance, the targets of that include SHALL be read as the component's shared targets. An include above that no line names SHALL NOT count. The file and its unit SHALL still be listed only for the component that holds them.

#### Scenario: Required target from the root's include
- **WHEN** component `server` has a `Makefile` with `include ../mk/common.mk`, and the root's `mk/common.mk` defines `help`
- **THEN** `help` is listed for `server` with kind `shared` and file `../mk/common.mk`, and is not missing

#### Scenario: Include above that is not included
- **WHEN** the root has `mk/common.mk`, which defines `help`, and the `Makefile` of component `server` has no `include` line for it and no `help`
- **THEN** `help` is missing for `server`

#### Scenario: Own copy of a target from above
- **WHEN** component `server` includes `../mk/common.mk`, which defines `help`, and defines `help` in its own `Makefile`
- **THEN** `help` is reported from `Makefile`, the overrides of `server` list `help` with the include `common`, and there is no warning

#### Scenario: Files and units stay where they are
- **WHEN** component `server` includes `../mk/common.mk`
- **THEN** neither the files nor the units of `server` list it
