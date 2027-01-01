package newrepo_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/newrepo"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "2",
		// No maintenance after a commit: on a slow machine it can take the
		// commit past the time limit of gitx.
		"GIT_CONFIG_KEY_0": "maintenance.auto", "GIT_CONFIG_VALUE_0": "false",
		"GIT_CONFIG_KEY_1": "gc.auto", "GIT_CONFIG_VALUE_1": "0"} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

// env is a root with no repository in it, and a store.
type env struct {
	root  string
	store *store.Store
	cfg   config.Config
}

// units are one of each kind, by key.
func units() map[string]map[string]string {
	return map[string]map[string]string{
		"make/common":           {"common.mk": "help:\n\techo\n"},
		"make/go":               {"go.mk": "BIN ?= $(error BIN is not set)\ntest:\n\tgo test ./...\n"},
		"make/python":           {"python.mk": "test:\n\tpytest\n"},
		"agents/common":         {".agents/rules/common.md": "# Common\n"},
		"agents/go":             {".agents/rules/go.md": "# Go\n"},
		"agents/cli":            {".agents/rules/cli.md": "# CLI\n"},
		"agents/python":         {".agents/rules/python.md": "# Python\n"},
		"agents/django":         {".agents/rules/django.md": "# Django\n"},
		"agents/htmx":           {".agents/rules/htmx.md": "# HTMX\n"},
		"agents/rust":           {".agents/rules/rust.md": "# Rust\n"},
		"docs/license":          {"LICENSE": "MIT\n"},
		"github/pr-title":       {".github/workflows/pr-title.yml": "name: PR title\non: pull_request\njobs: {}\n"},
		"github/ci-go":          {".github/workflows/ci-go.yml": "name: CI\non: pull_request\njobs: {}\n"},
		"github/settings":       {"infra/modules/repository/main.tf": "resource {}\n"},
		"tooling/golangci-lint": {".golangci.yml": "version: 2\n"},
		"tooling/typescript":    {"tsconfig.shared.json": "{}\n"},
		"tooling/eslint":        {"eslint.shared.js": "export const first = [];\n"},
		"tooling/gitignore":     {".gitignore": ".env\n"},
	}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{root: t.TempDir(), store: store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner()), cfg: config.Config{MaxDepth: 2}}
	h := hub.Hub{Root: e.root, Instances: map[string]hub.Instance{}, Units: map[string]hub.Unit{}}
	if err := e.store.Create(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	stored := map[string][]byte{}
	for key, files := range units() {
		content := map[string][]byte{}
		for p, c := range files {
			content[p] = []byte(c)
			stored[store.VersionPath(key, 1)+"/"+p] = []byte(c)
		}
		h.Units[key] = hub.Unit{Versions: map[int]hub.Version{1: {From: "x", Commit: "abc", Path: "x", Fingerprint: fingerprint.OfFiles(content)}}}
	}
	e.commit(t, h, stored)
	return e
}

func (e *env) commit(t *testing.T, h hub.Hub, files map[string][]byte) {
	t.Helper()
	if err := e.store.Commit(context.Background(), "v", h, files); err != nil {
		t.Fatal(err)
	}
}

func (e *env) hub(t *testing.T) hub.Hub {
	t.Helper()
	h, err := e.store.Hub()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (e *env) options(name, language string, tags ...string) newrepo.Options {
	return newrepo.Options{Name: name, Language: language, Tags: tags, Config: e.cfg, Store: e.store}
}

// make makes the repository and returns its folder and plan.
func (e *env) make(t *testing.T, o newrepo.Options) newrepo.Plan {
	t.Helper()
	p, err := newrepo.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if err := newrepo.Apply(context.Background(), o, p); err != nil {
		t.Fatal(err)
	}
	return p
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func read(t *testing.T, dir, p string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
	if err != nil {
		t.Error(err)
	}
	return string(data)
}

func wants(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in:\n%s", w, got)
		}
	}
}

// nothingMade checks that the root is empty and the hub knows no repository.
func (e *env) nothingMade(t *testing.T) {
	t.Helper()
	entries, err := os.ReadDir(e.root)
	if err != nil || len(entries) > 0 {
		t.Errorf("the root has %v, %v", entries, err)
	}
	if n := len(e.hub(t).Instances); n > 0 {
		t.Errorf("the hub has %d repositories", n)
	}
}

// @openspec new#which-units#settings
func TestApply_oneCommitAndNothingMissing(t *testing.T) {
	for _, tt := range []struct {
		language string
		tags     []string
		has      []string
		yml      string
	}{
		{"go", []string{"cli"}, []string{"go.mod", "mk/go.mk", ".golangci.yml", ".github/workflows/ci-go.yml", ".agents/rules/cli.md", "AGENTS.md", "Makefile", "README.md"}, ".: {tags: [cli]}"},
		{"python", []string{"django", "htmx"}, []string{"pyproject.toml", "mk/python.mk", ".agents/rules/python.md", ".agents/rules/django.md", ".agents/rules/htmx.md"}, ".: {tags: [django, htmx]}"},
		{"none", nil, []string{".agents/rules/common.md", "LICENSE"}, "components: {}"},
	} {
		t.Run(tt.language, func(t *testing.T) {
			e := newEnv(t)
			p := e.make(t, e.options("other-tool", tt.language, tt.tags...))
			if want := filepath.Join(e.root, "other-tool"); p.Dir != want {
				t.Errorf("made in %s, want %s", p.Dir, want)
			}
			if got := git(t, p.Dir, "rev-list", "--count", "main") + git(t, p.Dir, "status", "--porcelain"); got != "1" {
				t.Errorf("commits and changes = %q", got)
			}
			files := strings.Split(git(t, p.Dir, "ls-files"), "\n")
			for _, f := range tt.has {
				if !slices.Contains(files, f) {
					t.Errorf("no %s", f)
				}
			}
			if slices.ContainsFunc(files, func(f string) bool {
				return strings.HasSuffix(f, ".go") || strings.HasSuffix(f, ".py") || strings.HasPrefix(f, "infra/")
			}) {
				t.Errorf("files = %v", files)
			}
			wants(t, read(t, p.Dir, ".fripouille.yml"), tt.yml)
			if in := e.hub(t).Instances["other-tool"]; in.Path != p.Dir {
				t.Errorf("the hub has %+v", in)
			}
			if entries, _ := os.ReadDir(e.root); len(entries) != 1 {
				t.Errorf("the root has %v", entries)
			}

			res, err := status.Run(context.Background(), status.Options{Root: e.root, Config: e.cfg, Git: gitx.NewRunner(), Units: e.hub(t).Units, Strands: strand.All()})
			if err != nil {
				t.Fatal(err)
			}
			for name, s := range res.Report.ByInstance["other-tool"].Strands {
				if s == nil {
					continue
				}
				if missing := strings.Join(s.MissingUnits["."], " "); missing != "" && missing != "settings" {
					t.Errorf("%s: missing %s", name, missing)
				}
			}
		})
	}
}

func TestMake_languageAlone(t *testing.T) {
	e := newEnv(t)
	p := e.make(t, e.options("tool", "rust"))
	wants(t, read(t, p.Dir, ".fripouille.yml"), ".: {}", "agents/rust")
	wants(t, strings.Join(p.Notes, "\n"), "the store has no make/rust")
}

func TestMake_withoutUnits(t *testing.T) {
	e := newEnv(t)
	o := e.options("tool", "go", "cli")
	o.Without = []string{"docs/license", "github/ci-go"}
	p := e.make(t, o)
	yml := read(t, p.Dir, ".fripouille.yml")
	_, left, _ := strings.Cut(yml, "not_needed:")
	wants(t, left, "docs/license", "github/ci-go")
	for _, f := range []string{"LICENSE", ".github/workflows/ci-go.yml"} {
		if _, err := os.Stat(filepath.Join(p.Dir, f)); err == nil {
			t.Errorf("%s is there", f)
		}
	}
	if strings.Contains(strings.Join(p.Notes, "\n"), "not needed") {
		t.Errorf("notes say what the user said: %v", p.Notes)
	}
}

func TestMake_refusals(t *testing.T) {
	e := newEnv(t)
	for want, o := range map[string]newrepo.Options{
		"has app, browser-extension, cli":      e.options("x", "go", "webapp"),
		"it has go, javascript":                e.options("x", "cobol"),
		"has no tags":                          e.options("x", "none", "cli"),
		`"../x" cannot be a name`:              e.options("../x", "go"),
		`"X" cannot be a name`:                 e.options("X", "go"),
		`"x.github.io" cannot be`:              e.options("x.github.io", "go"),
		"agents/python is not among the units": {Name: "x", Language: "go", Without: []string{"agents/python"}, Config: e.cfg, Store: e.store},
	} {
		if _, err := newrepo.Make(context.Background(), o); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
	if _, err := newrepo.Make(context.Background(), e.options("x.github.io", "none")); err != nil {
		t.Errorf("a dot without code: %v", err)
	}
	e.nothingMade(t)
}

func TestMake_placeTaken(t *testing.T) {
	e := newEnv(t)
	if err := os.Mkdir(filepath.Join(e.root, "taken"), 0o755); err != nil {
		t.Fatal(err)
	}
	h := e.hub(t)
	h.Instances["known"] = hub.Instance{Path: "/elsewhere/known"}
	e.commit(t, h, nil)
	for name, want := range map[string]string{"taken": filepath.Join(e.root, "taken") + " exists already", "known": "/elsewhere/known"} {
		if _, err := newrepo.Make(context.Background(), e.options(name, "go")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want %q", name, err, want)
		}
	}
	h.Root = ""
	e.commit(t, h, nil)
	if _, err := newrepo.Make(context.Background(), e.options("x", "go")); err == nil || !strings.Contains(err.Error(), "root") {
		t.Errorf("no root: error = %v", err)
	}
}

func TestApply_worktreeLayout(t *testing.T) {
	e := newEnv(t)
	e.cfg.RootSubpath = "main"
	dir := filepath.Join(e.root, "tool", "main")
	h := e.hub(t)
	h.Ignored = []string{dir} // frip forgot one that was there before
	e.commit(t, h, nil)
	if p := e.make(t, e.options("tool", "go")); p.Dir != dir {
		t.Errorf("made in %s, want %s", p.Dir, dir)
	}
	if got := git(t, dir, "rev-parse", "--show-prefix", "main"); len(got) != 40 {
		t.Errorf("not the top of a repository: %q", got)
	}
	if h := e.hub(t); h.Instances["tool"].Path != dir || h.IsIgnored(dir) {
		t.Errorf("hub = %+v, ignored %v", h.Instances, h.Ignored)
	}
}

func TestMake_damagedStore(t *testing.T) {
	e := newEnv(t)
	h := e.hub(t)
	h.Units["agents/go"].Versions[1] = hub.Version{From: "x", Commit: "abc", Path: "x", Fingerprint: "other"}
	e.commit(t, h, nil)
	if _, err := newrepo.Make(context.Background(), e.options("tool", "go")); err == nil || !strings.Contains(err.Error(), "agents/go") {
		t.Errorf("error = %v", err)
	}
	e.nothingMade(t)
}

func TestApply_failureLeavesNothing(t *testing.T) {
	plan := func(t *testing.T, e *env) (newrepo.Options, newrepo.Plan) {
		t.Helper()
		o := e.options("tool", "go")
		p, err := newrepo.Make(context.Background(), o)
		if err != nil {
			t.Fatal(err)
		}
		return o, p
	}
	t.Run("interrupted", func(t *testing.T) {
		e := newEnv(t)
		o, p := plan(t, e)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := newrepo.Apply(ctx, o, p); err == nil {
			t.Error("no error")
		}
		e.nothingMade(t)
	})
	t.Run("git fails", func(t *testing.T) {
		e := newEnv(t)
		o, p := plan(t, e)
		p.Files["../out"] = []byte("x") // git refuses it
		if err := newrepo.Apply(context.Background(), o, p); err == nil {
			t.Error("no error")
		}
		e.nothingMade(t)
	})
	t.Run("store with changes", func(t *testing.T) {
		e := newEnv(t)
		o, p := plan(t, e)
		stray := filepath.Join(e.store.Dir(), "stray")
		if err := os.WriteFile(stray, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := newrepo.Apply(context.Background(), o, p); err == nil || !strings.Contains(err.Error(), "uncommitted") {
			t.Errorf("error = %v", err)
		}
		e.nothingMade(t)
	})
	t.Run("folder appears meanwhile", func(t *testing.T) {
		e := newEnv(t)
		o, p := plan(t, e)
		if err := os.Mkdir(p.Top, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := newrepo.Apply(context.Background(), o, p); err == nil || !strings.Contains(err.Error(), "exists already") {
			t.Errorf("error = %v", err)
		}
		if entries, _ := os.ReadDir(e.root); len(entries) != 1 {
			t.Errorf("the root has %v", entries)
		}
	})
}

func TestApply_hubNotWritten(t *testing.T) {
	e := newEnv(t)
	o := e.options("tool", "go")
	p, err := newrepo.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(e.store.Dir(), ".git", "index.lock") // the store stays clean, and no commit works
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := newrepo.Apply(context.Background(), o, p); err == nil || !strings.Contains(err.Error(), "run frip discover") {
		t.Errorf("error = %v", err)
	}
	if got := git(t, p.Dir, "rev-list", "--count", "main"); got != "1" {
		t.Errorf("commits = %q", got)
	}
	if n := len(e.hub(t).Instances); n != 0 {
		t.Errorf("the hub has %d repositories", n)
	}
}

func TestMake_manifests(t *testing.T) {
	e := newEnv(t)
	for language, want := range map[string]map[string]string{
		"go":         {"go.mod": "module other-tool\n"},
		"python":     {"pyproject.toml": "[project]\nname = \"other-tool\"\nversion = \"0.1.0\"\n"},
		"javascript": {"package.json": "{\n  \"name\": \"other-tool\",\n  \"private\": true,\n  \"type\": \"module\"\n}\n"},
		"typescript": {
			"package.json":  "{\n  \"name\": \"other-tool\",\n  \"private\": true,\n  \"type\": \"module\"\n}\n",
			"tsconfig.json": "{\n  \"extends\": \"./tsconfig.shared.json\"\n}\n",
		},
		"rust":  {"Cargo.toml": "[package]\nname = \"other-tool\"\nversion = \"0.1.0\"\nedition = \"2024\"\n"},
		"swift": {"Package.swift": "// swift-tools-version: 6.0\nimport PackageDescription\n\nlet package = Package(name: \"other-tool\")\n"},
	} {
		p, err := newrepo.Make(context.Background(), e.options("other-tool", language))
		if err != nil {
			t.Errorf("%s: %v", language, err)
			continue
		}
		var names []string
		for f, text := range want {
			names = append(names, f)
			if got := string(p.Files[f]); got != text {
				t.Errorf("%s: %s = %q, want %q", language, f, got, text)
			}
		}
		found := stack.Find(names, stack.Options{})
		if len(found) != 1 || !slices.Equal(found[0].Languages, []string{language}) {
			t.Errorf("%s: frip sees %+v", language, found)
		}
		if language == "typescript" && (len(p.Leave) != 1 || !strings.Contains(p.Leave[0].Text, "pnpm add -D ")) {
			t.Errorf("left to the user: %+v", p.Leave)
		}
		if p.NoGoVersion != (language == "go") {
			t.Errorf("%s: NoGoVersion = %v", language, p.NoGoVersion)
		}
	}
}

func TestMake_typescriptWithoutSharedSettings(t *testing.T) {
	e := newEnv(t)
	o := e.options("tool", "typescript")
	o.Without = []string{"tooling/typescript"}
	p, err := newrepo.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(p.Files["tsconfig.json"]); got != "{}\n" {
		t.Errorf("tsconfig.json = %q", got)
	}
}

func TestMake_goModFollowsTheOthers(t *testing.T) {
	e := newEnv(t)
	h := e.hub(t)
	for name, in := range map[string]struct{ github, mod string }{
		"a": {"gotofritz/a", "module a\n\ngo 1.26.0\n"},
		"b": {"gotofritz/b", "module b\n\ngo 1.26.2 // newest\n"},
		"c": {"another/c", "module c\n\ngo 1.9\n"},
		"d": {"", ""},
	} {
		dir := t.TempDir()
		if in.mod != "" {
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(in.mod), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		h.Instances[name] = hub.Instance{Path: dir, GitHub: in.github}
	}
	e.commit(t, h, nil)
	p, err := newrepo.Make(context.Background(), e.options("other-tool", "go"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(p.Files["go.mod"]); got != "module github.com/gotofritz/other-tool\n\ngo 1.26.2\n" || p.NoGoVersion {
		t.Errorf("go.mod = %q, NoGoVersion = %v", got, p.NoGoVersion)
	}
}
