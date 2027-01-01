package provision_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/provision"
	"github.com/gotofritz/fripouille/internal/store"
)

const (
	module   = "infra/modules/repository/main.tf"
	workflow = ".github/workflows/terraform.yml"
)

// env is a store and the folder repositories are in.
type env struct {
	root  string
	store *store.Store
	hub   hub.Hub
}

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

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{root: t.TempDir(), store: store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner())}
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

// repo makes a committed instance.
func (e *env) repo(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(e.root, name)
	if _, ok := files[".fripouille.yml"]; !ok {
		put(t, dir, ".fripouille.yml", "# kept\ncomponents:\n  .: { tags: [cli] }\n")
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

func plan(t *testing.T, opts provision.Options) provision.Plan {
	t.Helper()
	p, err := provision.Make(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// apply carries p out and returns what it said.
func apply(t *testing.T, p provision.Plan) string {
	t.Helper()
	var said []string
	if _, err := provision.Apply(context.Background(), p, func(s string) { said = append(said, s) }); err != nil {
		t.Fatal(err)
	}
	return strings.Join(said, "\n")
}

// describe is all of p that the user reads.
func describe(p provision.Plan) string {
	var b strings.Builder
	for _, s := range p.Steps {
		fmt.Fprintln(&b, s.Text+"\n"+strings.Join(s.Details, "\n"))
	}
	for _, m := range p.Leave {
		fmt.Fprintln(&b, m.Title+"\n"+m.Text)
	}
	return b.String() + strings.Join(p.Notes, "\n")
}
