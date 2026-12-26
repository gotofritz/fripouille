# Tokens that GitHub's form accepts

## Why

`frip setup github` fills in GitHub's token form with an expiry of 366 days, the longest GitHub documents. On 2026-12-26 at 01:16 in Berlin the form refused that date. A likely cause is that the browser and GitHub count the days from different dates around midnight, so the longest allowed expiry can be a day too long. That is not confirmed.

## What Changes

- Both tokens are made to last 360 days instead of 366, so a day's difference no longer matters.
- They still end together, so one renewal a year is enough.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `setup`: New tokens last 360 days.

## Impact

One constant in `internal/setup/outside.go`, its tests, and the sentence in the user guide. Tokens already made are not affected.
