#!/usr/bin/env bash
# Tests for check-shared-files.sh. Run: bash .claude/hooks/test-check-shared-files.sh
# (or make test-hooks)
set -uo pipefail

HOOK="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-shared-files.sh"
HOOK_BASH="${HOOK_BASH:-bash}" # such as macOS's 3.2
PASS=0
FAIL=0

SANDBOX=$(mktemp -d)
trap 'rm -rf "$SANDBOX"' EXIT
REPO="$SANDBOX/repo"
mkdir -p "$REPO/server/mk" "$REPO/.agents/skills/tdd" "$REPO/.claude/skills"
ln -s ../../.agents/skills/tdd "$REPO/.claude/skills/tdd"
git init -q -b main "$REPO"
git -C "$REPO" -c user.name=t -c user.email=t@example.com commit -q --allow-empty -m init

managed() {
  cat >"$REPO/.fripouille.yml" <<'YML'
# Created by frip discover.
components:
  .: {function: unknown}
synced:
  .:
    make/common: {version: 1, path: mk/common.mk}
    make/python: {version: 1, path: mk/python.mk}
    github/settings: {version: 3, path: infra/modules/repository/main.tf}
    github/ci-go: {version: 1, path: .github/workflows/ci-go.yml}
    github/release-python: {version: 1, path: .github/workflows/release-python.yml}
    github/release-swift: {version: 1, path: .github/workflows/release-swift.yml}
    agents/common: {version: 1, path: .agents/rules/common.md}
    agents/tdd: {version: 1, path: .agents/rules/tdd.md}
    tooling/golangci-lint: {version: 1, path: .golangci.yml}
    tooling/gitignore: {version: 1, path: .gitignore}
    tooling/swiftlint: {version: 1, path: swiftlint.shared.yml}
    docs/contributing: {version: 1, path: CONTRIBUTING.md}
    docs/license: {version: 1, path: LICENSE}
  extension:
    tooling/browser-extension: {version: 1, path: extension/eslint.extension.js}
    tooling/eslint: {version: 1, path: extension/eslint.shared.js}
  server:
    tooling/ruff: {version: 1, path: server/ruff.shared.toml}
    make/python:
      version: 1
      path: "server/mk/python.mk"
not_needed:
  .: [make/go]
YML
}

# run <expect: silent|remind> <description> <branch, or "" for none> <file> [<text of the reason>...]
run() {
  local expect="$1" desc="$2" branch="$3" file="$4"
  shift 4
  if [[ -n "$branch" ]]; then
    git -C "$REPO" checkout -q -B "$branch"
  else
    git -C "$REPO" checkout -q --detach
  fi

  local out actual=silent text
  # From another folder: a session can have several repositories.
  out=$(cd "$SANDBOX" && jq -nc --arg file "$file" \
    '{tool_name:"Edit",tool_input:{file_path:$file}}' | "$HOOK_BASH" "$HOOK" 2>&1)
  if jq -e '.hookSpecificOutput | .hookEventName == "PreToolUse" and (.additionalContext | length > 0) and (has("permissionDecision") | not)' <<<"$out" >/dev/null 2>&1; then
    actual=remind
  elif [[ -n "$out" ]]; then
    actual="noise"
  fi
  for text in "$@"; do
    grep -qF -- "$text" <<<"$out" || actual="$actual, without \"$text\""
  done

  if [[ "$actual" == "$expect" ]]; then
    PASS=$((PASS + 1))
    printf '  ok   %s\n' "$desc"
  else
    FAIL=$((FAIL + 1))
    printf '  FAIL %s (expected %s, got %s)\n' "$desc" "$expect" "$actual"
    [[ -n "$out" ]] && printf '       output: %s\n' "$out"
  fi
}

managed

# --- shared files -------------------------------------------------------------
run remind "shared include"             72-feature-retire-cli "$REPO/mk/python.mk" mk/python.mk make/python Makefile "the user agreed"
run remind "a new helper of an include" fix-typo "$REPO/mk/python/new.sh"
run remind "file that is not listed"    fix-typo "$REPO/infra/versions.tf" github/settings infra/main.tf
run remind "shared checks"              fix-typo "$REPO/.github/workflows/ci-go.yml" github/ci-go .github/scripts/ci-setup.sh
run remind "script of a release"        fix-typo "$REPO/.github/scripts/release-python.sh" github/release-python
run remind "script in a release folder" fix-typo "$REPO/.github/scripts/release-swift/next-version.sh" github/release-swift
run remind "component in a folder"      fix-typo "$REPO/server/mk/python.mk"
run remind "shared rule"                fix-typo "$REPO/.agents/rules/common.md" agents/common AGENTS.md
run remind "shared linter settings"     fix-typo "$REPO/.golangci.yml" tooling/golangci-lint //nolint
run remind "shared ruff settings"       fix-typo "$REPO/server/ruff.shared.toml" tooling/ruff .ruff.toml
run remind "a file with a shared block"  fix-typo "$REPO/.gitignore" "Some lines of .gitignore" "# frip:begin tooling/gitignore" "own, to change freely"
mkdir -p "$REPO/.github"
printf 'updates:\n# frip:begin tooling/dependabot\n# frip:end tooling/dependabot\n' >"$REPO/.github/dependabot.yml"
run remind "a block frip works out"     fix-typo "$REPO/.github/dependabot.yml" "Some lines of .github/dependabot.yml" "# frip:begin tooling/dependabot" "same ecosystem and directory" "frip update"
printf 'updates:\n' >"$REPO/.github/dependabot.yml"
run silent "the same file without it"   fix-typo "$REPO/.github/dependabot.yml"
run remind "shared contributing guide"  fix-typo "$REPO/CONTRIBUTING.md" docs/contributing docs/developer-guide.md
run remind "shared licence"             fix-typo "$REPO/LICENSE" docs/license "changes the terms"
run remind "shared SwiftLint settings"  fix-typo "$REPO/swiftlint.shared.yml" tooling/swiftlint .swiftlint.yml
run remind "SwiftLint in tests"         fix-typo "$REPO/Tests/.swiftlint.yml" tooling/swiftlint
run remind "shared ESLint settings"     fix-typo "$REPO/extension/eslint.shared.js" tooling/eslint eslint.config.js
run remind "extension's test setup"     fix-typo "$REPO/extension/tests/setup/fake-browser.setup.ts" tooling/browser-extension vitest.config.ts
run remind "extension's Vitest types" fix-typo "$REPO/extension/vitest.extension.d.ts" tooling/browser-extension
run remind "skill through its link"     fix-typo "$REPO/.claude/skills/tdd/SKILL.md"
run remind "this hook"                  fix-typo "$REPO/.claude/hooks/check-shared-files.sh"
run remind "no branch"                  "" "$REPO/mk/python.mk"

# --- the repository's own -------------------------------------------------------
for file in README.md docs/developer-guide.md Makefile mk/release.mk mk/python.mk.bak infra/main.tf infra/imports.tf AGENTS.md .claude/settings.json server/.ruff.toml \
  .pre-commit-config.yaml extension/.gitignore .swiftlint.yml extension/eslint.config.js extension/vitest.config.ts svelte.config.js extension/tests/setup/ours.setup.ts \
  .agents/skills/ours/SKILL.md .agents/skills/python/SKILL.md .fripouille.yml .github/workflows/ci.yml .github/scripts/ours.sh .github/workflows/release.yml; do
  run silent "own $file" fix-typo "$REPO/$file"
done
run silent "unit it does not have"      fix-typo "$REPO/mk/go.mk"
run silent "outside any repository"     fix-typo "$SANDBOX/mk/python.mk"

# --- whatever the branch ----------------------------------------------------------
run remind "improvement"               chore-frip-make-python "$REPO/mk/python.mk" mk/python.mk
run remind "conflict in an update"     frip/update-2026-12-28-1 "$REPO/mk/python.mk" mk/python.mk

# --- not managed ------------------------------------------------------------------
rm "$REPO/.fripouille.yml"
run silent "no .fripouille.yml"         fix-typo "$REPO/mk/common.mk"
printf 'components:\n  .: {function: cli}\n' >"$REPO/.fripouille.yml"
run silent "nothing under synced"       fix-typo "$REPO/mk/common.mk"

echo
printf 'passed %d, failed %d\n' "$PASS" "$FAIL"
[[ "$FAIL" -eq 0 ]]
