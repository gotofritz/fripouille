package adopt_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/adopt"
	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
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
	return strings.TrimSpace(string(out))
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

const (
	goMK      = "test:\n\tgo test ./...\n"
	coverage  = "echo 85\n"
	makefile  = "include mk/go.mk\n\nseed-db:\n\tgo run ./seed\n"
	unitGo    = "make/go"
	pathGo    = "mk/go.mk"
	pathCover = "mk/go/check-coverage.sh"
)

// unit is the content of make/go as a version holds it.
func unit(mk string) map[string][]byte {
	return map[string][]byte{"go.mk": []byte(mk), "go/check-coverage.sh": []byte(coverage)}
}

// goCLI makes a committed go cli instance at dir, holding make/go.
func goCLI(t *testing.T, dir string) {
	t.Helper()
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, "go.mod"), "module x\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n")
	write(t, filepath.Join(dir, "Makefile"), makefile)
	write(t, filepath.Join(dir, pathGo), goMK)
	write(t, filepath.Join(dir, pathCover), coverage)
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
}

type env struct {
	root  string
	store *store.Store
}

func newEnv(t *testing.T) env {
	t.Helper()
	s := store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner())
	if err := s.Create(context.Background(), hub.Hub{}); err != nil {
		t.Fatal(err)
	}
	return env{root: t.TempDir(), store: s}
}

func (e env) adopt(t *testing.T, cwd, name, component string) (adopt.Result, error) {
	t.Helper()
	return e.adoptFrom(t, "make", cwd, name, component)
}

func (e env) adoptFrom(t *testing.T, strandName, cwd, name, component string) (adopt.Result, error) {
	t.Helper()
	res, err := e.adoptUnits(cwd, component, ref(strandName+"/"+name))
	if err != nil {
		return adopt.Result{}, err
	}
	return res[0], nil
}

func (e env) options(cwd, component string, units ...adopt.Ref) adopt.Options {
	return adopt.Options{
		Cwd: cwd, Units: units, Component: component,
		Config: config.Config{MaxDepth: 2}, Git: gitx.NewRunner(), Store: e.store,
	}
}

func (e env) adoptUnits(cwd, component string, units ...adopt.Ref) ([]adopt.Result, error) {
	opts := e.options(cwd, component, units...)
	p, err := adopt.Make(context.Background(), opts)
	if err != nil {
		return nil, err
	}
	var out []adopt.Result
	for _, u := range p.Units {
		out = append(out, u.Result)
	}
	return out, adopt.Apply(context.Background(), opts, p)
}

// ref names a unit by its key.
func ref(key string) adopt.Ref {
	name, unit, _ := strings.Cut(key, "/")
	for _, s := range strand.All() {
		if s.Name() == name {
			return adopt.Ref{Strand: s, Name: unit}
		}
	}
	panic("no strand " + name)
}

func synced(t *testing.T, dir, comp, key string) instance.Synced {
	t.Helper()
	f, _ := instance.Load(dir)
	return f.Synced[comp][key]
}

func TestFirstVersion(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "fripouille")
	goCLI(t, dir)
	head := git(t, dir, "rev-parse", "--short", "HEAD")

	res, err := e.adopt(t, dir, "go", "")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if res.Unit != unitGo || res.Version != 1 || !res.Created {
		t.Errorf("Result = %+v", res)
	}
	h, _ := e.store.Hub()
	v := h.Units[unitGo].Versions[1]
	want := hub.Version{From: "fripouille", Commit: head, Path: pathGo, Fingerprint: fingerprint.OfFiles(unit(goMK))}
	if v != want {
		t.Errorf("version 1 = %+v, want %+v", v, want)
	}
	content, err := e.store.Version(unitGo, 1)
	if err != nil || !reflect.DeepEqual(content, unit(goMK)) {
		t.Errorf("stored content = %q, %v", content, err)
	}
	if got := git(t, e.store.Dir(), "log", "-1", "--format=%s"); !strings.Contains(got, unitGo) || !strings.Contains(got, "1") {
		t.Errorf("store commit = %q", got)
	}
	if got := synced(t, dir, ".", unitGo); got.Version != 1 || got.Path != pathGo {
		t.Errorf("synced = %+v", got)
	}
	if got := git(t, dir, "status", "--porcelain"); got != "M .fripouille.yml" {
		t.Errorf("repository status = %q, want only the instance file changed", got)
	}
	if got := git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Errorf("repository commits = %s, want 1", got)
	}
}

// The hub names a repository by its path below the root, a scan of the
// repository alone by its folder.
func TestRepositoryBelowASubfolder(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "gen", "zeta-app")
	goCLI(t, dir)
	h := hub.Hub{Instances: map[string]hub.Instance{"gen/zeta-app": {Path: dir}}}
	if err := e.store.Commit(context.Background(), "discover", h, nil); err != nil {
		t.Fatal(err)
	}

	res, err := e.adopt(t, dir, "go", "")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if res.Instance != "gen/zeta-app" || res.Version != 1 {
		t.Errorf("Result = %+v", res)
	}
	h, _ = e.store.Hub()
	if got := h.Units[unitGo].Versions[1].From; got != "gen/zeta-app" {
		t.Errorf("version 1 from = %q", got)
	}
}

func TestComponentFromFolder(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "nutrisho")
	ext := filepath.Join(dir, "extension")
	write(t, filepath.Join(ext, "package.json"), "{}")
	write(t, filepath.Join(ext, "tsconfig.json"), "{}")
	write(t, filepath.Join(ext, "wxt.config.ts"), "")
	write(t, filepath.Join(ext, "mk", "typescript.mk"), "test:\n\tpnpm test\n")
	goCLI(t, dir)

	res, err := e.adopt(t, filepath.Join(ext, "src"), "typescript", "")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if res.Unit != "make/typescript" {
		t.Errorf("unit = %q", res.Unit)
	}
	if got := synced(t, dir, "extension", res.Unit); got.Version != 1 || got.Path != "extension/mk/typescript.mk" {
		t.Errorf("synced extension = %+v", got)
	}
	res, err = e.adopt(t, ext, "go", ".")
	if err != nil || res.Unit != unitGo {
		t.Errorf("--component .: %+v, %v", res, err)
	}
}

func TestRefusals(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	tests := []struct {
		name, cwd, target, component string
		want                         []string
	}{
		{name: "local target", cwd: dir, target: "seed-db", want: []string{"seed-db", "not a shared include", "common", "language"}},
		{name: "include it lacks", cwd: dir, target: "python", want: []string{"mk/python.mk"}},
		{name: "not in an instance", cwd: e.root, target: "go", want: []string{"instance"}},
		{name: "no such component", cwd: dir, target: "go", component: "ui", want: []string{"ui"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := e.adopt(t, tt.cwd, tt.target, tt.component)
			if err == nil {
				t.Fatal("adopt error = nil")
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
	unchanged(t, e, dir)
}

func unchanged(t *testing.T, e env, dir string) {
	t.Helper()
	if got := git(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("repository changed: %q", got)
	}
	if got := git(t, e.store.Dir(), "rev-list", "--count", "HEAD"); got != "1" {
		t.Errorf("store commits = %s, want 1", got)
	}
}

func TestUncommitted(t *testing.T) {
	tests := []struct {
		name   string
		change func(t *testing.T, dir string)
		want   string
	}{
		{"edited include", func(t *testing.T, dir string) { write(t, filepath.Join(dir, pathGo), goMK+"x:\n") }, pathGo},
		{"edited helper", func(t *testing.T, dir string) { write(t, filepath.Join(dir, pathCover), "x\n") }, pathCover},
		{"new helper", func(t *testing.T, dir string) { write(t, filepath.Join(dir, "mk/go/new.sh"), "x\n") }, "mk/go/new.sh"},
		{"new include", func(t *testing.T, dir string) { write(t, filepath.Join(dir, "mk/common.mk"), "x:\n") }, "mk/common.mk"},
		{"deleted helper", func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, pathCover)); err != nil {
				t.Fatal(err)
			}
		}, pathCover},
		{"deleted helper, staged", func(t *testing.T, dir string) { git(t, dir, "rm", "-q", pathCover) }, "mk/go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			dir := filepath.Join(e.root, "api")
			goCLI(t, dir)
			tt.change(t, dir)
			name := "go"
			if tt.want == "mk/common.mk" {
				name = "common"
			}
			_, err := e.adopt(t, dir, name, "")
			if !errors.Is(err, adopt.ErrUncommitted) || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "commit") {
				t.Fatalf("error = %v, want ErrUncommitted naming %s", err, tt.want)
			}
			git(t, dir, "reset", "-q", "--hard")
			git(t, dir, "clean", "-qfd")
			unchanged(t, e, dir)
		})
	}
}

// seed gives the hub n versions of make/go, the last with last as go.mk.
func seed(t *testing.T, e env, n int, last string) {
	t.Helper()
	h, _ := e.store.Hub()
	u := hub.Unit{Versions: map[int]hub.Version{}}
	files := map[string][]byte{}
	for i := 1; i <= n; i++ {
		content := unit("test:\n\techo v" + string(rune('0'+i)) + "\n")
		if i == n {
			content = unit(last)
		}
		u.Versions[i] = hub.Version{From: "seed", Path: pathGo, Fingerprint: fingerprint.OfFiles(content)}
		for p, data := range content {
			files[store.VersionPath(unitGo, i)+"/"+p] = data
		}
	}
	h.Units = map[string]hub.Unit{unitGo: u}
	if err := e.store.Commit(context.Background(), "seed", h, files); err != nil {
		t.Fatal(err)
	}
}

func TestBehindTheHub(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	seed(t, e, 4, "test:\n\techo v4\n")
	if err := instance.SetSynced(dir, ".", unitGo, instance.Synced{Version: 3, Path: pathGo}); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "commit", "-q", "-am", "synced")
	_, err := e.adopt(t, dir, "go", "")
	if err == nil || !strings.Contains(err.Error(), "version 4") {
		t.Fatalf("error = %v, want one saying to update to version 4", err)
	}
	if h, _ := e.store.Hub(); h.Units[unitGo].Latest() != 4 {
		t.Error("a version was added")
	}
}

func TestNeverSynced(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	seed(t, e, 2, "test:\n\techo other\n")
	if _, err := e.adopt(t, dir, "go", ""); err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Fatalf("error = %v, want one saying to update to version 2", err)
	}
}

func TestAlreadyCanonical(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	seed(t, e, 4, goMK)
	res, err := e.adopt(t, dir, "go", "")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if res.Version != 4 || res.Created {
		t.Errorf("Result = %+v, want version 4, not created", res)
	}
	if h, _ := e.store.Hub(); h.Units[unitGo].Latest() != 4 {
		t.Error("a version was added")
	}
	if got := synced(t, dir, ".", unitGo); got.Version != 4 {
		t.Errorf("synced = %+v, want version 4", got)
	}
}

func TestNextVersion(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	if _, err := e.adopt(t, dir, "go", ""); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "commit", "-q", "-am", "synced")
	write(t, filepath.Join(dir, pathCover), "echo 90\n")
	git(t, dir, "commit", "-q", "-am", "stricter")
	res, err := e.adopt(t, dir, "go", "")
	if err != nil || res.Version != 2 || !res.Created {
		t.Fatalf("second adopt = %+v, %v; want version 2", res, err)
	}
}

type plainStrand struct{}

func (plainStrand) Name() string         { return "plain" }
func (plainStrand) Includes(string) bool { return true }

func TestStrandWithoutUnits(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	_, err := e.adoptUnits(dir, "", adopt.Ref{Strand: plainStrand{}, Name: "go"})
	if err == nil || !strings.Contains(err.Error(), "no units") {
		t.Errorf("error = %v, want one saying it has no units", err)
	}
}

const (
	unitSettings = "github/settings"
	moduleMain   = "infra/modules/repository/main.tf"
	workflow     = ".github/workflows/terraform.yml"
)

// withSettings makes a committed instance at dir holding github/settings.
func withSettings(t *testing.T, dir string) {
	t.Helper()
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\nnot_needed:\n  .: [make/go]\n")
	write(t, filepath.Join(dir, moduleMain), "resource {}\n")
	write(t, filepath.Join(dir, "infra/versions.tf"), "terraform {}\n")
	write(t, filepath.Join(dir, "infra/.gitignore"), "*.tfvars\n")
	write(t, filepath.Join(dir, "infra/main.tf"), "module {}\n")
	write(t, filepath.Join(dir, workflow), "name: Terraform\n")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
}

func TestRepositoryUnit(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	withSettings(t, dir)
	res, err := e.adoptFrom(t, "github", filepath.Join(dir, "infra"), "settings", "")
	if err != nil {
		t.Fatalf("adopt error = %v", err)
	}
	if want := (adopt.Result{Instance: "api", Component: ".", Unit: unitSettings, Version: 1, Created: true}); res != want {
		t.Errorf("adopt = %+v, want %+v", res, want)
	}
	files, err := e.store.Version(unitSettings, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]byte{
		moduleMain: []byte("resource {}\n"), "infra/versions.tf": []byte("terraform {}\n"),
		"infra/.gitignore": []byte("*.tfvars\n"), workflow: []byte("name: Terraform\n"),
	}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("version 1 = %q, want %q", files, want)
	}
	if got := synced(t, dir, ".", unitSettings); got.Version != 1 || got.Path != moduleMain {
		t.Errorf("synced = %+v", got)
	}
	if f, _ := instance.Load(dir); !reflect.DeepEqual(f.NotNeeded, map[string][]string{".": {unitGo}}) {
		t.Errorf("not_needed = %v, want it kept", f.NotNeeded)
	}
	if res, err := e.adoptFrom(t, "github", dir, "settings", "."); err != nil || res.Created {
		t.Errorf("again, with --component . = %+v, %v; want version 1 already there", res, err)
	}
}

func TestRepositoryUnit_title(t *testing.T) {
	const file = ".github/workflows/pr-title.yml"
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	write(t, filepath.Join(dir, file), "name: PR title\n")
	withSettings(t, dir)
	res, err := e.adoptFrom(t, "github", dir, "pr-title", "")
	if want := (adopt.Result{Instance: "api", Component: ".", Unit: "github/pr-title", Version: 1, Created: true}); err != nil || res != want {
		t.Fatalf("adopt = %+v, %v; want %+v", res, err, want)
	}
	if files, err := e.store.Version("github/pr-title", 1); err != nil || !reflect.DeepEqual(files, map[string][]byte{file: []byte("name: PR title\n")}) {
		t.Errorf("version 1 = %q, %v", files, err)
	}
	if h, err := e.store.Hub(); err != nil || h.Units[unitSettings].Latest() != 0 {
		t.Errorf("settings have version %d, %v; want none", h.Units[unitSettings].Latest(), err)
	}
}

func TestRepositoryUnit_refusals(t *testing.T) {
	tests := []struct {
		name            string
		change          func(t *testing.T, dir string)
		unit, component string
		want            string
	}{
		{name: "another component", unit: "settings", component: "infra", want: "whole repository"},
		{name: "not a unit", unit: "ci", want: "ci is not a unit of the github strand: its units are audit-go, audit-javascript, audit-python, ci-go, ci-javascript, ci-python, ci-swift, pr-template, pr-title, release-extension, release-go, release-python, release-swift, retry and settings"},
		{name: "workflow edited", change: func(t *testing.T, dir string) { write(t, filepath.Join(dir, workflow), "x\n") }, unit: "settings", want: workflow},
		{name: "new module file", change: func(t *testing.T, dir string) {
			write(t, filepath.Join(dir, "infra/modules/repository/new.tf"), "x\n")
		}, unit: "settings", want: "infra/modules/repository/new.tf"},
		{name: "workflow deleted, staged", change: func(t *testing.T, dir string) { git(t, dir, "rm", "-q", workflow) }, unit: "settings", want: workflow},
		{name: "another setup", change: func(t *testing.T, dir string) {
			git(t, dir, "mv", "infra", "terraform")
			git(t, dir, "commit", "-q", "-m", "move")
		}, unit: "settings", want: "api has no " + moduleMain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			dir := filepath.Join(e.root, "api")
			withSettings(t, dir)
			if tt.change != nil {
				tt.change(t, dir)
			}
			_, err := e.adoptFrom(t, "github", dir, tt.unit, tt.component)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one with %q", err, tt.want)
			}
			git(t, dir, "reset", "-q", "--hard")
			git(t, dir, "clean", "-qfd")
			unchanged(t, e, dir)
		})
	}
}

const auditGo = ".github/workflows/audit-go.yml"

func TestSeveralUnits(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	write(t, filepath.Join(dir, auditGo), "name: Audit\n")
	goCLI(t, dir)
	seed(t, e, 2, "test:\n\techo v2\n")
	if err := instance.SetSynced(dir, ".", unitGo, instance.Synced{Version: 2, Path: pathGo}); err != nil {
		t.Fatal(err)
	}
	before := git(t, e.store.Dir(), "rev-parse", "HEAD")

	res, err := e.adoptUnits(dir, "", ref(unitGo), ref("github/audit-go"), ref(unitGo))
	want := []adopt.Result{
		{Instance: "api", Component: ".", Unit: unitGo, Version: 3, Created: true},
		{Instance: "api", Component: ".", Unit: "github/audit-go", Version: 1, Created: true},
	}
	if err != nil || !reflect.DeepEqual(res, want) {
		t.Fatalf("adopt = %+v, %v; want %+v", res, err, want)
	}
	if got := git(t, e.store.Dir(), "rev-list", "--count", before+"..HEAD"); got != "1" {
		t.Errorf("store commits = %s, want one for both", got)
	}
	if got := git(t, e.store.Dir(), "log", "-1", "--format=%s"); got != "adopt make/go v3, github/audit-go v1 from api" {
		t.Errorf("store commit = %q", got)
	}
	if a, b := synced(t, dir, ".", unitGo), synced(t, dir, ".", "github/audit-go"); a.Version != 3 || b.Version != 1 {
		t.Errorf("synced = %+v, %+v", a, b)
	}
}

func TestSeveralUnits_oneRefused(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir)
	if _, err := e.adoptUnits(dir, "", ref(unitGo), ref("github/audit-go")); err == nil || !strings.Contains(err.Error(), auditGo) {
		t.Errorf("error = %v, want one naming %s", err, auditGo)
	}
	unchanged(t, e, dir)
}

// linked is goCLI with one more file in make/go: a link to target.
func linked(t *testing.T, dir, target string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
	goCLI(t, dir)
	if err := os.Symlink(target, filepath.Join(dir, "mk", "go", "tools")); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "link")
}

func TestLink(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	linked(t, dir, "../../tools")
	if _, err := e.adopt(t, dir, "go", ""); err != nil {
		t.Fatal(err)
	}
	want := unit(goMK)
	want["go/tools"] = gitx.Link("../../tools")
	if got, err := e.store.Version(unitGo, 1); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("version = %q, %v", got, err)
	}
}

func TestLink_refused(t *testing.T) {
	for name, target := range map[string]string{"absolute": "/Users/me/tools", "outside": "../../../tools"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			dir := filepath.Join(e.root, "api")
			linked(t, dir, target)
			_, err := e.adopt(t, dir, "go", "")
			if err == nil || !strings.Contains(err.Error(), "mk/go/tools") || !strings.Contains(err.Error(), target) {
				t.Errorf("error = %v, want one naming the link and its target", err)
			}
			unchanged(t, e, dir)
		})
	}
}
