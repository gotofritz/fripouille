#!/usr/bin/env bash
# Tests of the caveman hooks: which mode a session starts in, what a prompt
# changes, and what each puts in the context. HOOK_BASH is the bash to run them
# with, for macOS's 3.2.

set -u

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HOOK_BASH=${HOOK_BASH:-bash}
CLAUDE_CONFIG_DIR=$(mktemp -d)
export CLAUDE_CONFIG_DIR XDG_CONFIG_HOME="$CLAUDE_CONFIG_DIR/xdg"
unset CAVEMAN_DEFAULT_MODE
trap 'rm -rf "$CLAUDE_CONFIG_DIR"' EXIT
FLAG="$CLAUDE_CONFIG_DIR/.caveman-active"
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
start() { printf '{"source":"%s"}' "$1" | "$HOOK_BASH" "$DIR/caveman-activate.sh"; }
prompt() {
    jq -nc --arg p "$1" '{prompt: $p}' | "$HOOK_BASH" "$DIR/caveman-mode-tracker.sh" |
        jq -r '.hookSpecificOutput.additionalContext'
}

# --- the start of a session -------------------------------------------------
set_flag none
out=$(start startup)
check "a new session has the rules" "$out" "CAVEMAN MODE ACTIVE — mode: caveman*# caveman*Pre-send check*"
check "without the frontmatter" "$(printf '%s' "$out" | grep -c '^description:')" 0
check "and the flag" "$(flag)" caveman
set_flag ultracave
start startup >/dev/null
check "a new session goes back to the default" "$(flag)" caveman
for source in resume compact; do
    set_flag ultracave
    check "$source keeps the mode" "$(start "$source")" "*mode: ultracave*# ultracave*"
    set_flag none
    check "$source keeps it off" "$(start "$source")$(flag)" none
done
for pair in lite:caveman full:caveman ultra:ultracave wenyan:megacave wenyan-ultra:megacave; do
    set_flag "${pair%%:*}"
    start resume >/dev/null
    check "the old name ${pair%%:*}" "$(flag)" "${pair##*:}"
    check "the old default ${pair%%:*}" "$(CAVEMAN_DEFAULT_MODE=${pair%%:*} start startup | head -1)" "*mode: ${pair##*:}"
done
for mode in off manual; do
    set_flag caveman
    check "default $mode" "$(CAVEMAN_DEFAULT_MODE=$mode start startup)$(flag)" none
done
mkdir -p "$XDG_CONFIG_HOME/caveman"
echo '{"defaultMode":"ultra"}' > "$XDG_CONFIG_HOME/caveman/config.json"
check "the default of the config file" "$(start startup | head -1)" "*mode: ultracave"
rm -r "$XDG_CONFIG_HOME"
set_flag none
check "no input" "$("$HOOK_BASH" "$DIR/caveman-activate.sh" </dev/null | head -1)" "*mode: caveman"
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
changed="CAVEMAN MODE CHANGED — mode:"
try caveman "fix the bug" caveman "CAVEMAN MODE ACTIVE (caveman)*"
try none "fix the bug" none ""
try caveman "/caveman ultra" ultracave "$changed ultracave*# ultracave*"
try caveman "/ultracave" ultracave "$changed ultracave*"
try caveman "/caveman wenyan" megacave "$changed megacave*# megacave*"
try none "/megacave" megacave "$changed megacave*"
try ultracave "/caveman" caveman "$changed caveman*"
try ultracave "/caveman full" caveman "$changed caveman*"
try none "/caveman" caveman "$changed caveman*"
try ultracave "/ultracave" ultracave "CAVEMAN MODE ACTIVE (ultracave)*"
try ultracave "/caveman status" ultracave "*Caveman mode: ultracave"
try none "/caveman status" none "*Caveman mode: off"
try caveman "/caveman off" none "CAVEMAN MODE OFF"
try caveman "/caveman loud" caveman "*not a caveman mode*"
try caveman "/caveman-commit" caveman "CAVEMAN MODE ACTIVE (caveman)*"
try caveman "Stop caveman" none "CAVEMAN MODE OFF"
try ultracave "normal mode please" none "CAVEMAN MODE OFF"
try none "normal mode" none ""
try none "talk like caveman" caveman "$changed caveman*"
try none "do not start, stop talking about caveman" none ""
try none "how does caveman mode work?" none ""
# As Claude Code passes on a command.
envelope() { printf '<command-message>x</command-message>\n<command-name>/%s</command-name>\n<command-args>%s</command-args>' "$1" "$2"; }
try caveman "$(envelope caveman ultra)" ultracave "$changed ultracave*"
try caveman "$(envelope caveman off)" none "CAVEMAN MODE OFF"
try caveman "$(envelope ultracave '')" ultracave "$changed ultracave*"
try caveman "$(envelope deploy 'stop caveman')" caveman "CAVEMAN MODE ACTIVE*"
try caveman '<scheduled-task name="x">/caveman ultra</scheduled-task>' caveman ""
check "broken input" "$(printf '{' | "$HOOK_BASH" "$DIR/caveman-mode-tracker.sh"; echo $?)" "*0"

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
