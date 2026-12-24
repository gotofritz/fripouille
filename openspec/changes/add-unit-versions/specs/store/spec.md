# Spec Delta

## Purpose

The store is the git repository frip owns on this machine. It holds the hub
and the content of every canonical unit version, so versions can always be
read and diffed and their history is kept.

## ADDED Requirements

### Requirement: Store location
frip SHALL keep its store in the folder given by the config's `store` setting; without it, in `$XDG_DATA_HOME/fripouille`, or `~/.local/share/fripouille` when `XDG_DATA_HOME` is unset or empty. The store SHALL NOT be the config file's folder or contain it.

#### Scenario: Default store
- **WHEN** the config has no `store` and `XDG_DATA_HOME` is unset
- **THEN** frip uses `~/.local/share/fripouille` as the store

#### Scenario: Store from config
- **WHEN** the config has `store: ~/dotfiles/frip-store`
- **THEN** frip uses `~/dotfiles/frip-store` as the store

#### Scenario: Store over the config
- **WHEN** the config has `store: ~/.config/fripouille`
- **THEN** frip exits with a non-zero status naming the `store` setting, before changing anything

### Requirement: Store is a git repository
frip SHALL create the store as a git repository the first time it writes to it, SHALL commit every change it makes there with a message naming what changed, and SHALL NOT push or contact any remote.

#### Scenario: First write
- **WHEN** no store exists and `frip discover` registers project `a`
- **THEN** the store folder is a git repository whose last commit adds `hub.yml` listing `a`

#### Scenario: Every change committed
- **WHEN** `frip adopt mk/go.mk` succeeds
- **THEN** the store has no uncommitted changes and its last commit message names the unit and its new version

### Requirement: Clean store before writing
frip SHALL check, before writing to the store, that the store has no uncommitted changes, and when it has, SHALL fail with a non-zero exit status naming the store, before changing anything.

#### Scenario: Hand-edited store
- **WHEN** the user edited `hub.yml` in the store without committing and runs `frip adopt mk/go.mk`
- **THEN** frip exits with a non-zero status naming the store, and nothing changes
