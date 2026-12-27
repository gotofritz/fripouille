# Report each pull request in one place

## Why

With `--pr`, frip prints one list of the pull requests it opened, and then a second one of what becomes of each. With 13 repositories the two halves are far apart, and the user has to match them up to see which pull requests to merge.

## What Changes

`frip setup --pr` and `frip update --pr` say what becomes of a pull request right under the line that it was opened, with a ✅ when there is nothing for the user to do:

```text
me/api: opened https://github.com/me/api/pull/33
    ✅ merges when its checks pass
me/shop: opened https://github.com/me/shop/pull/4
    left open: main requires no checks, so it is for you to merge
```

A pull request that has to wait for a Terraform plan says so there, and its result comes at the end.

Which pull requests merge, and when, does not change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `update`: how the pull requests are reported.
- `setup`: the same.

## Impact

- `internal/cli/{pulls,setup,update}.go` and the example in the user guide.
- Breaking for a script that reads the old lines; nothing does.
