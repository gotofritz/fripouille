# caveman — shared config + flag-file helpers (bash port).
# Sourced by caveman-activate.sh and caveman-mode-tracker.sh. Not executable.

CAVEMAN_MAX_FLAG_BYTES=64

# Prompt patterns used by caveman-mode-tracker.sh and checked by
# test-caveman-patterns.sh. POSIX classes only: no GNU \b word boundaries.
# Explicit activation phrases ("activate caveman", "talk like caveman").
CAVEMAN_ACTIVATE_RE='(^|[[:space:]])(activate|enable|turn on|start|talk like)[[:space:]].*caveman'
# A deactivation word anywhere in the prompt cancels an activation.
CAVEMAN_NEGATE_RE='(^|[[:space:]])(stop|disable|turn off|deactivate)([[:space:]]|$)'
# Deactivation phrases ("stop caveman", "caveman off", "normal mode").
CAVEMAN_DEACTIVATE_RE='(^|[[:space:]])(stop|disable|deactivate|turn off)[[:space:]].*caveman|caveman[[:space:]].*(stop|disable|deactivate|turn off)|(^|[[:space:]])normal mode([[:space:]]|$)'

caveman_dir() {
    printf '%s' "${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
}

caveman_flag_path() {
    printf '%s/.caveman-active' "$(caveman_dir)"
}

# The mode a name stands for; nothing, and a failure, for another word. The
# names before version 5 are still in flag and config files.
caveman_mode() {
    case "$1" in
        caveman | lite | full) printf 'caveman' ;;
        ultracave | ultra) printf 'ultracave' ;;
        megacave | wenyan | wenyan-lite | wenyan-full | wenyan-ultra) printf 'megacave' ;;
        *) return 1 ;;
    esac
}

# The mode of a new session: CAVEMAN_DEFAULT_MODE, else defaultMode in the
# config file, else caveman. "manual", as upstream calls it, is off until asked.
caveman_default_mode() {
    local config="${XDG_CONFIG_HOME:-$HOME/.config}/caveman/config.json" from_file="" name
    if [ -f "$config" ] && command -v jq >/dev/null 2>&1; then
        from_file=$(jq -r '.defaultMode // ""' "$config" 2>/dev/null)
    fi
    for name in "${CAVEMAN_DEFAULT_MODE:-}" "$from_file"; do
        name=$(printf '%s' "$name" | tr '[:upper:]' '[:lower:]')
        case "$name" in
            off | manual) printf 'off'; return 0 ;;
        esac
        caveman_mode "$name" && return 0
    done
    printf 'caveman'
}

# The rules of a mode: its skill without the frontmatter. $1 is the folder of
# the hooks.
caveman_rules() {
    local skill="$1/../skills/$2/SKILL.md"
    if [ -f "$skill" ]; then
        awk 'NR == 1 && $0 == "---" { fm = 1; next } fm && $0 == "---" { fm = 0; next } !fm' "$skill"
    else
        printf 'Respond terse like smart caveman. All technical substance stay. Only fluff die. Code, commits and documents: write normal.'
    fi
}

# Best-effort symlink-safe write: refuses if flag is a symlink, writes via
# temp + rename with 0600 perms. Silent on any filesystem error.
caveman_write_flag() {
    local mode=$1 flag dir tmp
    flag=$(caveman_flag_path)
    dir=$(dirname "$flag")
    [ -d "$dir" ] || mkdir -p "$dir" 2>/dev/null || return 0
    if [ -L "$flag" ]; then return 0; fi
    tmp="$dir/.caveman-active.$$.$(date +%s 2>/dev/null || printf 0)"
    ( umask 077 && printf '%s' "$mode" > "$tmp" ) 2>/dev/null || { rm -f -- "$tmp" 2>/dev/null; return 0; }
    mv -f -- "$tmp" "$flag" 2>/dev/null || rm -f -- "$tmp" 2>/dev/null
}

caveman_clear_flag() {
    rm -f -- "$(caveman_flag_path)" 2>/dev/null || true
}

# Symlink-safe, size-capped, whitelist-validated read. Echoes the mode on
# success; returns non-zero on any anomaly (no output).
caveman_read_flag() {
    local flag mode size
    flag=$(caveman_flag_path)
    [ -L "$flag" ] && return 1
    [ -f "$flag" ] || return 1
    size=$(wc -c < "$flag" 2>/dev/null | tr -d ' ')
    [ -z "$size" ] && return 1
    [ "$size" -gt "$CAVEMAN_MAX_FLAG_BYTES" ] && return 1
    mode=$(head -c "$CAVEMAN_MAX_FLAG_BYTES" "$flag" 2>/dev/null \
        | tr -d '\n\r' \
        | tr '[:upper:]' '[:lower:]' \
        | tr -cd 'a-z0-9-')
    caveman_mode "$mode"
}
