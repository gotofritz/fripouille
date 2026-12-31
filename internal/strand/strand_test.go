package strand_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

func TestAll(t *testing.T) {
	all := strand.All()
	var names []string
	for _, s := range all {
		names = append(names, s.Name())
	}
	if !reflect.DeepEqual(names, []string{"agents", "docs", "github", "make", "tooling"}) {
		t.Errorf("All() names = %v, want [agents docs github make tooling]", names)
	}
	all[0] = nil
	if strand.All()[0] == nil {
		t.Error("changing a returned slice changed the next call")
	}
}

func makeStrand(t *testing.T) strand.Strand {
	t.Helper()
	for _, s := range strand.All() {
		if s.Name() == "make" {
			return s
		}
	}
	t.Fatal("no make strand")
	return nil
}

func TestMake_includes(t *testing.T) {
	s := makeStrand(t)
	tests := map[string]bool{
		"Makefile":          true,
		"makefile":          true,
		"GNUmakefile":       true,
		"mk/go.mk":          true,
		"extension/wxt.mk":  true,
		"Makefile.bak":      false,
		"docs/makefiles.md": false,
		"mk":                false,
		"notMakefile":       false,
	}
	for path, want := range tests {
		if got := s.Includes(path); got != want {
			t.Errorf("Includes(%q) = %v, want %v", path, got, want)
		}
	}
}

func items(t *testing.T, content string) (map[string]string, []string) {
	t.Helper()
	it, ok := makeStrand(t).(strand.Itemizer)
	if !ok {
		t.Fatal("make strand is not an Itemizer")
	}
	got := map[string]string{}
	var order []string
	for _, i := range it.Items(content) {
		got[i.Name] = string(i.Text)
		order = append(order, i.Name)
	}
	return got, order
}

func TestMake_targets(t *testing.T) {
	content := strings.Join([]string{
		"VERSION := 1.0",
		"GO ?= go",
		"LDFLAGS += -s",
		"NAME = frip",
		"SHELL::=/bin/bash",
		"",
		".PHONY: test lint",
		"",
		"# Runs the tests.",
		"# Twice, to be sure.",
		"test: build ## Run tests",
		"\tgo test ./...",
		"\tgo test -race ./... \\",
		"\t  -count=1",
		"",
		"lint fmt:",
		"\tgolangci-lint run",
		"",
		"%.o: %.c",
		"\tcc -c $<",
		"",
		"define BANNER",
		"fake: not a rule",
		"endef",
		"",
		"ifeq ($(OS),Windows_NT)",
		"install:",
		"\tcopy frip.exe",
		"endif",
		"",
	}, "\n")
	got, order := items(t, content)
	want := []string{"test", "lint", "fmt", "install"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("targets = %v, want %v", order, want)
	}
	if !strings.Contains(got["test"], "# Runs the tests.") || !strings.Contains(got["test"], "-count=1") || !strings.Contains(got["test"], "## Run tests") {
		t.Errorf("test block = %q, want comments, rule line and the whole recipe", got["test"])
	}
	if strings.Contains(got["test"], "golangci") || strings.Contains(got["test"], "VERSION") {
		t.Errorf("test block = %q, holds other blocks", got["test"])
	}
	if got["lint"] != got["fmt"] {
		t.Errorf("lint and fmt share a rule but differ: %q vs %q", got["lint"], got["fmt"])
	}
}

func TestMake_crlf(t *testing.T) {
	lf, _ := items(t, "test:\n\tgo test\n")
	crlf, _ := items(t, "test:\r\n\tgo test   \r\n")
	if lf["test"] != crlf["test"] {
		t.Errorf("CRLF and trailing spaces change the block: %q vs %q", lf["test"], crlf["test"])
	}
}

func TestMake_required(t *testing.T) {
	r, ok := makeStrand(t).(strand.Requirer)
	if !ok {
		t.Fatal("make strand is not a Requirer")
	}
	tests := []struct {
		languages []string
		function  string
		want      []string
	}{
		{[]string{"go"}, "cli", []string{"help", "install", "lint", "qa", "test"}},
		{[]string{"rust"}, "library", []string{"help", "install", "lint", "qa", "test"}},
		{[]string{"typescript"}, "spa", []string{"help", "lint", "qa", "test"}},
		{[]string{"python", "swift"}, "app", []string{"help", "install", "lint", "qa", "test"}},
		{nil, "unknown", []string{"help", "lint", "qa", "test"}},
	}
	for _, tt := range tests {
		if got := r.Required(tt.languages, tt.function); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Required(%v, %s) = %v, want %v", tt.languages, tt.function, got, tt.want)
		}
	}
}

func TestMatches(t *testing.T) {
	row := strand.Required{Target: "zip", Functions: []string{"browser-extension"}}
	if !row.Matches([]string{"typescript"}, "browser-extension") || row.Matches([]string{"typescript"}, "spa") {
		t.Error("function-only row matched wrongly")
	}
	row = strand.Required{Target: "dev", Languages: []string{"typescript"}, Functions: []string{"spa"}}
	if !row.Matches([]string{"javascript", "typescript"}, "spa") || row.Matches([]string{"go"}, "spa") {
		t.Error("language and function row matched wrongly")
	}
}

func TestGroup(t *testing.T) {
	tests := []struct {
		langs []string
		fn    string
		want  string
	}{
		{[]string{"go"}, "cli", "go/cli"},
		{[]string{"typescript", "python"}, "spa", "python+typescript/spa"},
		{nil, "", "none/unknown"},
	}
	for _, tt := range tests {
		if got := strand.Group(tt.langs, tt.fn); got != tt.want {
			t.Errorf("Group(%v, %q) = %q, want %q", tt.langs, tt.fn, got, tt.want)
		}
	}
}

func TestMake_additions(t *testing.T) {
	tests := []struct {
		name, content string
		want          bool
	}{
		{"prerequisites only", "qa: scenarios\n", true},
		{"continued prerequisites", "qa: scenarios \\\n  specs\n", true},
		{"help comment", "qa: scenarios ## Everything; before a PR\n", true},
		{"followed by another rule", "qa: scenarios\nlint:\n\tgo vet\n", true},
		{"recipe", "qa: scenarios\n\techo\n", false},
		{"recipe on the same line", "qa: scenarios ; echo\n", false},
		{"recipe on a continued line", "qa: scenarios \\\n  specs ; echo\n", false},
		{"empty recipe", "qa: scenarios ;\n", false},
		{"recipe after a blank line", "qa: scenarios\n\n\techo\n", false},
		{"recipe after a comment", "qa: scenarios\n# why\n\techo\n", false},
		{"no prerequisites", "qa: ## Everything before a PR\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := makeStrand(t).(strand.Itemizer).Items(tt.content)
			if len(got) == 0 || got[0].Name != "qa" || got[0].Addition != tt.want {
				t.Errorf("Items() = %+v, want qa with Addition %v", got, tt.want)
			}
		})
	}
}

func unitizer(t *testing.T) strand.Unitizer {
	t.Helper()
	u, ok := makeStrand(t).(strand.Unitizer)
	if !ok {
		t.Fatal("make strand is not a Unitizer")
	}
	return u
}

var known = []string{"go", "python", "typescript"}

func TestMake_units(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []strand.Unit
	}{
		{
			"include with helper files",
			[]string{"Makefile", "mk/go/check-coverage.sh", "mk/release.mk", "mk/go.mk", "mk/go/lib/x.sh", "mk/golang.sh"},
			[]strand.Unit{{Name: "go", Main: "mk/go.mk", Base: "mk", Files: []string{"mk/go.mk", "mk/go/check-coverage.sh", "mk/go/lib/x.sh"}, Scope: []string{"mk/go.mk", "mk/go"}}},
		},
		{"folder without an include", []string{"mk/go/notes.sh"}, nil},
		{"only directly under mk", []string{"go.mk", "tools/mk/go.mk", "mk/sub/go.mk"}, nil},
		{
			"several, sorted",
			[]string{"mk/python.mk", "mk/common.mk"},
			[]strand.Unit{
				{Name: "common", Main: "mk/common.mk", Base: "mk", Files: []string{"mk/common.mk"}, Scope: []string{"mk/common.mk", "mk/common"}},
				{Name: "python", Main: "mk/python.mk", Base: "mk", Files: []string{"mk/python.mk"}, Scope: []string{"mk/python.mk", "mk/python"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := unitizer(t).Units(tt.files, known); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Units() = %+v, want %+v", got, tt.want)
			}
		})
	}
	u := strand.Unit{Main: "mk/go.mk", Base: "mk"}
	if got := u.Rel("mk/go/x.sh"); got != "go/x.sh" {
		t.Errorf("Rel() = %q, want go/x.sh", got)
	}
	u = strand.Unit{Main: "infra/modules/repository/main.tf"}
	if got := u.Rel("infra/versions.tf"); got != "infra/versions.tf" {
		t.Errorf("Rel() without a base = %q, want infra/versions.tf", got)
	}
}

func TestMake_expected(t *testing.T) {
	tests := []struct {
		name      string
		languages []string
		files     []string
		want      []string
	}{
		{"go with a Makefile", []string{"go"}, []string{"Makefile", "main.go"}, []string{"common", "go"}},
		{"no Makefile", []string{"terraform"}, []string{"main.tf"}, []string{"terraform"}},
		{"Makefile further down is not its own", nil, []string{"docs/Makefile"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := unitizer(t).Expected(strand.Place{Languages: tt.languages, Files: tt.files}); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Expected() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnitKey(t *testing.T) {
	if got := strand.UnitKey(makeStrand(t), "go"); got != "make/go" {
		t.Errorf("UnitKey() = %q, want make/go", got)
	}
	tests := map[string]bool{
		"make/go":          true,
		"make/common":      true,
		"make/release":     false,
		"make/go/cli/test": false,
		"make":             false,
		"agents/rust":      true,
		"agents/swift":     true,
		"agents/lean":      false,
	}
	for key, want := range tests {
		if got := strand.IsUnitKey(key, known); got != want {
			t.Errorf("IsUnitKey(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestMake_targetSpecificVariables(t *testing.T) {
	content := strings.Join([]string{
		"demo: export DJANGO_DB_PATH = demo.sqlite3",
		"test e2e: export DJANGO_SETTINGS_MODULE = app.settings",
		"lint: GOFLAGS := -mod=mod",
		"build: override CGO_ENABLED = 0",
		"release: VERSION ?= dev",
		"vet: FLAGS += -all",
		"",
		"demo:",
		"\tpython manage.py runserver",
		"",
		"test:",
		"\tpytest",
	}, "\n")
	got, order := items(t, content)
	if want := []string{"demo", "test"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("targets = %v, want %v: a target-specific variable is not a rule", order, want)
	}
	if strings.Contains(got["demo"], "DJANGO_DB_PATH") {
		t.Errorf("demo block = %q, holds the variable line", got["demo"])
	}
}

func TestMake_targetsNamedLikeDirectives(t *testing.T) {
	content := strings.Join([]string{
		"export-tsv:",
		"\t./export.sh",
		"include-check:",
		"\ttrue",
		"override-env: export-tsv",
		"\ttrue",
		"export FOO",
		"export BAR = 1",
		"include mk/go.mk",
		"-include local.mk",
	}, "\n")
	_, order := items(t, content)
	if want := []string{"export-tsv", "include-check", "override-env"}; !reflect.DeepEqual(order, want) {
		t.Errorf("targets = %v, want %v", order, want)
	}
}

// make allows a target in many rules as long as one has the recipe.
func TestMake_targetInSeveralRules(t *testing.T) {
	tests := []struct {
		name, content string
		want          []strand.Item
	}{
		{"help comments above a shared recipe", "post: ## New post\ntil: ## New TIL\npost til:\n\techo $@\n", []strand.Item{
			{Name: "post", Text: []byte("post: ## New post\npost til:\n\techo $@\n")},
			{Name: "til", Text: []byte("til: ## New TIL\npost til:\n\techo $@\n")},
		}},
		{"prerequisites after the recipe", "qa:\n\techo\n\nqa: specs\n", []strand.Item{{Name: "qa", Text: []byte("qa:\n\techo\nqa: specs\n")}}},
		{"prerequisites twice", "qa: lint\nqa: specs\n", []strand.Item{{Name: "qa", Text: []byte("qa: lint\nqa: specs\n"), Addition: true}}},
		{"recipe after a blank line", "qa: ## All\nqa: lint\n\n\techo\n", []strand.Item{{Name: "qa", Text: []byte("qa: ## All\nqa: lint\n")}}},
		{"two recipes", "qa:\n\techo 1\nqa: ; echo 2\n", []strand.Item{
			{Name: "qa", Text: []byte("qa:\n\techo 1\n")}, {Name: "qa", Text: []byte("qa: ; echo 2\n")},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := makeStrand(t).(strand.Itemizer).Items(tt.content); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Items() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestIsRequiredKey(t *testing.T) {
	for key, want := range map[string]bool{
		"make/test":    true,
		"make/install": true,
		"make/deploy":  false,
		"make/go":      false,
		"make":         false,
		"github/test":  false,
	} {
		if got := strand.IsRequiredKey(key); got != want {
			t.Errorf("IsRequiredKey(%q) = %v, want %v", key, got, want)
		}
		if strand.IsRequiredKey(key) && strand.IsUnitKey(key, known) {
			t.Errorf("%s is both a unit and a required target", key)
		}
	}
}

func TestMake_included(t *testing.T) {
	inc, ok := makeStrand(t).(strand.Includer)
	if !ok {
		t.Fatal("make strand is not an Includer")
	}
	for content, want := range map[string]bool{
		"include ../mk/common.mk\n":               true,
		"-include x.mk ./../mk/common.mk # y\n":   true,
		"include $(wildcard ../mk/*.mk)\n":        true,
		"# include ../mk/common.mk\n":             false,
		"include mk/common.mk\n":                  false,
		"include $(ROOT)/mk/common.mk\n":          false,
		"help:\n\techo include ../mk/common.mk\n": false,
	} {
		if got := inc.Included(content, "../mk/common.mk"); got != want {
			t.Errorf("Included(%q) = %v, want %v", content, got, want)
		}
	}
}
