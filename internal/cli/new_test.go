package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/store"
)

// runNew runs frip new; without answers there is no terminal.
func (e *setupEnv) runNew(t *testing.T, answers string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newNewCmd(newDeps{
		asker:    newTerminalNewAsker,
		terminal: func(io.Reader, io.Writer) bool { return answers != "" },
	})
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetIn(strings.NewReader(answers))
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func (e *setupEnv) made(t *testing.T, name string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(e.updateEnv.cwd, name))
	h, hubErr := store.Open(e.defaultStore(), gitx.NewRunner()).Hub()
	if hubErr != nil {
		t.Fatal(hubErr)
	}
	if _, known := h.Instances[name]; known != (err == nil) {
		t.Errorf("%s: in the hub %v, folder %v", name, known, err)
	}
	return err == nil
}

func TestNew_withoutATerminal(t *testing.T) {
	e := newSetupEnv(t)
	calls := fakeGH(t, map[string]string{})
	stdout, stderr, err := e.runNew(t, "", "other-tool", "go", "cli", "--without", "make/common")
	if err != nil || stderr != "" {
		t.Fatalf("%v\n%s", err, stderr)
	}
	dir := filepath.Join(e.updateEnv.cwd, "other-tool")
	wantLines(t, stdout, "made ", "other-tool", "make/go", "github/pr-title", "note: the store has no agents/go",
		"gh repo create other-tool --public --source . --push", "frip setup github")
	code, create, settings := strings.Index(stdout, "first code"), strings.Index(stdout, "gh repo create"), strings.Index(stdout, "frip setup github")
	if code < 0 || code > create || create > settings {
		t.Errorf("the steps are not in order:\n%s", stdout)
	}
	if strings.Contains(stdout, "needs more than files") {
		t.Errorf("says twice to run frip setup github:\n%s", stdout)
	}
	yml, err := os.ReadFile(filepath.Join(dir, ".fripouille.yml"))
	if err != nil || !strings.Contains(string(yml), "not_needed") {
		t.Errorf("%s, %v", yml, err)
	}
	if got := gitT(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("changes: %s", got)
	}
	if _, err := os.Stat(calls); err == nil {
		t.Error("frip new ran gh")
	}
	if !e.made(t, "other-tool") {
		t.Error("not made")
	}
}

func TestNew_asksForAll(t *testing.T) {
	e := newSetupEnv(t)
	_, stderr, err := e.runNew(t, "Other\nother-tool\ncobol\ngo\nwebapp\ncli\n\n")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	wantLines(t, stderr, `"Other" cannot be a name`, `"cobol" is not a language`, `"webapp" is not a tag`, "app, browser-extension, cli",
		"  [x]  1  ", "make/go\n", "Enter alone goes on: ")
	yml, err := os.ReadFile(filepath.Join(e.updateEnv.cwd, "other-tool", ".fripouille.yml"))
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, string(yml), "tags: [cli]", "make/go")
	if strings.Contains(string(yml), "not_needed") {
		t.Errorf("left something out: %s", yml)
	}
}

func TestNew_untick(t *testing.T) {
	e := newSetupEnv(t)
	// The language is given, so there is no question about tags.
	_, stderr, err := e.runNew(t, "none\n1\n\n", "tool", "go")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	wantLines(t, stderr, "recorded as not needed")
	if strings.Contains(stderr, "ags") {
		t.Errorf("asked for tags: %s", stderr)
	}
	yml, err := os.ReadFile(filepath.Join(e.updateEnv.cwd, "tool", ".fripouille.yml"))
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(yml), "not_needed:")
	left, synced, _ := strings.Cut(after, "synced:")
	if strings.Count(synced, "version:") != 1 || !strings.Contains(left, "make/go") {
		t.Errorf("yml = %s", yml)
	}
}

func TestNew_brokenOff(t *testing.T) {
	e := newSetupEnv(t)
	for answers, args := range map[string][]string{
		"\x00":          {},             // ends at the name, as it is no name
		"tool\n":        {},             // at the language
		"tool\ngo\n":    {},             // at the tags
		"tool\ngo\n\n1": {},             // in the list
		"none\n":        {"tool", "go"}, // in the list
	} {
		_, stderr, err := e.runNew(t, answers, args...)
		if err != nil || !strings.Contains(stderr, "nothing made") {
			t.Errorf("%q: stderr = %s, error = %v", answers, stderr, err)
		}
		if e.made(t, "tool") {
			t.Fatalf("%q made it", answers)
		}
	}
}

func TestNew_misuse(t *testing.T) {
	e := newSetupEnv(t)
	for want, args := range map[string][]string{
		"frip new <name> <language> [<tag>...]":     {},
		"frip new other-tool <language> [<tag>...]": {"other-tool"},
		"languages: go, javascript, python":         {"x"},
		"tags: app, browser-extension":              {"y"},
		`"webapp" is not a tag`:                     {"tool", "go", "webapp"},
		"agents/python is not among the units":      {"tool", "go", "--without", "agents/python"},
		filepath.Join(e.updateEnv.cwd, "a"):         {"a", "go"},
	} {
		if _, _, err := e.runNew(t, "", args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("new %v: error = %v, want %q", args, err, want)
		}
	}
	if e.made(t, "tool") || e.made(t, "other-tool") {
		t.Error("made one")
	}
}

func TestNew_settingsToFillIn(t *testing.T) {
	e := newSetupEnv(t)
	s := store.Open(e.defaultStore(), gitx.NewRunner())
	h, err := s.Hub()
	if err != nil {
		t.Fatal(err)
	}
	content := map[string][]byte{"rust.mk": []byte("BIN ?= $(error BIN is not set)\n")}
	h.Units["make/rust"] = hub.Unit{Versions: map[int]hub.Version{1: {From: "x", Commit: "abc", Path: "x", Fingerprint: fingerprint.OfFiles(content)}}}
	if err := s.Commit(t.Context(), "rust", h, map[string][]byte{store.VersionPath("make/rust", 1) + "/rust.mk": content["rust.mk"]}); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := e.runNew(t, "", "tool", "rust")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	wantLines(t, stdout, "set BIN in the Makefile")
	stdout, _, err = e.runNew(t, "", "tool2", "typescript")
	if err != nil || strings.Contains(stdout, "BIN") {
		t.Errorf("%s, %v", stdout, err)
	}
}

func TestNew_noGoVersion(t *testing.T) {
	e := newSetupEnv(t) // its only go.mod has no go line
	stdout, _, err := e.runNew(t, "", "tool", "go")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stdout, "go mod edit -go=")
}
