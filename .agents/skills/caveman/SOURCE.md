# Source

Upstream: https://github.com/JuliusBrussee/caveman, version 5.1.0, at commit
`95227c7c981aa64e97c2398cb3d704e2612fe4b7` (2026-12-22). Apache License 2.0 (`LICENSE` beside this file), with
`NOTICE` and, for what was written before version 3, `LICENSE-MIT`. They cover
every skill listed here.

## Copied unchanged

- `skills/caveman` and `skills/ultracave`: the two modes
- `skills/caveman-commit` and `skills/caveman-review`
- `skills/caveman-compress`, with its `scripts/`. They send the text of the file
  to a model, through the `claude` command or an API

Only each `SKILL.md` and `scripts/` are copied, not the READMEs. To update them,
copy all of them again and change the version and the commit here; do not edit a
copy.

## Ported, not copied

`.claude/hooks/caveman-{config,activate,mode-tracker}.sh` do in bash what
upstream's Node hooks do, so they need only `jq` and run on bash 3.2. The names
of modes before version 5 (`lite`, `full`, `ultra`) still work.

Where they differ:

- One mode for the machine, in `~/.claude/.caveman-active`, not one for each session.
- No repository default (`.caveman.json`), statistics, or rules for subagents.
- They never ask for a status line: it belongs in your own settings.

## Not copied

`skills/megacave`, which answers in Classical Chinese: `caveman/SKILL.md` still
names it, and the hook says that `/caveman wenyan` is not a mode.

The plugin, the `caveman` command, the proxy and the skills that need them.
