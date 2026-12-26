# Design

`tokenDays` in `internal/setup/outside.go` becomes 360. The HCP Terraform token, the link to GitHub's form and the dates frip prints already use it.

- **360, not 365**: 365 is enough only if the limit is exactly 366 days and the two dates are one day apart. Five days more cost nothing.
- **Not computed from the time zone**: frip cannot know which date GitHub counts from.
