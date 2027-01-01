package strand_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

func agentsUnits(t *testing.T) strand.Unitizer {
	t.Helper()
	u, ok := byName(t, "agents").(strand.Unitizer)
	if !ok {
		t.Fatal("agents strand is not a Unitizer")
	}
	return u
}

func TestAgents_includes(t *testing.T) {
	s := byName(t, "agents")
	for path, want := range map[string]bool{
		"AGENTS.md":                          true,
		"services/api/AGENTS.md":             true,
		"CLAUDE.md":                          true,
		"ui/GEMINI.md":                       true,
		".agents/skills/tdd/SKILL.md":        true,
		".claude/settings.json":              true,
		".claude/skills/tdd":                 true,
		".gemini/config.toml":                true,
		".mcp.json":                          true,
		".claude/settings.local.json":        false,
		"CLAUDE.local.md":                    false,
		".agents/rules/mine.local.md":        false,
		"ui/.mcp.json":                       false,
		"services/api/.claude/settings.json": false,
		"docs/AGENTS.md.bak":                 false,
		"README.md":                          false,
	} {
		if got := s.Includes(path); got != want {
			t.Errorf("Includes(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestStrands_noSharedPath(t *testing.T) {
	for _, path := range []string{
		"AGENTS.md", "Makefile", "mk/go.mk", ".github/workflows/ci.yml", "infra/main.tf", ".mcp.json",
		".ruff.toml", "ui/ruff.shared.toml", ".golangci.yml", ".agents/skills/x/ruff.toml",
		".agents/skills/x/Makefile", ".claude/skills/x/go.mk", ".gemini/x/main.tf", ".claude/x/prod.tfvars",
	} {
		var in []string
		for _, s := range strand.All() {
			if s.Includes(path) {
				in = append(in, s.Name())
			}
		}
		if len(in) != 1 {
			t.Errorf("%s belongs to %v, want one strand", path, in)
		}
	}
}

func TestAgents_units(t *testing.T) {
	files := map[string][]string{
		"tdd": {
			".agents/rules/tdd.md", ".agents/skills/tdd/SKILL.md", ".agents/skills/tdd/references/more.md",
			".claude/hooks/check-tdd.sh", ".claude/skills/tdd",
		},
		"common":            {".agents/rules/common.md", ".claude/hooks/check-branch-name.sh", ".claude/hooks/check-shared-files.sh"},
		"cli":               {".agents/rules/cli.md"},
		"share-improvement": {".agents/skills/share-improvement/SKILL.md", ".claude/skills/share-improvement"},
		"django":            {".agents/rules/django.md"},
		"fastapi":           {".agents/rules/fastapi.md"},
		"browser-extension": {".agents/rules/browser-extension.md"},
		"openspec":          {".agents/rules/openspec.md", ".agents/skills/openspec-explore/SKILL.md", ".agents/skills/openspec/SKILL.md", ".claude/skills/openspec", ".claude/skills/openspec-explore"},
		"troglodyte":        {".agents/skills/troglodyte-ultra/SKILL.md", ".agents/skills/troglodyte/SKILL.md", ".claude/hooks/troglodyte-activate.sh", ".claude/hooks/troglodyte-config.sh", ".claude/skills/troglodyte", ".claude/skills/troglodyte-ultra"},
	}
	all := []string{ // in no unit
		"AGENTS.md", ".claude/hooks/troglodyte-statusline.sh", ".claude/hooks/test-check-tdd.sh", ".claude/settings.json",
		".claude/skills/next-priority-issue/SKILL.md", ".agents/skills/tddish/SKILL.md", ".agents/rules/ours.md",
		// These have no main file.
		".claude/skills/deai", ".claude/hooks/ponytail-config.sh",
	}
	for _, f := range files {
		all = append(all, f...)
	}
	got := map[string][]string{}
	var names []string
	for _, u := range agentsUnits(t).Units(all, known) {
		got[u.Name] = u.Files
		names = append(names, u.Name)
		if u.Base != "" || !slices.Contains(u.Files, u.Main) || u.Main != agentsUnits(t).Main(u.Name) {
			t.Errorf("unit = %+v", u)
		}
		for _, f := range all {
			if u.Holds(f) != slices.Contains(files[u.Name], f) {
				t.Errorf("%s: Holds(%s) = %v", u.Name, f, u.Holds(f))
			}
		}
	}
	if !reflect.DeepEqual(got, files) {
		t.Errorf("units = %v, want %v", got, files)
	}
	if !slices.IsSorted(names) {
		t.Errorf("units are not sorted: %v", names)
	}
}

func TestAgents_expected(t *testing.T) {
	uz := agentsUnits(t)
	everywhere := []string{"common", "deai", "openspec", "ponytail", "share-improvement", "tdd", "troglodyte"}
	for _, tt := range []struct {
		place strand.Place
		more  []string
	}{
		{strand.Place{}, nil},
		{strand.Place{Languages: []string{"go"}, Tags: []string{"cli"}}, []string{"cli", "go"}},
		{strand.Place{Languages: []string{"python", "typescript"}}, []string{"python", "typescript"}},
		{strand.Place{Languages: []string{"python"}, Tags: []string{"django", "htmx"}}, []string{"django", "htmx", "python"}},
		{strand.Place{Languages: []string{"python"}, Tags: []string{"fastapi"}}, []string{"fastapi", "python"}},
		{strand.Place{Languages: []string{"python"}, Tags: []string{"cli", "htmx", "starlette"}}, []string{"cli", "htmx", "python", "starlette"}},
		{strand.Place{Languages: []string{"typescript"}, Tags: []string{"browser-extension"}}, []string{"browser-extension", "typescript"}},
		{strand.Place{Languages: []string{"rust"}}, []string{"rust"}},
		{strand.Place{Languages: []string{"swift"}, Tags: []string{"app"}}, []string{"swift"}},
	} {
		want := append(slices.Clone(everywhere), tt.more...)
		slices.Sort(want)
		if got := uz.Expected(tt.place); !reflect.DeepEqual(got, want) {
			t.Errorf("Expected(%+v) = %v, want %v", tt.place, got, want)
		}
	}
	want := []string{"browser-extension", "cli", "common", "deai", "django", "fastapi", "go", "htmx", "openspec", "ponytail", "python", "rust", "share-improvement", "starlette", "swift", "tdd", "troglodyte", "typescript"}
	if got := uz.UnitNames(known); !reflect.DeepEqual(got, want) {
		t.Errorf("UnitNames() = %v, want %v", got, want)
	}
	if got := uz.NotUnit("lean", known); !strings.Contains(got, "lean is not a unit of the agents strand") || !strings.Contains(got, "troglodyte and typescript") {
		t.Errorf("NotUnit() = %q", got)
	}
	if uz.Main("lean") != "" || !strand.RepositoryWide(byName(t, "agents")) || !strand.IsUnitKey("agents/tdd", known) {
		t.Error("want no main file for another name, and units of the whole repository")
	}
}

func wirer(t *testing.T) strand.Wirer {
	t.Helper()
	w, ok := byName(t, "agents").(strand.Wirer)
	if !ok {
		t.Fatal("agents strand is not a Wirer")
	}
	return w
}

func TestAgents_gaps(t *testing.T) {
	const agents, settings = "AGENTS.md", ".claude/settings.json"
	for name, tt := range map[string]struct {
		units []string
		files map[string]string
		want  map[string][]string
	}{
		"everything there": {
			[]string{"go", "tdd"},
			map[string]string{agents: "# x\r\n\r\n@.agents/rules/go.md\r\n- @.agents/rules/tdd.md\r\n", settings: `"bash .claude/hooks/check-tdd.sh"`},
			map[string][]string{},
		},
		"rule not imported": {
			[]string{"go"}, map[string]string{agents: "See `@.agents/rules/go.md` and @.agents/rules/golang.md\n"},
			map[string][]string{agents: {"@.agents/rules/go.md"}},
		},
		"no AGENTS.md": {
			[]string{"common"}, map[string]string{settings: ".claude/hooks/check-branch-name.sh .claude/hooks/check-shared-files.sh"},
			map[string][]string{agents: {"@.agents/rules/common.md"}},
		},
		"hook not run": {
			[]string{"tdd"}, map[string]string{agents: "@.agents/rules/tdd.md"},
			map[string][]string{settings: {".claude/hooks/check-tdd.sh"}},
		},
		"one hook of two not run": {
			[]string{"common"}, map[string]string{agents: "@.agents/rules/common.md", settings: ".claude/hooks/check-branch-name.sh"},
			map[string][]string{settings: {".claude/hooks/check-shared-files.sh"}},
		},
		"helper of a hook": {
			[]string{"troglodyte"}, map[string]string{settings: ".claude/hooks/troglodyte-activate.sh .claude/hooks/troglodyte-mode-tracker.sh"},
			map[string][]string{},
		},
		"skill only": {[]string{"deai", "share-improvement"}, nil, map[string][]string{}},
	} {
		t.Run(name, func(t *testing.T) {
			got := map[string][]string{}
			for _, g := range wirer(t).Gaps(tt.units, func(f string) string { return tt.files[f] }) {
				got[g.File] = g.Missing
				for _, m := range g.Missing {
					if !strings.Contains(g.Text, m) {
						t.Errorf("text %q lacks %s", g.Text, m)
					}
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Gaps() = %v, want %v", got, tt.want)
			}
		})
	}
}

// @openspec strand-agents#import-added
// @openspec strand-agents#several-rules
// @openspec strand-agents#imports-in-a-list
// @openspec strand-agents#example-further-down
func TestAgents_fill(t *testing.T) {
	const tdd, cli, htmx = "@.agents/rules/tdd.md", "@.agents/rules/cli.md", "@.agents/rules/htmx.md"
	f, ok := wirer(t).(strand.Filler)
	if !ok {
		t.Fatal("agents strand is not a Filler")
	}
	for name, tt := range map[string]struct {
		content string
		missing []string
		want    string // "" when it is for the user
	}{
		"one":                  {"# x\n\n" + tdd + "\n\nOurs\n", []string{cli}, "# x\n\n" + tdd + "\n" + cli + "\n\nOurs\n"},
		"several":              {tdd + "\nOurs\n", []string{cli, htmx}, tdd + "\n" + cli + "\n" + htmx + "\nOurs\n"},
		"list and CRLF":        {"x\r\n  - " + tdd + "\r\n\r\nOurs\r\n", []string{cli}, "x\r\n  - " + tdd + "\r\n  - " + cli + "\r\n\r\nOurs\r\n"},
		"example further down": {tdd + "\n\n~~~\n" + tdd + "\n~~~\n", []string{cli}, tdd + "\n" + cli + "\n\n~~~\n" + tdd + "\n~~~\n"},
		"no newline at end":    {"x\n" + tdd, []string{cli, htmx}, "x\n" + tdd + "\n" + cli + "\n" + htmx},
		"CRLF, none at end":    {"x\r\n" + tdd, []string{cli}, "x\r\n" + tdd + "\r\n" + cli},
		"own import first":     {"@docs/a.md\n" + tdd + "\n@docs/b.md\n", []string{cli}, "@docs/a.md\n" + tdd + "\n" + cli + "\n@docs/b.md\n"},
		"no imports":           {"# x\nSee " + tdd + "\n@docs/a.md\n", []string{cli}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := f.Fill(strand.Gap{File: "AGENTS.md", Missing: tt.missing}, tt.content)
			if ok != (tt.want != "") || ok && got != tt.want {
				t.Errorf("Fill() = %q, %v, want %q", got, ok, tt.want)
			}
		})
	}
	if _, ok := f.Fill(strand.Gap{File: ".claude/settings.json", Missing: []string{"x.sh"}}, tdd+"\n"); ok {
		t.Error("the settings of Claude Code are not left to the user")
	}
}

func TestAgents_starters(t *testing.T) {
	w := wirer(t)
	units := []string{"common", "deai", "openspec", "python", "tdd", "troglodyte"}
	got := w.Starters(units, nil)
	if len(got) != 3 || got["CLAUDE.md"] != "@AGENTS.md\n" {
		t.Errorf("starters = %v", got)
	}
	if gaps := w.Gaps(units, func(f string) string { return got[f] }); len(gaps) != 0 {
		t.Errorf("a starter lacks %+v", gaps)
	}
	const imports = "@.agents/rules/common.md\n@.agents/rules/tdd.md\n@.agents/rules/openspec.md\n@.agents/rules/python.md\n"
	if !strings.Contains(got["AGENTS.md"], imports) {
		t.Errorf("AGENTS.md = %s\nwant the imports, the widest first", got["AGENTS.md"])
	}
	var settings struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Type, Command string }
		}
	}
	if err := json.Unmarshal([]byte(got[".claude/settings.json"]), &settings); err != nil {
		t.Fatal(err)
	}
	if h := settings.Hooks; len(h["PreToolUse"]) != 3 || len(h["SessionStart"]) != 1 || len(h["UserPromptSubmit"]) != 1 ||
		h["SessionStart"][0].Hooks[0].Command != `bash "$CLAUDE_PROJECT_DIR"/.claude/hooks/troglodyte-activate.sh` {
		t.Errorf("hooks = %+v", h)
	}
	if strings.Contains(got[".claude/settings.json"], "troglodyte-config.sh") {
		t.Error("the settings run a helper")
	}
	if got := w.Starters([]string{"deai"}, nil); len(got) != 0 {
		t.Errorf("starters for a skill alone = %v, want none", got)
	}
}
