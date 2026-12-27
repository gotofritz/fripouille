# Design

## Context

`setupPulls` and `updatePulls` open all the pull requests first, and `mergePulls` then hands the whole list to `pulls.Merge`, which reports each outcome. Only a pull request that changes the settings in an update has to wait, for its Terraform plan; `pulls.Merge` decides on all the others at once.

## Goals / Non-Goals

**Goals:** one place in the output for each repository.

**Non-Goals:** changing what merges. A closing list of the pull requests to merge by hand: the lines say it already.

## Decisions

- **Decide on each pull request as soon as it is open**, by calling `pulls.Merge` with that one, unless it waits for a plan. `internal/pulls` does not change. The alternative, collecting everything and printing at the end, shows nothing for a minute.
- **Both outcomes get a line**, also `✅ merges when its checks pass`. Without it, a repository with no second line could be one that merges or one where something went wrong.
- **The ✅ is for the ones that need nothing from the user**, so that the others stand out in a long list. Those get no sign of their own. It is printed everywhere, also into a file.
- **Plans are still waited for together, at the end.** Each repository's plan takes a minute or more, and they run side by side. Waiting for one before opening the next would add them up. The line under such a pull request says `waits for its Terraform plan`, and the results at the end name the repository:

  ```text
  me/api: opened https://github.com/me/api/pull/24
      waits for its Terraform plan
  me/shop: opened https://github.com/me/shop/pull/9
      waits for its Terraform plan
  waiting for the Terraform plans, for up to five minutes
  me/api: ✅ merges when its checks pass
  me/shop: left open: its Terraform plan shows changes, so read it first
      plan: https://github.com/me/shop/actions/runs/1
  ```

## Risks / Trade-offs

- [GitHub is asked to merge a few seconds earlier than now, before the other pull requests are open] → it waits for the required checks either way.
