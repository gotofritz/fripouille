## MODIFIED Requirements

### Requirement: Who should have which github unit
An instance SHALL be expected to have these units when it has a component of the kind:

- `audit-python` and `release-python`: in Python
- `audit-go` and `release-go`: in Go
- `audit-javascript`: in JavaScript or TypeScript
- `release-swift`: in Swift, with the tag `app`
- `release-extension`: with the tag `browser-extension`

#### Scenario: Mac app
- **WHEN** the hub has a version of `release-swift`, `luthor` has a component in Swift with the tag `app`, `kit` has one in Swift without tags, and neither has the unit
- **THEN** `release-swift` is listed as missing from `luthor` and not from `kit`

#### Scenario: Extension
- **WHEN** the hub has versions of every release unit, and `anklipper` has one component, in TypeScript with the tag `browser-extension`, and none of the units
- **THEN** `release-extension` is the only release unit listed as missing from it

#### Scenario: Two parts with releases of their own
- **WHEN** `nutrisho` has a component in Python and a browser extension, and declares `not_needed: { .: [github/release-extension, github/release-python] }`
- **THEN** no release unit is listed as missing from it
