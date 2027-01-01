package status_test

import (
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

func TestRun_agents(t *testing.T) {
	root := t.TempDir()
	const agents = "AGENTS.md"
	repoWith(t, filepath.Join(root, "wired"), "components: {}\n", map[string][]byte{
		agents: []byte("@.agents/rules/tdd.md\n"), ".agents/rules/tdd.md": []byte("x\n"),
		".claude/settings.json": []byte(`"bash .claude/hooks/check-tdd.sh"`), ".claude/settings.local.json": []byte("{}"),
		"services/api/AGENTS.md": []byte("x\n"), "services/api/go.mod": []byte("module x\n"),
	})
	repoWith(t, filepath.Join(root, "unwired"), "components: {}\nnot_needed:\n  .: [agents/common]\n", map[string][]byte{
		".agents/rules/tdd.md": []byte("x\n"), ".agents/rules/go.md": []byte("x\n"),
		"go.mod": []byte("module x\n"), ".agents/rules/python.md": []byte("x\n"), // python for other repositories only
	})
	repoWith(t, filepath.Join(root, "timbuktu"), "components:\n  .: { tags: [cli] }\n", map[string][]byte{"go.mod": []byte("module x\n"), "main.go": []byte("package main\n")})
	repoWith(t, filepath.Join(root, "yarkie"), "components:\n  .: {}\n", map[string][]byte{"pyproject.toml": []byte("[project]\n")})
	repoWith(t, filepath.Join(root, "miyagi"), "components:\n  .: { tags: [cli, starlette, htmx] }\n", map[string][]byte{"pyproject.toml": []byte("[project]\n")})
	repoWith(t, filepath.Join(root, "crm-jobs"), "components: {}\n", map[string][]byte{"pyproject.toml": []byte("[project]\n"), "manage.py": []byte("x\n")})

	repoWith(t, filepath.Join(root, "music-tools"), "components:\n  .: { tags: [fastapi, starlette, htmx] }\n", map[string][]byte{"pyproject.toml": []byte("[project]\n")})
	repoWith(t, filepath.Join(root, "anklipper"), "components: {}\n", map[string][]byte{"package.json": []byte("{}"), "tsconfig.json": []byte("{}"), "wxt.config.ts": []byte("x\n")})
	repoWith(t, filepath.Join(root, "site"), "components: {}\n", map[string][]byte{"package.json": []byte("{}"), "tsconfig.json": []byte("{}"), "vite.config.ts": []byte("x\n")})

	units := map[string]hub.Unit{}
	for _, name := range []string{"common", "go", "python", "cli", "django", "fastapi", "starlette", "htmx", "browser-extension", "typescript", "tdd"} {
		units["agents/"+name] = hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	}
	res := run(t, status.Options{Root: root, Units: units, Strands: strandsNamed("agents")})
	if !reflect.DeepEqual(res.Report.Strands, []string{"agents"}) {
		t.Errorf("strands = %v", res.Report.Strands)
	}
	var files []string
	for comp, c := range res.Report.ByInstance["wired"].Strands["agents"].Components {
		for f := range c.Files {
			files = append(files, filepath.ToSlash(filepath.Join(comp, f)))
		}
	}
	if len(files) != 4 {
		t.Errorf("wired has %v, want four files and no local settings", files)
	}
	for name, want := range map[string][]string{
		"wired":       {"common", "go"},
		"unwired":     nil,
		"timbuktu":    {"cli", "common", "go", "tdd"},
		"yarkie":      {"common", "python", "tdd"},
		"miyagi":      {"cli", "common", "htmx", "python", "starlette", "tdd"},
		"crm-jobs":    {"common", "django", "python", "tdd"},
		"music-tools": {"common", "fastapi", "htmx", "python", "starlette", "tdd"},
		"anklipper":   {"browser-extension", "common", "tdd", "typescript"},
		"site":        {"common", "tdd", "typescript"},
	} {
		if got := res.Report.ByInstance[name].Strands["agents"].MissingUnits["."]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: missing = %v, want %v", name, got, want)
		}
	}
	sum := status.Summarize(res.Report).ByInstance
	if got := sum["wired"].Issues; len(got) != 2 { // units missing, and tdd unsynced
		t.Errorf("wired: issues = %q", got)
	}
	want := []string{
		"agents .: unit go is unsynced (latest 1)", "agents .: unit python is unsynced (latest 1)", "agents .: unit tdd is unsynced (latest 1)",
		"agents .: .claude/settings.json lacks .claude/hooks/check-tdd.sh",
		"agents .: AGENTS.md lacks @.agents/rules/tdd.md, @.agents/rules/go.md",
	}
	if got := sum["unwired"].Issues; !reflect.DeepEqual(got, want) {
		t.Errorf("unwired: issues = %q, want %q", got, want)
	}
}

// A link to a folder is a file like any other.
func TestRun_agentsLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
	dir := filepath.Join(t.TempDir(), "api")
	if err := gitx.WriteFile(filepath.Join(dir, ".claude", "skills", "deai"), gitx.Link("../../.agents/skills/deai")); err != nil {
		t.Fatal(err)
	}
	repoWith(t, dir, "components: {}\n", map[string][]byte{".agents/skills/deai/SKILL.md": []byte("x\n")})
	res := run(t, status.Options{Root: filepath.Dir(dir), Strands: strandsNamed("agents")})
	c := res.Report.ByInstance["api"].Strands["agents"].Components["."]
	if len(c.Files) != 2 || c.Files[".claude/skills/deai"].Fingerprint == "" || len(res.Warnings) != 0 {
		t.Errorf("files = %v, warnings = %v", c.Files, res.Warnings)
	}
}
