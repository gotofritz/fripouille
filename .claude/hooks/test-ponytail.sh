#!/usr/bin/env bash
# Tests for the ponytail hooks. Run: bash .claude/hooks/test-ponytail.sh (or make test-hooks)
# Every run uses a scratch CLAUDE_CONFIG_DIR, HOME and XDG_CONFIG_HOME, so it
# never reads or writes the real flag file or config.
set -uo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PASS=0
FAIL=0

SANDBOX=$(mktemp -d)
trap 'rm -rf "$SANDBOX"' EXIT
export CLAUDE_CONFIG_DIR="$SANDBOX/claude"
export HOME="$SANDBOX/home"
export XDG_CONFIG_HOME="$SANDBOX/xdg"
mkdir -p "$CLAUDE_CONFIG_DIR" "$HOME" "$XDG_CONFIG_HOME"
unset PONYTAIL_DEFAULT_MODE
FLAG="$CLAUDE_CONFIG_DIR/.ponytail-active"

ok() { PASS=$((PASS + 1)); printf '  ok   %s\n' "$1"; }
bad() { FAIL=$((FAIL + 1)); printf '  FAIL %s\n' "$1"; [ -n "${2:-}" ] && printf '       %s\n' "$2"; }

# check <description> <expected> <actual>
check() {
  if [ "$2" = "$3" ]; then ok "$1"; else bad "$1" "expected '$2', got '$3'"; fi
}
# contains <description> <haystack> <needle>
contains() {
  if grep -qF -- "$3" <<<"$2"; then ok "$1"; else bad "$1" "missing '$3' in: ${2:0:200}"; fi
}
# lacks <description> <haystack> <needle>
lacks() {
  if grep -qF -- "$3" <<<"$2"; then bad "$1" "unexpected '$3'"; else ok "$1"; fi
}

reset() { rm -f "$FLAG"; rm -rf "$XDG_CONFIG_HOME/ponytail"; unset PONYTAIL_DEFAULT_MODE; }
flag() { cat "$FLAG" 2>/dev/null || printf '(none)'; }
prompt_json() { jq -nc --arg p "$1" '{prompt:$p}'; }
track() { prompt_json "$1" | bash "$DIR/ponytail-mode-tracker.sh" 2>/dev/null; }
context() { jq -r '.hookSpecificOutput.additionalContext // empty' <<<"$1"; }
start() { jq -nc --arg s "$1" '{source:$s}' | bash "$DIR/ponytail-activate.sh" 2>/dev/null; }

# shellcheck source=./ponytail-config.sh
. "$DIR/ponytail-config.sh"

echo "ponytail-config.sh"
reset
check "default is full" full "$(ponytail_default_mode)"
PONYTAIL_DEFAULT_MODE=ULTRA; check "env wins, any case" ultra "$(ponytail_default_mode)"
PONYTAIL_DEFAULT_MODE=review; check "review is not a default level" full "$(ponytail_default_mode)"
PONYTAIL_DEFAULT_MODE=off; check "env can switch it off" off "$(ponytail_default_mode)"
reset
mkdir -p "$XDG_CONFIG_HOME/ponytail"; echo '{"defaultMode":"lite"}' >"$XDG_CONFIG_HOME/ponytail/config.json"
check "config file" lite "$(ponytail_default_mode)"
PONYTAIL_DEFAULT_MODE=ultra; check "env beats config file" ultra "$(ponytail_default_mode)"
reset
mkdir -p "$XDG_CONFIG_HOME/ponytail"; echo 'not json' >"$XDG_CONFIG_HOME/ponytail/config.json"
check "broken config falls back to full" full "$(ponytail_default_mode)"
reset

for p in "stop ponytail" "Stop Ponytail." "  normal mode!  " "NORMAL MODE"; do
  ponytail_is_deactivation "$p" && ok "deactivates: '$p'" || bad "deactivates: '$p'"
done
for p in "add a normal mode toggle" "please stop ponytail from running" "normal mode please" "stop" ""; do
  ponytail_is_deactivation "$p" && bad "ignored: '$p'" || ok "ignored: '$p'"
done

echo "ponytail-config.sh flag file"
reset
ponytail_write_flag full; check "write then read" full "$(ponytail_read_flag)"
ponytail_write_flag off; ponytail_read_flag >/dev/null && bad "an off flag is not a live level" || ok "an off flag is not a live level"
printf 'rm -rf /' >"$FLAG"; ponytail_read_flag >/dev/null && bad "rejects a bad value" || ok "rejects a bad value"
head -c 200 /dev/zero | tr '\0' a >"$FLAG"; ponytail_read_flag >/dev/null && bad "rejects an oversized flag" || ok "rejects an oversized flag"
rm -f "$FLAG"; echo full >"$SANDBOX/target"; ln -s "$SANDBOX/target" "$FLAG"
ponytail_read_flag >/dev/null && bad "refuses a symlinked flag" || ok "refuses a symlinked flag"
ponytail_write_flag ultra; check "does not write through a symlink" full "$(tr -d '\n' <"$SANDBOX/target")"
rm -f "$FLAG" "$SANDBOX/target"

echo "ponytail-activate.sh"
reset
out=$(start startup)
contains "announces the level" "$out" "PONYTAIL MODE ACTIVE — level: full"
contains "carries the rules" "$out" "lazy senior developer"
lacks "drops the frontmatter" "$out" "argument-hint"
check "writes the flag" full "$(flag)"
contains "keeps this level's row" "$out" '| **full** |'
lacks "drops the lite row" "$out" '| **lite** |'
lacks "drops the ultra row" "$out" '| **ultra** |'
keep_header=$(grep -c '^| Level' <<<"$out"); check "keeps the table header" 1 "$keep_header"
reset; PONYTAIL_DEFAULT_MODE=ultra start startup | grep -qF '| **ultra** |' && ok "default level from env" || bad "default level from env"
reset; PONYTAIL_DEFAULT_MODE=off; export PONYTAIL_DEFAULT_MODE
echo full >"$FLAG"; out=$(start startup)
check "default off emits nothing" "" "$out"
check "default off clears the flag" "(none)" "$(flag)"
reset
echo ultra >"$FLAG"; start startup >/dev/null; check "a fresh start resets to the default" full "$(flag)"
echo ultra >"$FLAG"; start clear >/dev/null; check "clear resets to the default" full "$(flag)"
echo ultra >"$FLAG"; start compact >/dev/null; check "compact keeps the level" ultra "$(flag)"
echo lite >"$FLAG"; out=$(start resume); check "resume keeps the level" lite "$(flag)"
contains "resume re-injects the rules" "$out" "PONYTAIL MODE ACTIVE — level: lite"
reset; start compact >/dev/null; check "compact with no flag uses the default" full "$(flag)"
reset; out=$(bash "$DIR/ponytail-activate.sh" </dev/null 2>/dev/null); contains "no stdin is a fresh start" "$out" "level: full"

echo "ponytail-mode-tracker.sh"
reset
out=$(track "/ponytail ultra"); check "/ponytail ultra sets the flag" ultra "$(flag)"
contains "confirms the change" "$(context "$out")" "PONYTAIL MODE CHANGED — level: ultra"
contains "gives that level's row" "$(context "$out")" '| **ultra** |'
lacks "and not another level's" "$(context "$out")" '| **lite** |'
track "/ponytail lite" >/dev/null; check "/ponytail lite" lite "$(flag)"
track "/ponytail full" >/dev/null; check "/ponytail full" full "$(flag)"
track "@ponytail ultra" >/dev/null; check "@ponytail form" ultra "$(flag)"
track '$ponytail lite' >/dev/null; check '$ponytail form' lite "$(flag)"
track "/ponytail:ponytail full" >/dev/null; check "plugin-qualified form" full "$(flag)"
track "/PONYTAIL ULTRA" >/dev/null; check "any case" ultra "$(flag)"
out=$(track "/ponytail off"); check "/ponytail off clears the flag" "(none)" "$(flag)"
contains "and says so" "$(context "$out")" "PONYTAIL MODE OFF"
out=$(track "/ponytail"); check "bare /ponytail turns it on at the default" full "$(flag)"
contains "and announces it" "$(context "$out")" "PONYTAIL MODE CHANGED"
echo ultra >"$FLAG"; out=$(track "/ponytail"); check "bare /ponytail keeps the level when on" ultra "$(flag)"
contains "and reports it" "$(context "$out")" "PONYTAIL MODE ACTIVE — level: ultra"
reset; PONYTAIL_DEFAULT_MODE=off; export PONYTAIL_DEFAULT_MODE
track "/ponytail" >/dev/null; check "bare /ponytail with default off still turns it on" full "$(flag)"
reset
echo lite >"$FLAG"; track "/ponytail nonsense" >/dev/null; check "an unknown argument changes nothing" lite "$(flag)"
echo lite >"$FLAG"; out=$(track "/ponytail-review"); check "/ponytail-review is not a level" lite "$(flag)"
lacks "and is not announced as a level change" "$(context "$out")" "CHANGED"
echo lite >"$FLAG"; track "/ponytail-audit" >/dev/null; check "/ponytail-audit is not a level" lite "$(flag)"
echo ultra >"$FLAG"; out=$(track "stop ponytail"); check "stop ponytail" "(none)" "$(flag)"
contains "says so" "$(context "$out")" "PONYTAIL MODE OFF"
echo ultra >"$FLAG"; track "Normal mode." >/dev/null; check "normal mode" "(none)" "$(flag)"
echo ultra >"$FLAG"; track "add a normal mode toggle to the CLI" >/dev/null; check "normal mode inside a request is ignored" ultra "$(flag)"
echo ultra >"$FLAG"; track "tell me about ponytail" >/dev/null; check "mentioning ponytail changes nothing" ultra "$(flag)"
echo full >"$FLAG"; out=$(track "fix the bug in record.rs")
contains "per-turn reminder while on" "$(context "$out")" "PONYTAIL MODE ACTIVE (full)"
contains "the reminder keeps TDD first" "$(context "$out")" "failing test still comes first"
reset; out=$(track "fix the bug in record.rs"); check "silent while off" "" "$out"
echo '{"prompt":' | bash "$DIR/ponytail-mode-tracker.sh" >/dev/null 2>&1; check "broken JSON does not fail the hook" 0 "$?"
echo full >"$FLAG"; printf '' | bash "$DIR/ponytail-mode-tracker.sh" >/dev/null 2>&1; check "empty stdin does not fail the hook" 0 "$?"

echo
printf 'passed %d, failed %d\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
