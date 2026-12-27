package setup_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "2",
		"GIT_CONFIG_KEY_0": "maintenance.auto", "GIT_CONFIG_VALUE_0": "false",
		"GIT_CONFIG_KEY_1": "gc.auto", "GIT_CONFIG_VALUE_1": "0"} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

const (
	commonMK = "help:\n\t@echo help\n"
	goMK     = "BIN ?= $(error BIN is not set)\ntest:\n\tgo test ./...\n"
	pyMK     = "test:\n\tpytest\n"
	tsMK     = "test:\n\tvitest\n"
	module   = "infra/modules/repository/main.tf"
	workflow = ".github/workflows/terraform.yml"
)

// env is a store and the folder repositories are in.
type env struct {
	root  string
	store *store.Store
	hub   hub.Hub
	cfg   config.Config
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{root: t.TempDir(), store: store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner()), cfg: config.Config{MaxDepth: 2}}
	e.hub = hub.Hub{Root: e.root, Instances: map[string]hub.Instance{}, Units: map[string]hub.Unit{}}
	if err := e.store.Create(context.Background(), e.hub); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *env) version(t *testing.T, key string, n int, files map[string]string) {
	t.Helper()
	stored, content := map[string][]byte{}, map[string][]byte{}
	for p, c := range files {
		stored[store.VersionPath(key, n)+"/"+p] = []byte(c)
		content[p] = []byte(c)
	}
	u := e.hub.Units[key]
	if u.Versions == nil {
		u.Versions = map[int]hub.Version{}
	}
	u.Versions[n] = hub.Version{From: "x", Commit: "abc", Path: "x", Fingerprint: fingerprint.OfFiles(content)}
	e.hub.Units[key] = u
	if err := e.store.Commit(context.Background(), "v", e.hub, stored); err != nil {
		t.Fatal(err)
	}
}

// makeUnits puts common, go, python and typescript in the store.
func (e *env) makeUnits(t *testing.T) {
	t.Helper()
	e.version(t, "make/common", 1, map[string]string{"common.mk": commonMK})
	e.version(t, "make/go", 1, map[string]string{"go.mk": "old\n"})
	e.version(t, "make/go", 2, map[string]string{"go.mk": goMK, "go/cover.sh": "echo 85\n"})
	e.version(t, "make/python", 1, map[string]string{"python.mk": pyMK})
	e.version(t, "make/typescript", 1, map[string]string{"typescript.mk": tsMK})
}

// repo makes a committed instance.
func (e *env) repo(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(e.root, name)
	if _, ok := files[".fripouille.yml"]; !ok {
		put(t, dir, ".fripouille.yml", "# kept\ncomponents:\n  .: { function: cli }\n")
	}
	for p, c := range files {
		put(t, dir, p, c)
	}
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func put(t *testing.T, dir, p, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func goRepo(extra map[string]string) map[string]string {
	files := map[string]string{"go.mod": "module x\n", "main.go": "package main\n"}
	for p, c := range extra {
		files[p] = c
	}
	return files
}

func needLinks(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
}

func strandNamed(t *testing.T, name string) strand.Strand {
	t.Helper()
	for _, s := range strand.All() {
		if s.Name() == name {
			return s
		}
	}
	t.Fatalf("no strand %s", name)
	return nil
}

func (e *env) options(t *testing.T, strandName, cwd string) setup.Options {
	t.Helper()
	return setup.Options{Cwd: cwd, Strand: strandNamed(t, strandName), Config: e.cfg, Git: gitx.NewRunner(), Store: e.store}
}

func plan(t *testing.T, opts setup.Options) setup.Plan {
	t.Helper()
	p, err := setup.Make(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// apply carries p out and returns what it said.
func apply(t *testing.T, p setup.Plan) string {
	t.Helper()
	var said []string
	if _, err := setup.Apply(context.Background(), p, func(s string) { said = append(said, s) }); err != nil {
		t.Fatal(err)
	}
	return strings.Join(said, "\n")
}

// describe is all of p that the user reads.
func describe(p setup.Plan) string {
	var b strings.Builder
	for _, s := range p.Steps {
		fmt.Fprintln(&b, s.Text)
		for _, d := range s.Details {
			fmt.Fprintln(&b, "  "+d)
		}
	}
	for _, m := range p.Leave {
		fmt.Fprintln(&b, m.Title+"\n"+m.Text)
	}
	return b.String() + strings.Join(p.Notes, "\n")
}

func wants(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("lacks %q:\n%s", w, got)
		}
	}
}

func files(t *testing.T, dir, ref string) []string {
	t.Helper()
	return strings.Fields(git(t, dir, "ls-tree", "-r", "--name-only", ref))
}

func checkout(t *testing.T, dir string) string {
	t.Helper()
	return git(t, dir, "rev-parse", "HEAD") + git(t, dir, "symbolic-ref", "HEAD") + git(t, dir, "status", "--porcelain")
}

func TestMake_goRepository(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "api", goRepo(nil))
	put(t, dir, "notes", "not committed")
	before := checkout(t, dir)

	p := plan(t, e.options(t, "make", dir))
	if p.Subject != "api" || len(p.Steps) != 1 || p.Asks {
		t.Fatalf("plan = %+v", p)
	}
	wants(t, describe(p), "add make/common version 1 and make/go version 2 on the new branch frip/setup-make", "with a first Makefile")
	if b := git(t, dir, "branch", "--list", "frip/*"); b != "" {
		t.Errorf("planning made %s", b)
	}
	wants(t, apply(t, p), "frip/setup-make")
	if after := checkout(t, dir); after != before {
		t.Errorf("the checkout changed: %s, was %s", after, before)
	}
	want := []string{".fripouille.yml", "Makefile", "go.mod", "main.go", "mk/common.mk", "mk/go.mk", "mk/go/cover.sh"}
	if got := files(t, dir, "frip/setup-make"); !reflect.DeepEqual(got, want) {
		t.Errorf("branch has %v, want %v", got, want)
	}
	if got := git(t, dir, "show", "frip/setup-make:Makefile"); got != "# BIN is not set\n# BIN :=\n\ninclude mk/common.mk\ninclude mk/go.mk\n" {
		t.Errorf("Makefile = %s", got)
	}
	wants(t, git(t, dir, "show", "frip/setup-make:.fripouille.yml"), "# kept", "make/common: {version: 1, path: mk/common.mk}", "make/go: {version: 2, path: mk/go.mk}")

	// Again before the merge: no second branch.
	p = plan(t, e.options(t, "make", dir))
	if len(p.Steps) != 0 {
		t.Errorf("steps = %+v", p.Steps)
	}
	wants(t, describe(p), "frip/setup-make")

	// And after it: all there, and current.
	git(t, dir, "merge", "-q", "--ff-only", "frip/setup-make")
	if p = plan(t, e.options(t, "make", dir)); len(p.Steps)+len(p.Leave)+len(p.Notes) != 0 {
		t.Errorf("after the merge: %+v", p)
	}
	e.wantCurrent(t, "api", "make", "common", "go")
}

func (e *env) wantCurrent(t *testing.T, name, strandName string, units ...string) {
	t.Helper()
	res, err := status.Run(context.Background(), status.Options{Root: e.root, Config: e.cfg, Git: gitx.NewRunner(), GitHub: &fakeGitHub{}, Units: e.hub.Units, Strands: []strand.Strand{strandNamed(t, strandName)}})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units {
		if got := res.Report.ByInstance[name].Strands[strandName].Components["."].Units[u].Version; got.State != "current" {
			t.Errorf("%s is %+v, want current", u, got)
		}
	}
}

func twoComponents() map[string]string {
	return map[string]string{
		".fripouille.yml":      "components:\n  tools: { function: cli }\n  ui: { function: web }\n",
		"tools/pyproject.toml": "[project]\nname = \"x\"\n", "tools/x.py": "x = 1\n",
		"ui/package.json": "{}\n", "ui/tsconfig.json": "{}\n", "ui/a.ts": "let a = 1\n",
	}
}

func TestMake_component(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "events", twoComponents())
	opts := e.options(t, "make", dir)
	opts.Component = "ui"
	apply(t, plan(t, opts))
	const branch = "frip/setup-make-ui"
	for _, f := range files(t, dir, branch) {
		if strings.Contains(f, "mk") && !strings.HasPrefix(f, "ui/") {
			t.Errorf("%s was added", f)
		}
	}
	wants(t, git(t, dir, "show", branch+":ui/Makefile"), "include mk/common.mk\ninclude mk/typescript.mk")
	wants(t, git(t, dir, "show", branch+":.fripouille.yml"), "path: ui/mk/typescript.mk")

	wants(t, describe(plan(t, e.options(t, "make", filepath.Join(dir, "tools")))), "make/python version 1", "frip/setup-make-tools")
	opts.Component = "nope"
	if _, err := setup.Make(context.Background(), opts); err == nil {
		t.Error("an unknown component was accepted")
	}
}

func TestMake_whatIsThereStays(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "api", goRepo(map[string]string{
		"Makefile": "include mk/go.mk\n", "mk/go.mk": "mine\n", "mk/common/old.sh": "old\n",
	}))
	p := plan(t, e.options(t, "make", dir))
	wants(t, describe(p),
		"add make/common version 1 on the new branch", "removing mk/common/old.sh",
		"include mk/common.mk", "frip adopt make go")
	if strings.Contains(describe(p), "first Makefile") || strings.Contains(describe(p), "include mk/go.mk") {
		t.Errorf("plan = %s", describe(p))
	}
	apply(t, p)
	if got := git(t, dir, "show", "frip/setup-make:Makefile") + git(t, dir, "show", "frip/setup-make:mk/go.mk"); got != "include mk/go.mk\nmine\n" {
		t.Errorf("changed: %s", got)
	}
}

func TestMake_notInTheStoreOrNotNeeded(t *testing.T) {
	e := newEnv(t)
	e.version(t, "make/common", 1, map[string]string{"common.mk": commonMK})
	dir := e.repo(t, "api", goRepo(map[string]string{".fripouille.yml": "components: {}\nnot_needed:\n  .: [make/common]\n"}))
	p := plan(t, e.options(t, "make", dir))
	if len(p.Steps) != 0 {
		t.Errorf("steps = %s", describe(p))
	}
	wants(t, describe(p), "make/common is declared as not needed", "the store has no make/go", "frip adopt make go")
}

// Git would refuse to check the branch out over it.
func TestMake_uncommittedFileInTheWay(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	dir := e.repo(t, "api", goRepo(nil))
	put(t, dir, "mk/go/cover.sh", "mine\n")
	wants(t, describe(plan(t, e.options(t, "make", dir))), "mk/go/cover.sh is in your working folder but not committed")
}

func TestMake_worktree(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	e.cfg.RootSubpath = "main"
	dir := e.repo(t, "api/main", goRepo(nil))
	wants(t, apply(t, plan(t, e.options(t, "make", dir))), filepath.Join(e.root, "api", "frip-setup-make"))
	if _, err := os.Stat(filepath.Join(e.root, "api", "frip-setup-make", "mk", "go.mk")); err != nil {
		t.Error(err)
	}
	git(t, dir, "worktree", "remove", "--force", filepath.Join(e.root, "api", "frip-setup-make"))
	git(t, dir, "branch", "-D", "frip/setup-make")
	put(t, filepath.Join(e.root, "api"), "frip-setup-make/x", "in the way")
	if _, err := setup.Make(context.Background(), e.options(t, "make", dir)); err == nil || !strings.Contains(err.Error(), "frip-setup-make") {
		t.Errorf("with a folder in the way: error = %v", err)
	}
}

func TestMake_refusals(t *testing.T) {
	e := newEnv(t)
	e.makeUnits(t)
	if _, err := setup.Make(context.Background(), e.options(t, "make", t.TempDir())); err == nil || !strings.Contains(err.Error(), "not inside an instance") {
		t.Errorf("outside an instance: error = %v", err)
	}
	dir := e.repo(t, "api", goRepo(nil))
	put(t, dir, ".fripouille.yml", "components: {}\n")
	if _, err := setup.Make(context.Background(), e.options(t, "make", dir)); err == nil || !strings.Contains(err.Error(), ".fripouille.yml has changes that are not committed") {
		t.Errorf("uncommitted instance file: error = %v", err)
	}
}
