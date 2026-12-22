#!/usr/bin/env bash
# Tests for check-tdd.sh. Run: bash .claude/hooks/test-check-tdd.sh (or make test-hooks)
set -uo pipefail

HOOK="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-tdd.sh"
PASS=0
FAIL=0

# run <expect: allow|block> <description> <file_path> [files to pre-create...]
run() {
  local expect="$1" desc="$2" file="$3"
  shift 3

  local sandbox
  sandbox=$(mktemp -d)
  for f in "$@"; do
    mkdir -p "$sandbox/$(dirname "$f")"
    : > "$sandbox/$f"
  done
  mkdir -p "$sandbox/$(dirname "$file")"

  local out actual=allow
  out=$(printf '{"tool_input":{"file_path":"%s"}}' "$sandbox/$file" | bash "$HOOK" 2>/dev/null)
  grep -q '"continue":false' <<<"$out" && actual=block

  if [[ "$actual" == "$expect" ]]; then
    PASS=$((PASS + 1))
    printf '  ok   %s\n' "$desc"
  else
    FAIL=$((FAIL + 1))
    printf '  FAIL %s (expected %s, got %s)\n' "$desc" "$expect" "$actual"
  fi

  rm -rf "$sandbox"
}

echo "check-tdd.sh"
run block "package with no test"           internal/cli/root.go
run block "a test in another package"      internal/cli/root.go  internal/config/config_test.go
run allow "package with a test"            internal/cli/root.go  internal/cli/root_test.go
run allow "a test itself"                  internal/cli/root_test.go
run allow "thin entrypoint under cmd/"     cmd/frip/main.go
run allow "not a Go file"                  README.md

echo
printf 'passed %d, failed %d\n' "$PASS" "$FAIL"
[[ "$FAIL" -eq 0 ]]
