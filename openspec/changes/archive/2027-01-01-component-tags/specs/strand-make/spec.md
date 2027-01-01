## ADDED Requirements

### Requirement: Targets compared by language
Under `by_strand.make`, frip SHALL compare required targets only between components with the same languages, grouped by them (in name order, joined with `+`), listing for each target its variants by fingerprint with the `instance/component` names in each, and for each required target the components missing it. Local targets SHALL be listed per instance only, never compared.

#### Scenario: Comparison per language
- **WHEN** go components `api/.` and `worker/.` have the same `test` target, `api/.` with the tag `cli` and `worker/.` without tags, and typescript component `anklipper/.` has a different one
- **THEN** `by_strand.make` has `go` with one `test` variant listing `api/.` and `worker/.`, and `typescript` with `anklipper/.`'s `test`

## REMOVED Requirements

### Requirement: Targets compared like with like
**Reason**: components have tags in place of one function.
**Migration**: see "Targets compared by language".

## MODIFIED Requirements

### Requirement: Required targets
frip SHALL hold, in its code, a table of required targets, each row naming a target and the languages it applies to, or `any`. A component SHALL require every target whose row matches one of its languages. The table SHALL require `help`, `qa`, `lint` and `test` for every component, and `install` for go, rust and swift ones. Targets with no matching row SHALL be `local`, unless they come from a shared include.

#### Scenario: Missing required target
- **WHEN** go component `api` has `help`, `lint` and `test` but no `qa` and no `install`
- **THEN** `frip status` reports `qa` and `install` as missing for `api/.`

#### Scenario: Language-specific target
- **WHEN** typescript component `yarkie/ui` has no `install` target
- **THEN** `install` is not reported missing for `yarkie/ui`

#### Scenario: Local target
- **WHEN** component `api` has a `seed-db` target in its `Makefile` that no row names
- **THEN** `seed-db` is listed for `api` as `local`
