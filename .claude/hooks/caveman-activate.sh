#!/usr/bin/env bash
# caveman — Claude Code SessionStart hook (bash port).
# Writes the flag file, then gives the rules of the mode, which Claude Code adds
# to the context.
#
# A new or cleared session starts in the default mode. After a resume or a
# compaction the mode stays what it was, off included. `.source` in the hook's
# stdin JSON says which one this is; without it, treat the start as new.

set -u

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=./caveman-config.sh
. "$SCRIPT_DIR/caveman-config.sh"

source_event=""
if [ ! -t 0 ] && command -v jq >/dev/null 2>&1; then
    source_event=$(jq -r '.source // ""' 2>/dev/null || true)
fi

case "$source_event" in
    resume | compact) mode=$(caveman_read_flag 2>/dev/null) || mode=off ;;
    *) mode=$(caveman_default_mode) ;;
esac

if [ "$mode" = "off" ]; then
    caveman_clear_flag
    exit 0
fi

caveman_write_flag "$mode"
printf 'CAVEMAN MODE ACTIVE — mode: %s\n\n%s' "$mode" "$(caveman_rules "$SCRIPT_DIR" "$mode")"
