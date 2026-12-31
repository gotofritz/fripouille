package strand_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

// The hook cannot ask frip what a unit holds, so it has a table of its own.
// This keeps the two the same.
func TestSharedFilesHook_knowsEveryUnit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hooks are written for macOS and Linux")
	}
	for _, tool := range []string{"bash", "git", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("the hook needs %s", tool)
		}
	}
	hook, err := filepath.Abs("../../.claude/hooks/check-shared-files.sh")
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "-b", "fix-typo", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	var units []strand.Unit
	synced := "synced:\n  .:\n"
	files := []string{ // most are in no unit
		"Makefile", "mk/release.mk", "infra/main.tf", "infra/imports.tf", ".github/workflows/ci.yml", "AGENTS.md",
		".claude/settings.json", ".claude/hooks/troglodyte-statusline.sh", ".claude/hooks/test-check-tdd.sh",
		".agents/rules/ours.md", ".agents/rules/deai.md", ".agents/skills/python/SKILL.md", ".agents/skills/tdd-ours/SKILL.md",
		".ruff.toml", "ruff.toml", "pyproject.toml", ".swiftlint.yml", "tsconfig.json", "eslint.config.js", "vitest.config.ts",
		"tests/setup/ours.setup.ts", "package.json",
	}
	for _, s := range strand.All() {
		uz, ok := s.(strand.Unitizer)
		if !ok {
			continue
		}
		for _, name := range uz.UnitNames(known) {
			if strand.Computed(s, name) {
				continue // its file is shared only with the block in it
			}
			for _, u := range uz.Units([]string{uz.Main(name)}, known) {
				units = append(units, u)
				synced += fmt.Sprintf("    %s/%s: {version: 1, path: %s}\n", s.Name(), name, u.Main)
				for _, entry := range u.Scope {
					entry = strings.Replace(entry, "*", "x", 1)
					files = append(files, entry)
					if filepath.Ext(entry) == "" && entry != "LICENSE" { // a folder
						files = append(files, entry+"/more/new.md")
					}
				}
			}
		}
	}
	if err := os.WriteFile(filepath.Join(repo, ".fripouille.yml"), []byte(synced), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			shared := false
			for _, u := range units {
				shared = shared || u.Holds(file)
			}
			cmd := exec.Command("bash", hook)
			cmd.Stdin = strings.NewReader(fmt.Sprintf(`{"tool_input":{"file_path":%q}}`, filepath.Join(repo, file)))
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(out), "permissionDecision") {
				t.Errorf("the hook decides about the edit: %s", out)
			}
			if reminded := strings.Contains(string(out), `"additionalContext"`); reminded != shared {
				t.Errorf("reminded = %v, want %v: the table in the hook and the units' Scope differ", reminded, shared)
			}
		})
	}
}
