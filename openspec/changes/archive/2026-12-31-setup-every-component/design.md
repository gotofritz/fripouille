# Design

## Context

The files planner in `internal/setup` works on one component (`comp`). `MakeAll` plans component `.` of each instance. `strand.Missing` already says what every component lacks, for `status` and `setup` alike.

## Goals / Non-Goals

**Goals:** one command for all repositories and components, one pull request for each repository, and the same answer as `frip status`.

**Non-Goals:** any change to which component should have which unit.

## Decisions

### The planner takes a list of components

It works through them in order and puts their files in the same set, so that there is one commit, one version of `.fripouille.yml` and one description. Each component reads the instance file as the one before it left it. For the other strands, and with `--component`, the list has one component.

Planning each component by itself and joining the plans afterwards was the other way. Every plan would then hold its own `.fripouille.yml`, and they would have to be merged.

### Outer folders first

A component does not lack a unit that a component folder above it has. So the planner starts at the top, and leaves a unit out of an inner component when an outer one gets it in the same run. `--component` is there for a component that needs its own.

### Make only where there is code

`status` counts `make/common` as missing where there is a `Makefile`. `setup` adds it too where it starts one. Named with `--component`, a component always gets one. Without it, only a component whose language has a shared include does. Otherwise every repository of documents, and every `infra` folder with its Terraform, would get one that nobody asked for.

For the same reason, frip notes that the store lacks a unit only for the top folder and for a component that `--component` names. Otherwise every repository would say so of `make/terraform`.

### Includes from above

An inner component whose top folder has `mk/common.mk` does not get a second copy, so its first `Makefile` includes `../mk/common.mk`, as `nutrisho` does by hand. When it has a `Makefile`, the line is among those that frip prints. This is for components that get a unit in the run: one that has them all may define its targets itself on purpose.

### Dependabot's block stays last

It is worked out from the files as they will be, so after all components.

### The current folder does not matter

`frip setup` in `yarkie/tools` does the same as in `yarkie`. Working on the folder's component only would keep the trap for whoever happens to be in a subfolder. The question lists everything before anything is made, and `--component` narrows it.

### When a pull request merges by itself

As now: only when it just adds shared files. One component with a starter, or with something left to do, keeps the whole pull request open.

## Risks / Trade-offs

- A larger pull request in a repository with several components. For `nutrisho`, ruff's findings in `server` and ESLint's in `extension` come together. `--component` splits them.
- A repository with an open pull request from frip is still skipped, so what it lacks waits for the next run.

## Migration Plan

None. After the release, `frip setup tooling --pr` in the root opens the pull requests of `yarkie` and `nutrisho`. They are the test on real repositories.
