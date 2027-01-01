## MODIFIED Requirements

### Requirement: Who should have which tooling unit
A component in Python SHALL be expected to have `ruff`, one in Go `golangci-lint`, one in Swift `swiftlint` and `swift-format`, and one in TypeScript `typescript` and `eslint`. A component with the tag `browser-extension` SHALL be expected to have the unit `browser-extension` as well.

#### Scenario: Extension
- **WHEN** the hub has versions of every tooling unit, and `extension` is a browser extension in TypeScript with none of them
- **THEN** `browser-extension`, `eslint` and `typescript` are listed as missing for `extension`

#### Scenario: TypeScript that is no extension
- **WHEN** the hub has versions of every tooling unit, and `ui` is a web page in TypeScript with none of them
- **THEN** `eslint` and `typescript` are listed as missing for `ui`, and `browser-extension` is not
