package strand_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

const (
	extendLine = `extend = "ruff.shared.toml"`
	ownRuff    = ".ruff.toml"
	pyproject  = "pyproject.toml"
)

func toolingUnits(t *testing.T) strand.Unitizer {
	t.Helper()
	u, ok := byName(t, "tooling").(strand.Unitizer)
	if !ok {
		t.Fatal("tooling strand is not a Unitizer")
	}
	return u
}

func toolingWirer(t *testing.T) strand.Wirer {
	t.Helper()
	w, ok := byName(t, "tooling").(strand.Wirer)
	if !ok {
		t.Fatal("tooling strand is not a Wirer")
	}
	return w
}

func TestTooling_includes(t *testing.T) {
	s := byName(t, "tooling")
	for path, want := range map[string]bool{
		"ruff.shared.toml":        true,
		"server/ruff.shared.toml": true,
		".ruff.toml":              true,
		"server/ruff.toml":        true,
		".golangci.yml":           true,
		"pyproject.toml":          false,
		"my.ruff.toml":            false,
		"docs/ruff.toml.md":       false,
		"ruff.toml/x":             false,
		".golangci.yml.bak":       false,
	} {
		if got := s.Includes(path); got != want {
			t.Errorf("Includes(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestTooling_units(t *testing.T) {
	uz := toolingUnits(t)
	files := []string{".golangci.yml", ".ruff.toml", "pyproject.toml", "ruff.shared.toml", "sub/ruff.shared.toml"}
	want := []strand.Unit{
		{Name: "golangci-lint", Main: ".golangci.yml", Files: []string{".golangci.yml"}, Scope: []string{".golangci.yml"}},
		{Name: "ruff", Main: "ruff.shared.toml", Files: []string{"ruff.shared.toml"}, Scope: []string{"ruff.shared.toml"}},
	}
	if got := uz.Units(files, known); !reflect.DeepEqual(got, want) {
		t.Errorf("Units() = %+v, want %+v", got, want)
	}
	if got := uz.Units([]string{".ruff.toml", "ruff.toml"}, known); len(got) != 0 {
		t.Errorf("own files make the units %+v", got)
	}
	if got := uz.UnitNames(known); !reflect.DeepEqual(got, []string{"golangci-lint", "ruff"}) {
		t.Errorf("UnitNames() = %v", got)
	}
	if uz.Main("ruff") != "ruff.shared.toml" || uz.Main("golangci-lint") != ".golangci.yml" || uz.Main("eslint") != "" {
		t.Error("want the main file of each unit, and none for another name")
	}
	if got := uz.NotUnit("eslint", known); got != "eslint is not a unit of the tooling strand: its units are golangci-lint and ruff" {
		t.Errorf("NotUnit() = %q", got)
	}
	if strand.RepositoryWide(byName(t, "tooling")) || !strand.IsUnitKey("tooling/ruff", known) {
		t.Error("want units that belong to components")
	}
}

func TestTooling_expected(t *testing.T) {
	for _, tt := range []struct{ languages, want []string }{
		{[]string{"python"}, []string{"ruff"}},
		{[]string{"go"}, []string{"golangci-lint"}},
		{[]string{"python", "go"}, []string{"golangci-lint", "ruff"}},
		{[]string{"swift"}, nil},
		{nil, nil},
	} {
		if got := toolingUnits(t).Expected(strand.Place{Languages: tt.languages}); !slices.Equal(got, tt.want) {
			t.Errorf("Expected(%v) = %v, want %v", tt.languages, got, tt.want)
		}
	}
}

func TestTooling_wiring(t *testing.T) {
	const table = "[project]\nname = \"x\"\n\n[tool.ruff]\nline-length = 100\n"
	for name, tt := range map[string]struct {
		files map[string]string
		// gap is the file that lacks the line, "" for none; hidden is true when
		// settings have to move there.
		gap     string
		hidden  bool
		starter bool
	}{
		"line there":                  {map[string]string{ownRuff: "# ours\r\n" + extendLine + "\r\nline-length = 100\r\n"}, "", false, false},
		"line written another way":    {map[string]string{ownRuff: "extend='ruff.shared.toml' # shared\n"}, "", false, false},
		"line missing":                {map[string]string{ownRuff: "line-length = 100\n"}, ownRuff, false, false},
		"line in a comment":           {map[string]string{ownRuff: "# " + extendLine + "\nline-length = 100\n"}, ownRuff, false, false},
		"line inside a table":         {map[string]string{ownRuff: "[lint]\n" + extendLine + "\n"}, ownRuff, false, false},
		"another file extended":       {map[string]string{ownRuff: "extend = \"../ruff.toml\"\n"}, ownRuff, false, false},
		"ruff.toml with the line":     {map[string]string{"ruff.toml": extendLine + "\n"}, "", false, false},
		"ruff.toml without it":        {map[string]string{"ruff.toml": "line-length = 100\n"}, "ruff.toml", false, false},
		"ruff reads .ruff.toml first": {map[string]string{ownRuff: "line-length = 100\n", "ruff.toml": extendLine + "\n"}, ownRuff, false, false},
		"no settings":                 {map[string]string{pyproject: "[project]\nname = \"x\"\n"}, ownRuff, false, true},
		"settings in pyproject.toml":  {map[string]string{pyproject: table}, ownRuff, true, false},
		"only a table below it":       {map[string]string{pyproject: "[tool.ruff.lint]\nselect = [\"E\"]\n"}, ownRuff, true, false},
		"another tool's table":        {map[string]string{pyproject: "[tool.ruffian]\n"}, ownRuff, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			read := func(f string) string { return tt.files[f] }
			w := toolingWirer(t)
			gaps := w.Gaps([]string{"golangci-lint", "ruff"}, read)
			switch {
			case tt.gap == "" && len(gaps) != 0:
				t.Errorf("Gaps() = %+v, want none", gaps)
			case tt.gap != "" && (len(gaps) != 1 || gaps[0].File != tt.gap || !reflect.DeepEqual(gaps[0].Missing, []string{extendLine}) || !strings.Contains(gaps[0].Text, extendLine)):
				t.Errorf("Gaps() = %+v, want %s to lack the line", gaps, tt.gap)
			case tt.gap != "" && strings.Contains(gaps[0].Hides, "[tool.ruff]") != tt.hidden:
				t.Errorf("Hides = %q, want settings to move: %v", gaps[0].Hides, tt.hidden)
			}
			starters := w.Starters([]string{"golangci-lint", "ruff"}, read)
			if _, ok := starters[ownRuff]; ok != tt.starter || len(starters) > 1 {
				t.Errorf("Starters() = %v, want one: %v", starters, tt.starter)
			}
			if tt.starter {
				if gaps := w.Gaps([]string{"ruff"}, func(f string) string { return starters[f] }); len(gaps) != 0 {
					t.Errorf("the starter lacks %+v", gaps)
				}
			}
		})
	}
	none := func(string) string { return "" }
	if w := toolingWirer(t); len(w.Gaps([]string{"golangci-lint"}, none))+len(w.Starters([]string{"golangci-lint"}, none)) != 0 {
		t.Error("golangci-lint needs a file of the repository's own")
	}
}
