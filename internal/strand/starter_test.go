package strand_test

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

// golden compares got with a file in testdata; UPDATE_GOLDEN=1 writes it.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("%s:\n%s\nwant\n%s", name, got, want)
	}
}

func TestMakefile(t *testing.T) {
	golden(t, "Makefile.golden", strand.Makefile([]strand.Include{
		{Name: "go", Text: "# go\nBIN ?= $(error BIN is not set: give the binary's name in the Makefile, above \"include mk/go.mk\")\n" +
			"CMD ?= ./cmd/$(BIN)\nVERSION ?= $(shell git describe)\n"},
		{Name: "common", Text: "help:\n\t@echo help\n"},
	}))
	if got := strand.Makefile([]strand.Include{{Name: "common", Text: "help:\n"}}); got != "include mk/common.mk\n" {
		t.Errorf("Makefile() without settings = %q", got)
	}
}

func TestMissingIncludes(t *testing.T) {
	units := []strand.Include{{Name: "go"}, {Name: "common"}}
	for makefile, want := range map[string][]string{
		"help:\n\techo\n": {"include mk/common.mk", "include mk/go.mk"},
		"include mk/go.mk\n# include mk/common.mk\n":     {"include mk/common.mk"},
		"BIN := x\r\n-include mk/common.mk mk/go.mk\r\n": nil,
		"include $(wildcard mk/*.mk)\n":                  nil,
		"include ./mk/common.mk\nsinclude mk/go.mk # x":  nil,
	} {
		if got := strand.MissingIncludes(makefile, units); !reflect.DeepEqual(got, want) {
			t.Errorf("MissingIncludes(%q) = %q, want %q", makefile, got, want)
		}
	}
}

// Everything the module has an argument for, away from its default.
func fullSettings() strand.Settings {
	return strand.Settings{
		Name: "me.github.io", Description: `The "best" ${blog}, 100%{x} \o/`, Homepage: "https://me.github.io",
		Topics: []string{"blog", "hugo"}, IsTemplate: true, HasProjects: true, HasWiki: true, HasDiscussions: true,
		DefaultBranch: "trunk",
		Rulesets: []strand.Ruleset{
			{ID: 1, Name: "protect-main", Include: []string{"refs/heads/trunk"}, Checks: []string{"qa (3.14)", "title"}},
			{ID: 2, Name: "main", Include: []string{"~DEFAULT_BRANCH"}, Checks: []string{"qa (3.14)"}},
			{ID: 3, Name: "blocked branches", Include: []string{"refs/heads/claude/**"}},
		},
	}
}

func plainSettings() strand.Settings {
	return strand.Settings{Name: "miyagi", Description: "Katas", HasIssues: true, DefaultBranch: "main"}
}

func TestSettingsFiles(t *testing.T) {
	for name, s := range map[string]strand.Settings{"full": fullSettings(), "plain": plainSettings()} {
		files := strand.SettingsFiles(s)
		if len(files) != 2 {
			t.Fatalf("files = %v", files)
		}
		golden(t, name+"-main.tf.golden", files["infra/main.tf"])
		golden(t, name+"-imports.tf.golden", files["infra/imports.tf"])
	}
}

func TestSettingsFiles_rulesets(t *testing.T) {
	const block = "github_repository_ruleset.default_branch"
	rs := func(id int64, name string, include ...string) strand.Ruleset {
		return strand.Ruleset{ID: id, Name: name, Include: include}
	}
	excluded := rs(5, "no main", "~ALL")
	excluded.Exclude = []string{"refs/heads/main"}
	for _, tc := range []struct {
		name     string
		rulesets []strand.Ruleset
		want     string // the imported id, "" for none
		comment  string
	}{
		{"another name", []strand.Ruleset{rs(4, "protect-main", "~DEFAULT_BRANCH")}, "luthor:4", ""},
		{"by pattern", []strand.Ruleset{rs(4, "all", "refs/heads/**/*")}, "luthor:4", ""},
		{"other branches", []strand.Ruleset{rs(4, "releases", "refs/heads/v*"), excluded}, "", ""},
		{"several and none called main", []strand.Ruleset{rs(4, "a", "~ALL"), rs(5, "b", "refs/heads/ma*")}, "", `"a", "b"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := strand.SettingsFiles(strand.Settings{Name: "luthor", DefaultBranch: "main", Rulesets: tc.rulesets})["infra/imports.tf"]
			if strings.Contains(got, block) != (tc.want != "") || !strings.Contains(got, tc.want) || !strings.Contains(got, tc.comment) {
				t.Errorf("imports.tf = \n%s\nwant id %q and %q", got, tc.want, tc.comment)
			}
		})
	}
}

// The module is content of the unit, not of frip: its variables have to be
// the ones the starter sets.
func TestSettingsFiles_moduleVariables(t *testing.T) {
	module, err := os.ReadFile(filepath.Join("..", "..", "infra", "modules", "repository", "variables.tf"))
	if err != nil {
		t.Fatal(err)
	}
	args := regexp.MustCompile(`(?m)^  (\w+) += `).FindAllStringSubmatch(strand.SettingsFiles(fullSettings())["infra/main.tf"], -1)
	if len(args) < 11 {
		t.Fatalf("only %d arguments", len(args))
	}
	for _, a := range args {
		if a[1] != "source" && !strings.Contains(string(module), `variable "`+a[1]+`"`) {
			t.Errorf("the module has no variable %s", a[1])
		}
	}
}

func TestManagesRepository(t *testing.T) {
	for tf, want := range map[string]bool{
		"resource \"github_repository\" \"this\" {\n":     true,
		"  resource   \"github_repository\" \"x\" {}":     true,
		"resource \"github_repository_ruleset\" \"x\" {}": false,
		"# resource \"github_repository\" \"x\"":          false,
	} {
		if got := strand.ManagesRepository(tf); got != want {
			t.Errorf("ManagesRepository(%q) = %v", tf, got)
		}
	}
}
