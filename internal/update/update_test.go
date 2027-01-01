package update_test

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
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/update"
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "2",
		// No background maintenance after a commit: it could write under
		// .git while a test compares the tree before and after.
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

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const (
	v3MK = "# run the tests\ntest:\n\tgo test ./...\n\nlint:\n\tgolangci-lint run\n"
	// v4 changes the comment above test.
	v4MK = "# run every test\ntest:\n\tgo test ./...\n\nlint:\n\tgolangci-lint run\n"
	// local changes the lint recipe.
	localMK  = "# run the tests\ntest:\n\tgo test ./...\n\nlint:\n\tgolangci-lint run --fix\n"
	cover    = "echo 85\n"
	makefile = "include mk/go.mk\n"
)

// env is a root holding instances, and a store.
type env struct {
	root  string
	store *store.Store
	hub   hub.Hub
	git   *gitx.Runner
}

func newEnv(t *testing.T) *env {
	t.Helper()
	root := t.TempDir()
	e := &env{root: root, git: gitx.NewRunner(), store: store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner())}
	e.hub = hub.Hub{Root: root, Instances: map[string]hub.Instance{}}
	if err := e.store.Create(context.Background(), e.hub); err != nil {
		t.Fatal(err)
	}
	return e
}

// version adds version n of make/go to the store.
func (e *env) version(t *testing.T, n int, files map[string]string) {
	t.Helper()
	e.versionOf(t, "make/go", "mk/go.mk", n, files)
}

// versionOf adds version n of the unit key, whose main file is main.
func (e *env) versionOf(t *testing.T, key, main string, n int, files map[string]string) {
	t.Helper()
	content := map[string][]byte{}
	byRel := map[string][]byte{}
	for p, c := range files {
		content[store.VersionPath(key, n)+"/"+p] = []byte(c)
		byRel[p] = []byte(c)
	}
	u := e.hub.Units[key]
	if u.Versions == nil {
		u.Versions = map[int]hub.Version{}
	}
	u.Versions[n] = hub.Version{From: "old", Commit: "abc", Path: main, Fingerprint: fingerprint.OfFiles(byRel)}
	if e.hub.Units == nil {
		e.hub.Units = map[string]hub.Unit{}
	}
	e.hub.Units[key] = u
	if err := e.store.Commit(context.Background(), fmt.Sprintf("v%d", n), e.hub, content); err != nil {
		t.Fatal(err)
	}
}

// instance makes a committed go instance called name under the root,
// with files relative to it and a synced entry for make/go. It has the
// documents that every repository should, and does without Dependabot's block
// unless files has its file.
func (e *env) instance(t *testing.T, name string, files map[string]string, synced string) string {
	t.Helper()
	dir := filepath.Join(e.root, name)
	write(t, filepath.Join(dir, "go.mod"), "module x\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n")
	write(t, filepath.Join(dir, "Makefile"), makefile)
	for p, c := range files {
		write(t, filepath.Join(dir, p), c)
	}
	yml := "# kept\ncomponents:\n  .: { tags: [cli] }\n"
	if synced != "" {
		yml += "synced:\n  .:\n    make/go: " + synced + "\n"
	}
	if _, ok := files[instance.FileName]; !ok {
		write(t, filepath.Join(dir, instance.FileName), yml)
	}
	for _, p := range []string{"README.md", "docs/user-guide.md", "docs/developer-guide.md"} {
		if _, ok := files[p]; !ok {
			write(t, filepath.Join(dir, p), "# "+p+"\n")
		}
	}
	if _, ok := files[dependabotFile]; !ok {
		file := filepath.Join(dir, instance.FileName)
		with, err := instance.WithNotNeeded([]byte(read(t, file)), ".", "tooling/dependabot")
		if err != nil {
			t.Fatal(err)
		}
		write(t, file, string(with))
	}
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
	e.hub.Instances[name] = hub.Instance{Path: dir}
	if err := e.store.Commit(context.Background(), "register", e.hub, nil); err != nil {
		t.Fatal(err)
	}
	return dir
}

func (e *env) opts(cwd string) update.Options {
	return update.Options{Cwd: cwd, Root: e.root, Config: config.Config{}, Git: e.git, Store: e.store,
		Now: func() time.Time { return time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC) }}
}

func plan(t *testing.T, e *env, cwd string) update.Plan {
	t.Helper()
	p, err := update.Make(context.Background(), e.opts(cwd))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func only(t *testing.T, p update.Plan) update.InstancePlan {
	t.Helper()
	if len(p.Instances) != 1 {
		t.Fatalf("instances = %d, want 1: %+v", len(p.Instances), p.Instances)
	}
	return p.Instances[0]
}

func syncedVersion(t *testing.T, data []byte) int {
	t.Helper()
	f, _ := instance.Parse(data)
	return f.Synced["."]["make/go"].Version
}

func TestUpdate_localEditSurvives(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK, "go/check-coverage.sh": cover})
	e.version(t, 4, map[string]string{"go.mk": v4MK, "go/check-coverage.sh": cover})
	dir := e.instance(t, "a", map[string]string{"mk/go.mk": localMK, "mk/go/check-coverage.sh": cover}, "{ version: 3, path: mk/go.mk }")
	ip := only(t, plan(t, e, dir))
	want := "# run every test\ntest:\n\tgo test ./...\n\nlint:\n\tgolangci-lint run --fix\n"
	if got := string(ip.Files["mk/go.mk"]); got != want {
		t.Errorf("mk/go.mk = %q, want %q", got, want)
	}
	if _, ok := ip.Files["mk/go/check-coverage.sh"]; ok {
		t.Error("an unchanged helper file is in the plan")
	}
	if v := syncedVersion(t, ip.Files[instance.FileName]); v != 4 {
		t.Errorf("synced version = %d, want 4", v)
	}
	if !strings.HasPrefix(string(ip.Files[instance.FileName]), "# kept") {
		t.Error("the instance file lost its comment")
	}

	before := git(t, dir, "status", "--porcelain") + git(t, dir, "rev-parse", "HEAD") + read(t, filepath.Join(dir, "mk", "go.mk"))
	res, err := update.Apply(context.Background(), e.opts(dir), ip)
	if err != nil {
		t.Fatal(err)
	}
	if res.Branch != "frip/update-2026-12-25-1" || res.Worktree != "" {
		t.Errorf("Apply() = %+v", res)
	}
	if got := git(t, dir, "show", res.Branch+":mk/go.mk"); got != want {
		t.Errorf("branch mk/go.mk = %q", got)
	}
	if after := git(t, dir, "status", "--porcelain") + git(t, dir, "rev-parse", "HEAD") + read(t, filepath.Join(dir, "mk", "go.mk")); after != before {
		t.Error("the checkout changed")
	}
	// A second run the same day takes the next number.
	res2, err := update.Apply(context.Background(), e.opts(dir), ip)
	if err != nil || res2.Branch != "frip/update-2026-12-25-2" {
		t.Errorf("second Apply() = %+v, %v", res2, err)
	}
}

// @openspec update#seeded-unit
func TestUpdate_seededAndCurrentUnitsSkipped(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	e.instance(t, "seeded", map[string]string{"mk/go.mk": v3MK}, "{ version: 3, path: mk/go.mk, mode: seeded }")
	e.instance(t, "current", map[string]string{"mk/go.mk": v4MK}, "{ version: 4, path: mk/go.mk }")
	e.instance(t, "unsynced", map[string]string{"mk/go.mk": v3MK}, "")
	p := plan(t, e, e.root)
	if len(p.Instances) != 3 {
		t.Fatalf("instances = %+v", p.Instances)
	}
	for _, ip := range p.Instances {
		if len(ip.Files) != 0 || len(ip.Units) != 0 {
			t.Errorf("%s: plan = %+v, want nothing", ip.Name, ip)
		}
		res, err := update.Apply(context.Background(), e.opts(e.root), ip)
		if err != nil || res.Branch != "" {
			t.Errorf("%s: Apply() = %+v, %v, want no branch", ip.Name, res, err)
		}
		if out := git(t, filepath.Join(e.root, ip.Name), "branch", "--list", "frip/*"); out != "" {
			t.Errorf("%s: branches %q", ip.Name, out)
		}
	}
}

// @openspec update#behind-unit
func TestUpdate_helperFiles(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK, "go/old.sh": "old\n"})
	e.version(t, 4, map[string]string{"go.mk": v3MK, "go/check-licenses.sh": "lic\n"})
	dir := e.instance(t, "a", map[string]string{"mk/go.mk": v3MK, "mk/go/old.sh": "old\n", "mk/go/local-notes.sh": "mine\n"}, "{ version: 3, path: mk/go.mk }")
	ip := only(t, plan(t, e, dir))
	want := map[string]string{"mk/go/check-licenses.sh": "lic\n", "mk/go/old.sh": "<deleted>"}
	got := map[string]string{}
	for p, c := range ip.Files {
		if p == instance.FileName {
			continue
		}
		if c == nil {
			got[p] = "<deleted>"
		} else {
			got[p] = string(c)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
	res, err := update.Apply(context.Background(), e.opts(dir), ip)
	if err != nil {
		t.Fatal(err)
	}
	if tree := git(t, dir, "ls-tree", "-r", "--name-only", res.Branch, "--", "mk"); tree != "mk/go.mk\nmk/go/check-licenses.sh\nmk/go/local-notes.sh\n" {
		t.Errorf("branch mk/ = %q", tree)
	}
}

func TestUpdate_conflicts(t *testing.T) {
	tests := []struct {
		name         string
		v3, v4, ours map[string]string
		path         string
	}{
		{
			name: "same line",
			v3:   map[string]string{"go.mk": v3MK, "go/check-coverage.sh": cover},
			v4:   map[string]string{"go.mk": strings.Replace(v3MK, "run\n", "run ./...\n", 1), "go/check-coverage.sh": "echo 90\n"},
			ours: map[string]string{"mk/go.mk": localMK, "mk/go/check-coverage.sh": cover},
			path: "mk/go.mk",
		},
		{
			name: "removed file changed locally",
			v3:   map[string]string{"go.mk": v3MK, "go/old.sh": "old\n"},
			v4:   map[string]string{"go.mk": v4MK},
			ours: map[string]string{"mk/go.mk": v3MK, "mk/go/old.sh": "edited\n"},
			path: "mk/go/old.sh",
		},
		{
			name: "added on both sides",
			v3:   map[string]string{"go.mk": v3MK},
			v4:   map[string]string{"go.mk": v3MK, "go/new.sh": "theirs\n"},
			ours: map[string]string{"mk/go.mk": v3MK, "mk/go/new.sh": "ours\n"},
			path: "mk/go/new.sh",
		},
		{
			name: "deleted locally, changed in the version",
			v3:   map[string]string{"go.mk": v3MK, "go/x.sh": "x\n"},
			v4:   map[string]string{"go.mk": v3MK, "go/x.sh": "y\n"},
			ours: map[string]string{"mk/go.mk": v3MK},
			path: "mk/go/x.sh",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.version(t, 3, tt.v3)
			e.version(t, 4, tt.v4)
			dir := e.instance(t, "a", tt.ours, "{ version: 3, path: mk/go.mk }")
			ip := only(t, plan(t, e, dir))
			if len(ip.Files) != 0 {
				t.Errorf("files = %v, want none", ip.Files)
			}
			if len(ip.Units) != 1 || len(ip.Units[0].Conflicts) == 0 || ip.Units[0].Conflicts[0].Path != tt.path {
				t.Fatalf("units = %+v, want a conflict on %s", ip.Units, tt.path)
			}
			if tt.name == "same line" && (len(ip.Units[0].Conflicts[0].Lines) == 0 || ip.Units[0].Conflicts[0].Lines[0].Start != 6) {
				t.Errorf("conflict lines = %v, want from line 6", ip.Units[0].Conflicts[0].Lines)
			}
		})
	}
}

func TestUpdate_skipsWithWarnings(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	// Damaged store: version 3's folder is missing.
	if err := os.RemoveAll(filepath.Join(e.store.Dir(), "units", "make", "go", "3")); err != nil {
		t.Fatal(err)
	}
	git(t, e.store.Dir(), "commit", "-qam", "break")
	e.instance(t, "a", map[string]string{"mk/go.mk": v3MK}, "{ version: 3, path: mk/go.mk }")
	for _, ip := range plan(t, e, e.root).Instances {
		if ip.Name == "a" && (len(ip.Files) != 0 || !strings.Contains(strings.Join(ip.Warnings, "\n"), "version 3")) {
			t.Errorf("plan = %+v, want a warning naming version 3", ip)
		}
	}
}

func TestUpdate_tamperedVersionSkipped(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	write(t, filepath.Join(e.store.Dir(), "units", "make", "go", "4", "go.mk"), "tampered\n")
	git(t, e.store.Dir(), "commit", "-qam", "tamper")
	dir := e.instance(t, "a", map[string]string{"mk/go.mk": v3MK}, "{ version: 3, path: mk/go.mk }")
	ip := only(t, plan(t, e, dir))
	if len(ip.Files) != 0 || !strings.Contains(strings.Join(ip.Warnings, "\n"), "version 4") {
		t.Errorf("plan = %+v, want a warning naming version 4", ip)
	}
}

func TestUpdate_editInProgress(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	dir := e.instance(t, "a", map[string]string{"mk/go.mk": v3MK}, "{ version: 3, path: mk/go.mk }")
	write(t, filepath.Join(dir, "mk", "go.mk"), v3MK+"\nwip:\n")
	ip := only(t, plan(t, e, dir))
	if got := string(ip.Files["mk/go.mk"]); got != v4MK {
		t.Errorf("mk/go.mk = %q, want the merge from the committed file", got)
	}
	if !reflect.DeepEqual(ip.Uncommitted, []string{"mk/go.mk"}) {
		t.Errorf("uncommitted = %v", ip.Uncommitted)
	}
	if _, err := update.Apply(context.Background(), e.opts(dir), ip); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, "mk", "go.mk")); got != v3MK+"\nwip:\n" {
		t.Error("the working file lost its edit")
	}
}

func TestUpdate_worktree(t *testing.T) {
	e := newEnv(t)
	e.version(t, 3, map[string]string{"go.mk": v3MK})
	e.version(t, 4, map[string]string{"go.mk": v4MK})
	dir := e.instance(t, filepath.Join("p", "main"), map[string]string{"mk/go.mk": v3MK}, "{ version: 3, path: mk/go.mk }")
	o := e.opts(dir)
	o.Config.RootSubpath = "main"
	p, err := update.Make(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	res, err := update.Apply(context.Background(), o, only(t, p))
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(e.root, "p", "frip-update-2026-12-25-1")
	if res.Worktree != want {
		t.Fatalf("worktree = %q, want %q", res.Worktree, want)
	}
	if got := read(t, filepath.Join(want, "mk", "go.mk")); got != v4MK {
		t.Errorf("worktree mk/go.mk = %q", got)
	}
	if got := read(t, filepath.Join(dir, "mk", "go.mk")); got != v3MK {
		t.Error("p/main changed")
	}
}

func TestScope(t *testing.T) {
	e := newEnv(t)
	e.version(t, 1, map[string]string{"go.mk": v3MK})
	a := e.instance(t, "a", map[string]string{"mk/go.mk": v3MK}, "")
	e.instance(t, "b", map[string]string{"mk/go.mk": v3MK}, "")
	names := func(p update.Plan) []string {
		var out []string
		for _, ip := range p.Instances {
			out = append(out, ip.Name)
		}
		return out
	}
	if got := names(plan(t, e, filepath.Join(a))); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("inside a: %v", got)
	}
	if got := names(plan(t, e, e.root)); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("from the root: %v", got)
	}
	o := e.opts(a)
	o.All = true
	if p, err := update.Make(context.Background(), o); err != nil || len(p.Instances) != 2 || !p.All {
		t.Errorf("--all inside a: %v, %v", names(p), err)
	}
	o = e.opts(e.root)
	o.Here = true
	if _, err := update.Make(context.Background(), o); err == nil {
		t.Error("--here outside an instance succeeded")
	}
}

const (
	unitSettings = "github/settings"
	moduleMain   = "infra/modules/repository/main.tf"
	workflow     = ".github/workflows/terraform.yml"
	settingsYML  = "components: {}\nsynced:\n  .:\n    github/settings: { version: 1, path: " + moduleMain + " }\nnot_needed:\n  .: [make/go] # none here\n"
)

// settingsEnv has two versions of github/settings, the second changing the
// module and the workflow.
func settingsEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.versionOf(t, unitSettings, moduleMain, 1, map[string]string{moduleMain: "a\n", "infra/versions.tf": "v\n", workflow: "one\n"})
	e.versionOf(t, unitSettings, moduleMain, 2, map[string]string{moduleMain: "b\n", "infra/versions.tf": "v\n", workflow: "two\n"})
	return e
}

func TestUpdate_repositoryUnit(t *testing.T) {
	e := settingsEnv(t)
	dir := e.instance(t, "a", map[string]string{
		moduleMain: "a\n", "infra/versions.tf": "v\n", workflow: "one\n", "infra/main.tf": "own\n", instance.FileName: settingsYML,
	}, "")
	ip := only(t, plan(t, e, dir))
	if len(ip.Warnings) != 0 || len(ip.Files) != 3 || string(ip.Files[moduleMain]) != "b\n" || string(ip.Files[workflow]) != "two\n" {
		t.Fatalf("plan = %q, warnings %q; want the module, the workflow and the instance file", ip.Files, ip.Warnings)
	}
	yml := string(ip.Files[instance.FileName])
	f, _ := instance.Parse([]byte(yml))
	if f.Synced["."][unitSettings].Version != 2 || !strings.Contains(yml, ".: [make/go, tooling/dependabot] # none here") {
		t.Errorf("instance file = %q", yml)
	}
	res, err := update.Apply(context.Background(), e.opts(dir), ip)
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "diff", "--name-only", "HEAD", res.Branch); got != ".fripouille.yml\n"+workflow+"\n"+moduleMain+"\n" {
		t.Errorf("branch changes %q", got)
	}
}

func TestUpdate_repositoryUnitConflict(t *testing.T) {
	e := settingsEnv(t)
	dir := e.instance(t, "a", map[string]string{
		moduleMain: "a\n", "infra/versions.tf": "v\n", workflow: "mine\n", instance.FileName: settingsYML,
	}, "")
	ip := only(t, plan(t, e, dir))
	if len(ip.Files) != 0 {
		t.Errorf("files = %q, want none", ip.Files)
	}
	if len(ip.Units) != 1 || len(ip.Units[0].Conflicts) != 1 || ip.Units[0].Conflicts[0].Path != workflow {
		t.Errorf("units = %+v, want one conflict on the workflow", ip.Units)
	}
}

func TestUpdate_goneMainFile(t *testing.T) {
	e := settingsEnv(t)
	e.version(t, 1, map[string]string{"go.mk": v3MK})
	e.version(t, 2, map[string]string{"go.mk": v4MK})
	yml := strings.Replace(settingsYML, "not_needed", "  ui:\n    make/go: { version: 1, path: ui/mk/go.mk }\nnot_needed", 1)
	dir := e.instance(t, "a", map[string]string{instance.FileName: yml}, "")
	got := only(t, plan(t, e, dir)).Warnings
	if len(got) != 2 || !strings.HasSuffix(got[0], ": "+moduleMain+" is gone") || !strings.HasSuffix(got[1], ": ui/mk/go.mk is gone") {
		t.Errorf("warnings = %q, want one naming each main file", got)
	}
}

func TestUpdate_link(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
	const link = "go/tools"
	tools := string(gitx.Link("../../tools"))
	e := newEnv(t)
	e.version(t, 1, map[string]string{"go.mk": v3MK})
	e.version(t, 2, map[string]string{"go.mk": v3MK, "go/old": string(gitx.Link("a"))})
	e.version(t, 3, map[string]string{"go.mk": v3MK, "go/old": string(gitx.Link("b")), link: tools})
	dir := e.instance(t, "api", map[string]string{"mk/go.mk": v3MK}, "{ version: 1, path: mk/go.mk }")
	p := only(t, plan(t, e, dir))
	if got := string(p.Files["mk/"+link]); got != tools {
		t.Errorf("link = %q", got)
	}
	res, err := update.Apply(context.Background(), e.opts(dir), p)
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "ls-tree", res.Branch, "mk/"+link); !strings.HasPrefix(got, "120000 ") {
		t.Errorf("tree = %q, want a link", got)
	}

	// A link that says something else here is a conflict, never merged as text.
	other := filepath.Join(e.root, "web")
	e.instance(t, "web", map[string]string{"mk/go.mk": v3MK}, "{ version: 2, path: mk/go.mk }")
	if err := os.MkdirAll(filepath.Join(other, "mk", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("c", filepath.Join(other, "mk", "go", "old")); err != nil {
		t.Fatal(err)
	}
	git(t, other, "add", ".")
	git(t, other, "commit", "-q", "-m", "link")
	u := only(t, plan(t, e, other)).Units
	if len(u) != 1 || len(u[0].Conflicts) != 1 || u[0].Conflicts[0].Path != "mk/go/old" || len(u[0].Conflicts[0].Lines) != 0 {
		t.Errorf("units = %+v, want one conflict about the link", u)
	}
}
