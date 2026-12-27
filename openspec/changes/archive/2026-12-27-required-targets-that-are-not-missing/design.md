# Design

## Context

- `status` gives each Makefile to its nearest component, and reads a component's targets from its own files. `strand.Missing` already looks in the folders above for units, so `common` is not a missing unit of `server`, while its `help` is a missing target.
- `setup` already reads `include` lines as text (`strand.MissingIncludes`).
- `not_needed` is a map from component to keys. `scan` warns about keys that are not units.

## Goals / Non-Goals

**Goals:** a target is called missing only when `make <target>` would fail and nobody said that is fine.

**Non-Goals:** following includes in general, or expanding variables in their paths.

## Decisions

**Read the `include` line, rather than count every include above.** Missing units count an include in any folder above, whether or not a Makefile names it. For targets that would hide a real problem: with no `include` line, `make help` fails. The line is read with the pattern `setup` uses, moved to a function both share. A path with a variable is not recognised, and the target stays missing. No repository has one today.

**Only shared includes.** Other `.mk` files above stay the business of the component that holds them, so the rule stays small.

**All its targets, not only the required ones.** The include is then read like one in the component's own folder, and overrides and additions (`qa: check-migrations`) follow without a rule of their own. The target's file is given from the component: `../mk/common.mk`.

**Targets go under `not_needed`, with the key `make/test`.** The alternative is a key of its own, such as `not_needed_targets`. One list is easier to remember, and it is where the user looked first. A unit of the make strand is named `common` or after a language, and no required target is, so a key means one thing. A test keeps it so.

**Any target of the table is accepted, for any component.** `make/install` for a Python component changes nothing and gives no warning. A warning would depend on the detected language, and appear or go when detection changes.

## Risks / Trade-offs

- [A component that declares `make/test` and gets tests later] → status warns once the target is there.
- [An older frip reads the new entry] → it warns that it is not a unit, and works as before.
