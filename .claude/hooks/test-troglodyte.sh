#!/usr/bin/env bash
# Tests of the troglodyte hooks: which level a session starts at, what a prompt
# changes, and what each puts in the context. HOOK_BASH is the bash to run them
# with, for macOS's 3.2.

set -u

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HOOK_BASH=${HOOK_BASH:-bash}
CLAUDE_CONFIG_DIR=$(mktemp -d)
export CLAUDE_CONFIG_DIR XDG_CONFIG_HOME="$CLAUDE_CONFIG_DIR/xdg"
unset TROGLODYTE_DEFAULT_MODE
trap 'rm -rf "$CLAUDE_CONFIG_DIR"' EXIT
FLAG="$CLAUDE_CONFIG_DIR/.troglodyte-active"
pass=0
fail=0

check() { # description, got, want (a pattern)
    # shellcheck disable=SC2254 # $3 is a pattern on purpose
    case "$2" in
        $3) pass=$((pass + 1)) ;;
        *) fail=$((fail + 1)); printf 'FAIL: %s\n  got  %.200s\n  want %s\n' "$1" "$2" "$3" ;;
    esac
}
flag() { if [ -f "$FLAG" ]; then cat "$FLAG"; else printf none; fi; }
set_flag() { rm -f "$FLAG"; [ "$1" = none ] || printf '%s' "$1" > "$FLAG"; }
start() { printf '{"source":"%s"}' "$1" | "$HOOK_BASH" "$DIR/troglodyte-activate.sh"; }
prompt() {
    jq -nc --arg p "$1" '{prompt: $p}' | "$HOOK_BASH" "$DIR/troglodyte-mode-tracker.sh" |
        jq -r '.hookSpecificOutput.additionalContext'
}

# --- the start of a session -------------------------------------------------
set_flag none
out=$(start startup)
check "a new session has the rules" "$out" "TROGLODYTE MODE ACTIVE — level: full*# Troglodyte*Before you send*"
check "without the frontmatter" "$(printf '%s' "$out" | grep -c '^description:')" 0
check "and the flag" "$(flag)" full
set_flag ultra
start startup >/dev/null
check "a new session goes back to the default" "$(flag)" full
for source in resume compact; do
    set_flag ultra
    check "$source keeps the level" "$(start "$source")" "*level: ultra*# Troglodyte, ultra*"
    set_flag none
    check "$source keeps it off" "$(start "$source")$(flag)" none
done
check "the default of the environment" "$(TROGLODYTE_DEFAULT_MODE=ULTRA start startup | head -1)" "*level: ultra"
check "an unknown default" "$(TROGLODYTE_DEFAULT_MODE=loud start startup | head -1)" "*level: full"
set_flag full
check "default off" "$(TROGLODYTE_DEFAULT_MODE=off start startup)$(flag)" none
mkdir -p "$XDG_CONFIG_HOME/troglodyte"
echo '{"defaultMode":"ultra"}' > "$XDG_CONFIG_HOME/troglodyte/config.json"
check "the default of the config file" "$(start startup | head -1)" "*level: ultra"
rm -r "$XDG_CONFIG_HOME"
set_flag none
check "no input" "$("$HOOK_BASH" "$DIR/troglodyte-activate.sh" </dev/null | head -1)" "*level: full"
rm -f "$FLAG"
ln -s "$CLAUDE_CONFIG_DIR/elsewhere" "$FLAG"
start startup >/dev/null
check "a link is not followed" "$(ls "$CLAUDE_CONFIG_DIR/elsewhere" 2>/dev/null)" ""
rm -f "$FLAG"

# --- prompts ----------------------------------------------------------------
try() { # flag before, prompt, flag after, context
    set_flag "$1"
    out=$(prompt "$2")
    check "$1, '$2': flag" "$(flag)" "$3"
    check "$1, '$2': context" "$out" "$4"
}
on="TROGLODYTE MODE CHANGED — level:"
still="TROGLODYTE MODE ACTIVE (full)*"
off="TROGLODYTE MODE OFF"
try full "fix the bug" full "$still"
try none "fix the bug" none ""
try full "/troglodyte ultra" ultra "$on ultra*# Troglodyte, ultra*"
try full "/troglodyte-ultra" ultra "$on ultra*"
try ultra "/troglodyte" full "$on full*"
try ultra "/troglodyte full" full "$on full*"
try none "/troglodyte" full "$on full*"
try ultra "/troglodyte ultra" ultra "TROGLODYTE MODE ACTIVE (ultra)*"
try ultra "/troglodyte status" ultra "*Troglodyte mode: ultra"
try none "/troglodyte status" none "*Troglodyte mode: off"
try full "/troglodyte off" none "$off"
try full "/troglodyte loud" full "*not a troglodyte level*"
try full "/troglodyte-commit" full "$still"
try none "/troglodyte-review" none ""
# In words.
for p in "troglodyte mode" "Turn on troglodyte mode" "please use troglodyte" "talk like a troglodyte"; do try none "$p" full "$on full*"; done
for p in "how does troglodyte mode work?" "add a test for the troglodyte hook" "do not turn on troglodyte mode" \
    "don't use troglodyte"; do try none "$p" none ""; done
for p in "Stop troglodyte" "turn off troglodyte mode" "troglodyte off" "normal mode" "normal mode please."; do
    try full "$p" none "$off"
done
for p in "vim's normal mode is broken" "abnormal mode" "the troglodyte skill should stop at line 3"; do try full "$p" full "$still"; done
try none "normal mode" none ""
# As Claude Code passes on a command.
envelope() { printf '<command-message>x</command-message>\n<command-name>/%s</command-name>\n<command-args>%s</command-args>' "$1" "$2"; }
try full "$(envelope troglodyte ultra)" ultra "$on ultra*"
try full "$(envelope troglodyte off)" none "$off"
try full "$(envelope troglodyte-ultra '')" ultra "$on ultra*"
try full "$(envelope deploy 'stop troglodyte mode')" full "$still"
try full '<scheduled-task name="x">/troglodyte ultra</scheduled-task>' full ""
check "broken input" "$(printf '{' | "$HOOK_BASH" "$DIR/troglodyte-mode-tracker.sh"; echo $?)" "*0"

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
