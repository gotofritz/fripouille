# Spec Delta

## Purpose

Unit versions give every syncable piece of configuration a canonical,
numbered history in the hub, and record in each repository which version
it last received, so drift and updates can be stated exactly.

## ADDED Requirements

### Requirement: Unit identity
A unit SHALL be identified by its strand, the function of the component holding it, and its path relative to that component, written `<strand>/<function>/<path>`.

#### Scenario: Unit key
- **WHEN** `extension/wxt.mk` is a make strand file in nutrisho's `extension` component, whose function is `browser-extension`
- **THEN** its unit key is `make/browser-extension/wxt.mk`

### Requirement: Canonical versions in the hub
The hub SHALL hold a `units` map from unit key to numbered versions. Each version SHALL record the instance it came from, the commit, the file's path in that repository and the file's fingerprint. Numbers SHALL start at 1 and increase by 1 per adopted version of that unit.

#### Scenario: Version entry
- **WHEN** fripouille's `mk/go.mk` at commit `a939817` is adopted as the first version of `make/cli/mk/go.mk`
- **THEN** the hub has `make/cli/mk/go.mk` version 1 with `from: fripouille`, `commit: a939817`, `path: mk/go.mk` and its fingerprint

### Requirement: Version content in the store
The content of each version SHALL be kept in the store at `units/<unit key>/<number>`, byte for byte as adopted, and SHALL NOT be changed once written. Reading a version's content SHALL NOT depend on the repository it came from.

#### Scenario: Content kept
- **WHEN** version 1 of `make/cli/mk/go.mk` was adopted from fripouille
- **THEN** the store has `units/make/cli/mk/go.mk/1` with that content, whose fingerprint matches the hub's entry

#### Scenario: Source repository gone
- **WHEN** fripouille, where version 1 came from, has been deleted
- **THEN** version 1's content can still be read from the store

### Requirement: Synced provenance
A repository's `.fripouille.yml` SHALL accept a `synced` map from unit key to the `version` it last received or adopted, the file's `path` in the repository, and a `mode` of `managed`, `seeded` or `local` (default `managed`). An unknown key or mode SHALL be a warning, as for the rest of the file.

#### Scenario: Synced entry
- **WHEN** `.fripouille.yml` has `synced: { make/cli/mk/go.mk: { version: 3, path: mk/go.mk } }`
- **THEN** the repository is recorded as having version 3 of that unit, in `managed` mode
