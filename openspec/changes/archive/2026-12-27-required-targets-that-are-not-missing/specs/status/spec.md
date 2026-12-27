# Spec Delta

## ADDED Requirements

### Requirement: Required targets not needed in status
A required target that an instance declares as not needed for a component, and that the component does not have, SHALL NOT be reported as missing: not in the summary's `issues`, nor under `missing` for the component or its group. The verbose report SHALL list it under `not_needed`, by strand and component path, together with the units.

#### Scenario: Blog without tests
- **WHEN** component `.` of `blog` has `help`, `lint` and `qa` but no `test`, and its `.fripouille.yml` has `not_needed: { .: [make/test] }`
- **THEN** `blog` has no issue about targets, and the verbose report lists `test` under `not_needed` for component `.`

#### Scenario: Another target is missing
- **WHEN** component `.` of `blog` has neither `lint` nor `test`, and declares only `make/test` as not needed
- **THEN** the issue names `lint` only

#### Scenario: Another component
- **WHEN** components `.` and `tools` both lack `test`, and `make/test` is declared for `.` only
- **THEN** `test` is missing for `tools` and not for `.`
