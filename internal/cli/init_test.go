package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/store"
)

// initEnv is a machine with a home folder, no config and no store.
type initEnv struct {
	home, config, data, cwd string
}

func newInitEnv(t *testing.T) initEnv {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows
	e := initEnv{home: home, config: filepath.Join(home, ".config"), data: filepath.Join(home, ".local", "share"), cwd: filepath.Join(home, "work")}
	t.Setenv("XDG_CONFIG_HOME", e.config)
	t.Setenv("XDG_DATA_HOME", "")
	if err := os.MkdirAll(e.cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e initEnv) configFile() string { return filepath.Join(e.config, "fripouille", "fripouille.yml") }
func (e initEnv) defaultStore() string {
	return filepath.Join(e.data, "fripouille")
}

// answers is a scripted terminal: it records what was offered and answers
// from a list ("" takes the offer).
type answers struct {
	replies []string
	offered []string
}

func (a *answers) AskPath(_, offered string) (string, error) {
	a.offered = append(a.offered, offered)
	if len(a.replies) == 0 {
		return "", nil
	}
	r := a.replies[0]
	a.replies = a.replies[1:]
	return r, nil
}

func (e initEnv) run(t *testing.T, a *answers, args ...string) (stderr string, err error) {
	t.Helper()
	cmd := newInitCmd(initDeps{
		asker:    func(io.Reader, io.Writer) pathAsker { return a },
		terminal: func(io.Reader, io.Writer) bool { return a != nil },
		getwd:    func() (string, error) { return e.cwd, nil },
	})
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return errOut.String() + out.String(), err
}

func loadHub(t *testing.T, dir string) hub.Hub {
	t.Helper()
	h, err := hub.Load(filepath.Join(dir, hub.FileName))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func commits(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-list", "--count", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestInit_acceptingSuggestions(t *testing.T) {
	e := newInitEnv(t)
	a := &answers{}
	if _, err := e.run(t, a); err != nil {
		t.Fatalf("init error = %v", err)
	}
	if want := []string{"~/.local/share/fripouille", "~/work"}; !reflect.DeepEqual(a.offered, want) {
		t.Errorf("offered = %q, want %q", a.offered, want)
	}
	if h := loadHub(t, e.defaultStore()); h.Root != "~/work" {
		t.Errorf("hub root = %q, want ~/work", h.Root)
	}
	if got := commits(t, e.defaultStore()); got != "1" {
		t.Errorf("store commits = %s, want 1", got)
	}
	if exists(e.configFile()) {
		t.Error("config written for the default store")
	}
}

func TestInit_withoutTerminal(t *testing.T) {
	e := newInitEnv(t)
	if _, err := e.run(t, nil, "--store", "~/frip-store", "--root", "~/work"); err != nil {
		t.Fatalf("init error = %v", err)
	}
	dir := filepath.Join(e.home, "frip-store")
	if h := loadHub(t, dir); h.Root != "~/work" {
		t.Errorf("hub root = %q", h.Root)
	}
	if data, _ := os.ReadFile(e.configFile()); string(data) != "store: ~/frip-store\n" {
		t.Errorf("config = %q, want exactly the store line", data)
	}

	// --yes takes the offers, here the existing config's store and its hub's root.
	if _, err := e.run(t, nil, "--yes"); err != nil {
		t.Fatalf("init --yes error = %v", err)
	}
	if got := commits(t, dir); got != "1" {
		t.Errorf("init --yes changed the store: %s commits", got)
	}
}

func TestInit_withoutTerminalOrAnswers(t *testing.T) {
	e := newInitEnv(t)
	for _, args := range [][]string{nil, {"--store", "~/s"}} {
		_, err := e.run(t, nil, args...)
		if err == nil || !strings.Contains(err.Error(), "--root") || !strings.Contains(err.Error(), "--yes") {
			t.Errorf("init %v: error = %v, want one naming the flags", args, err)
		}
	}
	if exists(filepath.Join(e.home, ".local")) || exists(filepath.Join(e.home, "s")) || exists(e.configFile()) {
		t.Error("something was written")
	}
}

func TestInit_existingStore(t *testing.T) {
	e := newInitEnv(t)
	dir := e.defaultStore()
	h := hub.Hub{Root: "~/work", Instances: map[string]hub.Instance{"a": {Path: "/w/a"}}}
	if err := store.Open(dir, gitx.NewRunner()).Create(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	a := &answers{}
	if _, err := e.run(t, a); err != nil {
		t.Fatalf("init error = %v", err)
	}
	if a.offered[1] != "~/work" {
		t.Errorf("offered root = %q, want the hub's", a.offered[1])
	}
	if got := commits(t, dir); got != "1" {
		t.Errorf("store changed: %s commits", got)
	}

	if _, err := e.run(t, &answers{replies: []string{"", "~/code"}}); err != nil {
		t.Fatalf("init with a new root: %v", err)
	}
	got := loadHub(t, dir)
	if got.Root != "~/code" || got.Instances["a"].Path != "/w/a" || commits(t, dir) != "2" {
		t.Errorf("hub = %+v, commits %s; want root ~/code, a kept, one more commit", got, commits(t, dir))
	}
}

func TestInit_folderInUse(t *testing.T) {
	e := newInitEnv(t)
	docs := filepath.Join(e.home, "Documents")
	writeFile(t, filepath.Join(docs, "letter.txt"), "x")
	_, err := e.run(t, nil, "--store", "~/Documents", "--root", "~/work")
	if err == nil || !strings.Contains(err.Error(), docs) {
		t.Fatalf("error = %v, want one naming %s", err, docs)
	}
	if exists(filepath.Join(docs, ".git")) || exists(e.configFile()) {
		t.Error("something was written")
	}
}

func TestInit_existingConfigKept(t *testing.T) {
	e := newInitEnv(t)
	writeFile(t, e.configFile(), "root: ~/old\nmax_depth: 3\n")
	a := &answers{replies: []string{"~/frip-store"}}
	out, err := e.run(t, a)
	if err != nil {
		t.Fatalf("init error = %v", err)
	}
	if a.offered[1] != "~/old" {
		t.Errorf("offered root = %q, want the old config's", a.offered[1])
	}
	if data, _ := os.ReadFile(e.configFile()); string(data) != "root: ~/old\nmax_depth: 3\n" {
		t.Errorf("config changed: %q", data)
	}
	if !strings.Contains(out, "store: ~/frip-store") || !strings.Contains(out, "delete the root:") {
		t.Errorf("output lacks the lines to change:\n%s", out)
	}
	if h := loadHub(t, filepath.Join(e.home, "frip-store")); h.Root != "~/old" {
		t.Errorf("hub root = %q, want ~/old", h.Root)
	}
}

func TestInit_hubFromEarlierVersion(t *testing.T) {
	e := newInitEnv(t)
	old := filepath.Join(e.config, "fripouille", hub.FileName)
	writeFile(t, old, "instances:\n  a: {path: /w/a, github: ''}\n")
	out, err := e.run(t, nil, "--yes")
	if err != nil {
		t.Fatalf("init error = %v", err)
	}
	h := loadHub(t, e.defaultStore())
	if _, ok := h.Instances["a"]; !ok || h.Root != "~/work" {
		t.Errorf("hub = %+v, want a and root ~/work", h)
	}
	if exists(old) || !strings.Contains(out, "moved") {
		t.Errorf("old hub left behind (%v) or not reported:\n%s", exists(old), out)
	}
}

func TestInit_storeOverConfigRefused(t *testing.T) {
	e := newInitEnv(t)
	if _, err := e.run(t, nil, "--store", "~/.config", "--root", "~/work"); err == nil || !strings.Contains(err.Error(), "store") {
		t.Errorf("error = %v, want one naming the store", err)
	}
}

func TestInit_runsWithoutStore(t *testing.T) {
	e := newInitEnv(t)
	cmd := New()
	cmd.SetArgs([]string{"init", "--store", filepath.Join(e.home, "s"), "--root", e.cwd})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("frip init with no store: %v", err)
	}
	if h := loadHub(t, filepath.Join(e.home, "s")); h.Root != "~/work" {
		t.Errorf("absolute root under home not written as ~/: %q", h.Root)
	}
}

func TestTerminalAsker(t *testing.T) {
	var out bytes.Buffer
	a := newTerminalAsker(strings.NewReader("~/s\n\n"), &out)
	if got, err := a.AskPath("Store folder", "~/x"); err != nil || got != "~/s" {
		t.Errorf("first answer = %q, %v", got, err)
	}
	if got, err := a.AskPath("Root folder", "~/w"); err != nil || got != "" {
		t.Errorf("empty answer = %q, %v", got, err)
	}
	if got, err := a.AskPath("again", "~/w"); err != nil || got != "" {
		t.Errorf("end of input = %q, %v", got, err)
	}
	if !strings.Contains(out.String(), "Store folder [~/x]: ") {
		t.Errorf("prompt = %q", out.String())
	}
}

func TestTidy(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	for abs, want := range map[string]string{
		home:                             "~",
		filepath.Join(home, "work"):      "~/work",
		filepath.FromSlash("/srv/repos"): "/srv/repos",
	} {
		if got := tidy(abs, home); got != filepath.ToSlash(want) && got != want {
			t.Errorf("tidy(%q) = %q, want %q", abs, got, want)
		}
	}
}
