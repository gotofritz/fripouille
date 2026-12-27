#!/usr/bin/env bash
# Tests for check-tdd.sh. Run: bash .claude/hooks/test-check-tdd.sh (or make test-hooks)
# HOOK_BASH runs the hook with another bash, such as macOS's 3.2.
set -uo pipefail

HOOK="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-tdd.sh"
HOOK_BASH="${HOOK_BASH:-bash}"
PASS=0
FAIL=0

# run <allow|block> <description> <file> [<path> or <path>=<content> to have there...]
# COMMIT=1 commits those files first. TEXT is what the tool writes, and TOOL the tool: Write unless set.
run() {
  local expect="$1" desc="$2" file="$3"
  shift 3

  local sandbox
  sandbox=$(cd "$(mktemp -d)" && pwd -P)
  (cd "$sandbox" && git init -q .)
  local spec path
  for spec in "$@"; do
    path="${spec%%=*}"
    mkdir -p "$sandbox/$(dirname "$path")"
    case "$spec" in
      *=*) printf '%s\n' "${spec#*=}" >"$sandbox/$path" ;;
      *) : >"$sandbox/$path" ;;
    esac
  done

  [[ -n "${COMMIT:-}" ]] && (cd "$sandbox" && git add . && git -c user.name=t -c user.email=t@example.com commit -qm init)

  local field=content out actual=allow
  [[ "${TOOL:-Write}" == Edit ]] && field=new_string
  out=$(cd "$sandbox" && jq -nc --arg file "$sandbox/$file" --arg field "$field" --arg text "${TEXT:-}" \
    '{tool_input:{file_path:$file,($field):$text}}' | "$HOOK_BASH" "$HOOK" 2>&1)
  if jq -e '.continue == false and (.stopReason | startswith("TDD violation"))' <<<"$out" >/dev/null 2>&1; then
    actual=block
  elif [[ -n "$out" ]]; then
    actual="'$out'"
  fi

  if [[ "$actual" == "$expect" ]]; then
    PASS=$((PASS + 1))
    printf '  ok   %s\n' "$desc"
  else
    FAIL=$((FAIL + 1))
    printf '  FAIL %s (expected %s, got %s)\n' "$desc" "$expect" "$actual"
  fi
  rm -rf "$sandbox"
}

echo "check-tdd.sh: Go"
run block "package with no test"           internal/cli/root.go
run block "a test in another package"      internal/cli/root.go  internal/config/config_test.go
run allow "package with a test"            internal/cli/root.go  internal/cli/root_test.go
run allow "a test itself"                  internal/cli/root_test.go
run allow "thin entrypoint under cmd/"     cmd/frip/main.go
run allow "main.go at the top"             main.go
run block "another file at the top"        slug.go

echo "check-tdd.sh: Python"
run block "module with no test"                  src/app/katas.py
run block "nested module with no test"           src/app/store/log.py
run block "src/ in a part of the repository"     server/src/app/katas.py
run block "package with no src/"                 app/katas.py            app/__init__.py
run allow "test at the top of tests/"            src/app/katas.py        tests/test_katas.py
run allow "mirrored tests/ tree"                 src/app/store/log.py    tests/store/test_log.py
run allow "test in another folder"               src/app/store/log.py    tests/test_log.py
run allow "suffixed test name"                   src/app/katas.py        tests/katas_test.py
run allow "tests/ in the same part"              server/src/app/katas.py server/tests/test_katas.py
run allow "package beside tests/"                app/katas.py            app/__init__.py  tests/test_katas.py
run block "tests/ in another part"               server/src/app/katas.py client/tests/test_katas.py
run block "unrelated stem does not count"        src/app/katas.py        tests/test_store.py
run block "a longer stem does not count"         src/app/katas.py        tests/test_katas_extra.py
run block "a test outside tests/ does not count" src/app/katas.py        scratch/test_katas.py
COMMIT=1 run allow "a committed module"          src/app/katas.py        src/app/katas.py
run block "one that is not committed yet"        src/app/katas.py        src/app/katas.py
run allow "Django's wiring"                      src/app/urls.py
run allow "package __init__"                     src/app/__init__.py
run allow "__main__ entrypoint"                  src/app/__main__.py
run allow "conftest"                             tests/conftest.py
run allow "a test itself"                        tests/test_katas.py
run allow "file under tests/"                    tests/helpers.py        tests/__init__.py
run allow "migration"                            src/app/migrations/0001_initial.py
run allow "script"                               scripts/tool.py

TESTMOD='#[cfg(test)]
mod tests { #[test] fn it_works() {} }'
echo "check-tdd.sh: Rust"
run block "new module, no test"             crates/core/src/redact.rs
run block "plain src/ at the root"          src/redact.rs
run block "nested module, no test"          crates/core/src/db/pool.rs
run block "tests/ for another stem"         crates/core/src/redact.rs  crates/core/tests/segment.rs
run block "another crate's tests"           crates/core/src/redact.rs  crates/cli/tests/redact.rs
TOOL=Edit TEXT='fn more() {}' run block "edit of a module with no test" crates/core/src/redact.rs 'crates/core/src/redact.rs=pub fn redact() {}'
TOOL=Edit TEXT='fn more() {}' run allow "edit of a file that has tests" crates/core/src/redact.rs "crates/core/src/redact.rs=$TESTMOD"
TOOL=Edit TEXT="$TESTMOD" run allow "edit that adds the tests" crates/core/src/redact.rs 'crates/core/src/redact.rs=pub fn redact() {}'
TEXT="pub fn redact() {}
$TESTMOD" run allow "new module with its tests" crates/core/src/redact.rs
TEXT="$TESTMOD" run allow "the same in a root src/" src/redact.rs
run allow "tests/<stem>.rs"                 crates/core/src/redact.rs  crates/core/tests/redact.rs
run allow "tests/<stem>_*.rs"               crates/core/src/redact.rs  crates/core/tests/redact_secrets.rs
run allow "tests/<stem>/"                   crates/core/src/redact.rs  crates/core/tests/redact/main.rs
run allow "main.rs"                         crates/cli/src/main.rs
run allow "lib.rs"                          crates/core/src/lib.rs
run allow "mod.rs"                          crates/core/src/db/mod.rs
run allow "build.rs"                        crates/core/build.rs
run allow "integration test itself"         crates/core/tests/redact.rs
run allow "bench"                           crates/core/benches/redact.rs
run allow "example"                         crates/core/examples/demo.rs
run allow ".rs outside src/"                scripts/gen.rs

echo "check-tdd.sh: Swift"
run block "module with no tests"            Sources/Domain/Task.swift
run block "tests of another module"         Sources/Domain/Task.swift  Tests/StoreTests/LogTests.swift
run allow "module with tests"               Sources/Domain/Task.swift  Tests/DomainTests/AnyTests.swift
run allow "nested file"                     Sources/Domain/Plan/Day.swift  Tests/DomainTests/Plan/DayTests.swift
run allow "main.swift"                      Sources/tool/main.swift
run allow "a test itself"                   Tests/DomainTests/TaskTests.swift
run allow "app target"                      App/Views/TaskView.swift
run allow "manifest"                        Package.swift

echo "check-tdd.sh: TypeScript and Svelte"
# ts <allow|block> <description> <file> [files...]: in a package at the top.
ts() { run "$@" package.json; }
ts block "bare .ts module with no test"        src/card/draft.ts
ts block "bare .svelte component with no test" src/ui/CardEditor.svelte
ts block "bare .tsx module with no test"       src/ui/Panel.tsx
ts allow "sibling .test.ts"          src/card/draft.ts  src/card/draft.test.ts
ts allow "sibling .spec.ts"          src/card/draft.ts  src/card/draft.spec.ts
ts allow "sibling __tests__/"        src/card/draft.ts  src/card/__tests__/draft.test.ts
ts allow "mirrored tests/ tree"      src/card/draft.ts  tests/card/draft.test.ts
ts allow "component test"            src/ui/CardEditor.svelte  src/ui/CardEditor.test.ts
ts allow "component .svelte.test.ts" src/ui/CardEditor.svelte  src/ui/CardEditor.svelte.test.ts
ts block "unrelated stem does not count" src/card/draft.ts  src/card/render.test.ts
ts block "a test of a dependency"    src/card/draft.ts  node_modules/x/draft.test.ts
ts allow "the .test.ts itself"       src/card/draft.test.ts
ts allow "the .spec.ts itself"       src/card/draft.spec.ts
ts allow "file under tests/"         tests/integration/flow.ts
ts allow "file under __tests__/"     src/card/__tests__/helpers.ts
ts allow "file under __mocks__/"     src/card/__mocks__/anki.ts
ts allow "fixture file"              src/card/fixtures/page.ts
ts allow "config file"               wxt.config.ts
ts allow "vitest config"             vitest.config.ts
ts allow "setup file"                vitest.setup.ts
ts allow "ambient types"             src/globals.d.ts
ts allow "types module"              src/card/types.ts
ts allow "suffixed types"            src/card/draft.types.ts
ts allow "barrel"                    src/card/index.ts
ts allow "WXT entrypoint"            entrypoints/background.ts
ts allow "nested entrypoint"         src/entrypoints/sidepanel/main.ts
ts allow "preview harness"           preview/main.ts
ts allow "generated output"          dist/chunk.ts
ts allow "WXT build output"          .output/firefox-mv3/chunk.ts
ts allow "dependency"                node_modules/pkg/index.ts
run block "package in a folder"      extension/src/card/draft.ts  extension/package.json
run allow "its test"                 extension/src/card/draft.ts  extension/package.json  extension/tests/draft.test.ts
run block "a test outside the package does not count" extension/src/card/draft.ts  extension/package.json  server/tests/draft.test.ts
run allow "a .ts in no package"      server/static/app.ts  extension/package.json

echo "check-tdd.sh: everything else"
run allow "markdown"        docs/plan.md
run allow "toml"            pyproject.toml
run allow "css"             src/app.css
run allow "shell script"    shell/tool.bash
run allow "hook script"     .claude/hooks/check-tdd.sh
run allow "file of a skill" .agents/skills/x/src/tool.py
SKIP_TDD_HOOK=1 run allow "SKIP_TDD_HOOK=1" internal/cli/root.go

echo
printf 'passed %d, failed %d\n' "$PASS" "$FAIL"
[[ "$FAIL" -eq 0 ]]
