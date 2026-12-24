package adopt_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "0"} {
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

const testTarget = "## Run the tests\ntest:\n\tgo test ./...\n"

const makefile = "help:\n\t@echo help\n\n" + testTarget + "\nseed-db:\n\tgo run ./seed\n"

// goCLI makes a committed go cli instance at dir.
func goCLI(t *testing.T, dir, mk string) {
	t.Helper()
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, "go.mod"), "module x\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n")
	write(t, filepath.Join(dir, "Makefile"), mk)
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

func (e env) adopt(t *testing.T, cwd, target, component string) (adopt.Result, error) {
	t.Helper()
	return adopt.Run(context.Background(), adopt.Options{
		Cwd: cwd, Strand: strand.All()[0], Target: target, Component: component,
		Config: config.Config{MaxDepth: 2}, Git: gitx.NewRunner(), Store: e.store,
	})
}

func synced(t *testing.T, dir, comp, key string) instance.Synced {
	t.Helper()
	f, _ := instance.Load(dir)
	return f.Synced[comp][key]
}

func TestFirstVersion(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "fripouille")
	goCLI(t, dir, makefile)
	head := git(t, dir, "rev-parse", "--short", "HEAD")

	res, err := e.adopt(t, dir, "test", "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Unit != "make/go/cli/test" || res.Version != 1 || !res.Created {
		t.Errorf("Result = %+v", res)
	}
	h, _ := e.store.Hub()
	v := h.Units["make/go/cli/test"].Versions[1]
	want := hub.Version{From: "fripouille", Commit: head, Path: "Makefile", Fingerprint: fingerprint.Of([]byte(testTarget))}
	if v != want {
		t.Errorf("version 1 = %+v, want %+v", v, want)
	}
	content, err := e.store.Version("make/go/cli/test", 1)
	if err != nil || string(content) != testTarget {
		t.Errorf("stored content = %q, %v", content, err)
	}
	if got := git(t, e.store.Dir(), "log", "-1", "--format=%s"); !strings.Contains(got, "make/go/cli/test") || !strings.Contains(got, "1") {
		t.Errorf("store commit = %q", got)
	}
	if got := synced(t, dir, ".", "make/go/cli/test"); got.Version != 1 || got.Path != "Makefile" {
		t.Errorf("synced = %+v", got)
	}
	if got := git(t, dir, "status", "--porcelain"); got != "M .fripouille.yml" {
		t.Errorf("repository status = %q, want only the instance file changed", got)
	}
	if got := git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Errorf("repository commits = %s, want 1", got)
	}
}

func TestComponentFromFolder(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "nutrisho")
	ext := filepath.Join(dir, "extension")
	write(t, filepath.Join(ext, "package.json"), "{}")
	write(t, filepath.Join(ext, "tsconfig.json"), "{}")
	write(t, filepath.Join(ext, "wxt.config.ts"), "")
	write(t, filepath.Join(ext, "Makefile"), testTarget)
	goCLI(t, dir, makefile)

	res, err := e.adopt(t, filepath.Join(ext, "src"), "test", "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Unit != "make/typescript/browser-extension/test" {
		t.Errorf("unit = %q", res.Unit)
	}
	if got := synced(t, dir, "extension", res.Unit); got.Version != 1 {
		t.Errorf("synced extension = %+v", got)
	}
	res, err = e.adopt(t, ext, "test", ".")
	if err != nil || res.Unit != "make/go/cli/test" {
		t.Errorf("--component .: %+v, %v", res, err)
	}
}

func TestRefusals(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	tests := []struct {
		name, cwd, target, component string
		want                         []string
	}{
		{name: "local target", cwd: dir, target: "seed-db", want: []string{"seed-db", "local"}},
		{name: "no such target", cwd: dir, target: "deploy", want: []string{"deploy"}},
		{name: "not in an instance", cwd: e.root, target: "test", want: []string{"instance"}},
		{name: "no such component", cwd: dir, target: "test", component: "ui", want: []string{"ui"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := e.adopt(t, tt.cwd, tt.target, tt.component)
			if err == nil {
				t.Fatal("Run() error = nil")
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

func TestUncommittedEdit(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	write(t, filepath.Join(dir, "Makefile"), makefile+"\nextra:\n\techo\n")
	_, err := e.adopt(t, dir, "test", "")
	if !errors.Is(err, adopt.ErrUncommitted) || !strings.Contains(err.Error(), "commit") {
		t.Fatalf("error = %v, want ErrUncommitted", err)
	}
	git(t, dir, "checkout", "--", "Makefile")
	unchanged(t, e, dir)
}

// seed gives the hub n versions of make/go/cli/test, the last with content.
func seed(t *testing.T, e env, n int, last string) {
	t.Helper()
	h, _ := e.store.Hub()
	u := hub.Unit{Versions: map[int]hub.Version{}}
	files := map[string][]byte{}
	for i := 1; i <= n; i++ {
		c := "test:\n\techo v" + string(rune('0'+i)) + "\n"
		if i == n {
			c = last
		}
		u.Versions[i] = hub.Version{From: "seed", Path: "Makefile", Fingerprint: fingerprint.Of([]byte(c))}
		files[store.VersionPath("make/go/cli/test", i)] = []byte(c)
	}
	h.Units = map[string]hub.Unit{"make/go/cli/test": u}
	if err := e.store.Commit(context.Background(), "seed", h, files); err != nil {
		t.Fatal(err)
	}
}

func TestBehindTheHub(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	seed(t, e, 4, "test:\n\techo v4\n")
	if err := instance.SetSynced(dir, ".", "make/go/cli/test", instance.Synced{Version: 3, Path: "Makefile"}); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "commit", "-q", "-am", "synced")
	_, err := e.adopt(t, dir, "test", "")
	if err == nil || !strings.Contains(err.Error(), "version 4") {
		t.Fatalf("error = %v, want one saying to update to version 4", err)
	}
	if h, _ := e.store.Hub(); h.Units["make/go/cli/test"].Latest() != 4 {
		t.Error("a version was added")
	}
}

func TestNeverSynced(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	seed(t, e, 2, "test:\n\techo other\n")
	if _, err := e.adopt(t, dir, "test", ""); err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Fatalf("error = %v, want one saying to update to version 2", err)
	}
}

func TestAlreadyCanonical(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	seed(t, e, 4, testTarget)
	res, err := e.adopt(t, dir, "test", "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if res.Version != 4 || res.Created {
		t.Errorf("Result = %+v, want version 4, not created", res)
	}
	if h, _ := e.store.Hub(); h.Units["make/go/cli/test"].Latest() != 4 {
		t.Error("a version was added")
	}
	if got := synced(t, dir, ".", "make/go/cli/test"); got.Version != 4 {
		t.Errorf("synced = %+v, want version 4", got)
	}
}

func TestNextVersion(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	if _, err := e.adopt(t, dir, "test", ""); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "commit", "-q", "-am", "synced")
	write(t, filepath.Join(dir, "Makefile"), strings.Replace(makefile, "go test ./...", "go test -race ./...", 1))
	git(t, dir, "commit", "-q", "-am", "race")
	res, err := e.adopt(t, dir, "test", "")
	if err != nil || res.Version != 2 || !res.Created {
		t.Fatalf("second adopt = %+v, %v; want version 2", res, err)
	}
}

type plainStrand struct{}

func (plainStrand) Name() string         { return "plain" }
func (plainStrand) Includes(string) bool { return true }

type itemsOnly struct{ plainStrand }

func (itemsOnly) Items(string) []strand.Item { return nil }

func TestStrandWithoutUnits(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	goCLI(t, dir, makefile)
	for _, s := range []strand.Strand{plainStrand{}, itemsOnly{}} {
		_, err := adopt.Run(context.Background(), adopt.Options{Cwd: dir, Strand: s, Target: "test", Config: config.Config{MaxDepth: 2}, Git: gitx.NewRunner(), Store: e.store})
		if err == nil || !strings.Contains(err.Error(), "no units") {
			t.Errorf("%T: error = %v, want one saying it has no units", s, err)
		}
	}
}
