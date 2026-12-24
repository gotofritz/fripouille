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
	if !reflect.DeepEqual(names, []string{"make"}) {
		t.Errorf("All() names = %v, want [make]", names)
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
