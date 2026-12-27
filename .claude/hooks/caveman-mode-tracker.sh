#!/usr/bin/env bash
# caveman — Claude Code UserPromptSubmit hook (bash port).
#
# Reads {prompt, ...} JSON from stdin and:
#   /caveman, /ultracave, /megacave   switch mode; also /caveman ultra|wenyan
#   /caveman off|status               off; or say the mode, and change nothing
#   "talk like caveman"               on, in the default mode
#   "stop caveman", "normal mode"     off
#   any other prompt                  a short reminder while a mode is on, so
#                                     that it does not drift in a long session
#
# A switch gives the rules of the new mode: the context still has the old ones.
# /caveman-commit, -review and -compress are skills, not modes.

set -u

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=./caveman-config.sh
. "$SCRIPT_DIR/caveman-config.sh"

if ! command -v jq >/dev/null 2>&1; then
    printf 'caveman-mode-tracker: jq is required but not installed — prompt parsing disabled\n' >&2
    exit 0
fi

prompt=$(jq -r '.prompt // ""' 2>/dev/null | tr '[:upper:]\n\r\t' '[:lower:]   ' | sed -e 's/  */ /g' -e 's/^ //' -e 's/ $//')

emit() {
    jq -nc --arg ctx "$1" \
        '{hookSpecificOutput: {hookEventName: "UserPromptSubmit", additionalContext: $ctx}}'
}

# Nobody reads the answers of a scheduled task as they come: leave it alone.
case "$prompt" in *"<scheduled-task"*) exit 0 ;; esac

# A command can come as typed, or as <command-name> and <command-args>.
case "$prompt" in
    *"<command-name>"*)
        args=$(printf '%s' "$prompt" | sed -n 's/.*<command-args>\([^<]*\)<.*/\1/p')
        prompt="$(printf '%s' "$prompt" | sed -n 's/.*<command-name> *\([^< ]*\).*/\1/p') $args"
        ;;
esac

active=$(caveman_read_flag 2>/dev/null) || active=off
want=$active
cmd=${prompt%% *}
arg=$(printf '%s' "$prompt" | awk '{ print $2 }')
case "$cmd" in
    /ultracave | /megacave) want=${cmd#/} ;;
    /caveman)
        case "$arg" in
            "")
                want=$(caveman_default_mode)
                [ "$want" = "off" ] && want=caveman
                ;;
            status)
                emit "Report this status verbatim without changing mode: Caveman mode: $active"
                exit 0
                ;;
            off | stop | disable) want=off ;;
            *)
                if ! want=$(caveman_mode "$arg"); then
                    emit "Tell the user that this is not a caveman mode and that the mode is unchanged ($active). Modes: /caveman, /ultracave, /megacave, and /caveman off."
                    exit 0
                fi
                ;;
        esac
        ;;
    /*) ;; # another command, whatever its arguments say
    *)
        if printf '%s' "$prompt" | grep -qE "$CAVEMAN_DEACTIVATE_RE"; then
            want=off
        elif printf '%s' "$prompt" | grep -qE "$CAVEMAN_ACTIVATE_RE" &&
            ! printf '%s' "$prompt" | grep -qE "$CAVEMAN_NEGATE_RE"; then
            want=$(caveman_default_mode)
        fi
        ;;
esac

if [ "$want" = "off" ]; then
    caveman_clear_flag
    [ "$active" = "off" ] || emit "CAVEMAN MODE OFF"
elif [ "$want" != "$active" ]; then
    caveman_write_flag "$want"
    emit "CAVEMAN MODE CHANGED — mode: $want

$(caveman_rules "$SCRIPT_DIR" "$want")"
else
    emit "CAVEMAN MODE ACTIVE ($active): keep to its rules. Answer only what was asked. Security warnings, irreversible actions, and anything kept outside the chat: normal prose. Code, commands, paths and errors stay exact."
fi
exit 0
