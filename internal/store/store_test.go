package store_test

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

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/store"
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
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestDir(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	cfg := filepath.Join(home, ".config", "fripouille", "fripouille.yml")
	env := func(vals map[string]string) func(string) string {
		return func(k string) string { return vals[k] }
	}
	tests := []struct {
		name, configured string
		env              map[string]string
		want             string
	}{
		{name: "default", want: filepath.Join(home, ".local", "share", "fripouille")},
		{name: "XDG_DATA_HOME", env: map[string]string{"XDG_DATA_HOME": filepath.FromSlash("/data")}, want: filepath.FromSlash("/data/fripouille")},
		{name: "from config", configured: filepath.Join(home, "dotfiles", "frip-store"), env: map[string]string{"XDG_DATA_HOME": "/data"}, want: filepath.Join(home, "dotfiles", "frip-store")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.Dir(tt.configured, env(tt.env), home, cfg)
			if err != nil || got != tt.want {
				t.Errorf("Dir() = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
	for _, bad := range []string{filepath.Dir(cfg), filepath.Join(home, ".config")} {
		if _, err := store.Dir(bad, env(nil), home, cfg); err == nil || !strings.Contains(err.Error(), "store") {
			t.Errorf("Dir(%q) error = %v, want one naming the store setting", bad, err)
		}
	}
}

func TestCreate(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "store")
	s := store.Open(dir, gitx.NewRunner())
	if s.Exists() {
		t.Fatal("Exists() before Create = true")
	}
	if err := s.Create(ctx, hub.Hub{Root: "~/work"}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !s.Exists() || s.Dir() != dir || s.HubPath() != filepath.Join(dir, "hub.yml") {
		t.Errorf("after Create: Exists %v, Dir %q, HubPath %q", s.Exists(), s.Dir(), s.HubPath())
	}
	if got := git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Errorf("commits = %s, want 1", got)
	}
	if got := git(t, dir, "log", "-1", "--format=%an <%ae>"); got != "frip <frip@localhost>" {
		t.Errorf("author = %q", got)
	}
	if got := git(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("store not clean: %q", got)
	}
	h, err := s.Hub()
	if err != nil || h.Root != "~/work" {
		t.Errorf("Hub() = %+v, %v", h, err)
	}

	// An empty folder is fine; one in use is not.
	empty := t.TempDir()
	if err := store.Open(empty, gitx.NewRunner()).Create(ctx, hub.Hub{}); err != nil {
		t.Errorf("Create() in an empty folder: %v", err)
	}
	used := t.TempDir()
	if err := os.WriteFile(filepath.Join(used, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = store.Open(used, gitx.NewRunner()).Create(ctx, hub.Hub{})
	if !errors.Is(err, store.ErrInUse) || !strings.Contains(err.Error(), used) {
		t.Errorf("Create() in a folder in use: %v, want ErrInUse naming it", err)
	}
	if _, err := os.Stat(filepath.Join(used, ".git")); err == nil {
		t.Error("Create() in a folder in use made a repository")
	}
	if err := store.Open(dir, gitx.NewRunner()).Create(ctx, hub.Hub{}); !errors.Is(err, store.ErrInUse) {
		t.Errorf("Create() over a store: %v, want ErrInUse", err)
	}
}

func newStore(t *testing.T) *store.Store {
	t.Helper()
	s := store.Open(filepath.Join(t.TempDir(), "store"), gitx.NewRunner())
	if err := s.Create(context.Background(), hub.Hub{}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCommit(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	h := hub.Hub{Root: "~/work", Instances: map[string]hub.Instance{"a": {Path: "/w/a"}}}
	files := map[string][]byte{
		"units/make/go/1/go.mk":       []byte("test:\n\tgo test ./...\n"),
		"units/make/go/1/go/cover.sh": []byte("echo\r\n"),
	}
	if err := s.Commit(ctx, "adopt make/go v1 from a", h, files); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	if got := git(t, s.Dir(), "log", "-1", "--format=%s"); got != "adopt make/go v1 from a" {
		t.Errorf("last commit = %q", got)
	}
	if got := git(t, s.Dir(), "status", "--porcelain"); got != "" {
		t.Errorf("store not clean: %q", got)
	}
	got, err := s.Version("make/go", 1)
	want := map[string][]byte{"go.mk": []byte("test:\n\tgo test ./...\n"), "go/cover.sh": []byte("echo\r\n")}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Version() = %q, %v; want both files, byte for byte", got, err)
	}
	if _, err := s.Version("make/go", 2); err == nil {
		t.Error("Version() of a missing version: want an error")
	}
	loaded, err := s.Hub()
	if err != nil || loaded.Instances["a"].Path != "/w/a" {
		t.Errorf("Hub() = %+v, %v", loaded, err)
	}

	// Committing the same hub and no files changes nothing.
	if err := s.Commit(ctx, "again", h, nil); err != nil {
		t.Fatalf("Commit() with no change: %v", err)
	}
	if got := git(t, s.Dir(), "rev-list", "--count", "HEAD"); got != "2" {
		t.Errorf("commits = %s, want 2 (no empty commit)", got)
	}
}

func TestCommit_dirtyStore(t *testing.T) {
	s := newStore(t)
	if err := os.WriteFile(s.HubPath(), []byte("root: ~/x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := s.Commit(context.Background(), "register a", hub.Hub{Instances: map[string]hub.Instance{"a": {}}}, nil)
	if err == nil || !strings.Contains(err.Error(), s.Dir()) {
		t.Fatalf("Commit() error = %v, want one naming the store", err)
	}
	if data, _ := os.ReadFile(s.HubPath()); string(data) != "root: ~/x\n" {
		t.Errorf("hand edit overwritten: %q", data)
	}
}

func TestCommit_failureRestores(t *testing.T) {
	s := newStore(t)
	before, err := os.ReadFile(s.HubPath())
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(s.Dir(), ".git", "index.lock")
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err = s.Commit(context.Background(), "x", hub.Hub{Root: "~/w"}, map[string][]byte{"units/k/1/a.mk": []byte("x"), "units/k/1/a/b.sh": []byte("y")})
	if err == nil {
		t.Fatal("Commit() with a locked index: want an error")
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(s.HubPath()); string(after) != string(before) {
		t.Errorf("hub not restored: %q", after)
	}
	if _, err := os.Stat(filepath.Join(s.Dir(), "units")); err == nil {
		t.Error("new folder left behind")
	}
	if got := git(t, s.Dir(), "status", "--porcelain"); got != "" {
		t.Errorf("store not clean after a failed commit: %q", got)
	}
}

func TestHub_missingStore(t *testing.T) {
	s := store.Open(filepath.Join(t.TempDir(), "none"), gitx.NewRunner())
	h, err := s.Hub()
	if err != nil || len(h.Instances) != 0 {
		t.Errorf("Hub() of a missing store = %+v, %v; want empty", h, err)
	}
	if err := s.Commit(context.Background(), "x", hub.Hub{}, nil); err == nil {
		t.Error("Commit() to a missing store: want an error")
	}
}

func TestCommit_ignoredFiles(t *testing.T) {
	s := newStore(t)
	files := map[string][]byte{"units/github/settings/1/infra/.gitignore": []byte("*.hcl\n"), "units/github/settings/1/infra/x.hcl": []byte("x\n")}
	if err := s.Commit(context.Background(), "v1", hub.Hub{Root: "/w"}, files); err != nil {
		t.Fatal(err)
	}
	if got := git(t, s.Dir(), "ls-files", "units"); !strings.Contains(got, "infra/x.hcl") {
		t.Errorf("committed = %q, want the file the unit's own .gitignore matches too", got)
	}
}

func TestVerified(t *testing.T) {
	s := newStore(t)
	const key = "make/go"
	content := map[string][]byte{"go.mk": []byte("test:\n")}
	h := hub.Hub{Units: map[string]hub.Unit{key: {Versions: map[int]hub.Version{
		1: {Fingerprint: fingerprint.OfFiles(content)}, 2: {Fingerprint: "other"},
	}}}}
	files := map[string][]byte{}
	for n := 1; n <= 2; n++ {
		files[store.VersionPath(key, n)+"/go.mk"] = content["go.mk"]
	}
	if err := s.Commit(context.Background(), "v", h, files); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Verified(h, key, 1); err != nil || !reflect.DeepEqual(got, content) {
		t.Errorf("Verified(1) = %q, %v", got, err)
	}
	for n, want := range map[int]string{2: "does not match its fingerprint", 3: "missing from the store"} {
		if _, err := s.Verified(h, key, n); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Verified(%d): error = %v, want %q", n, err, want)
		}
	}
}

func TestCommit_link(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
	s := newStore(t)
	files := map[string][]byte{"SKILL.md": []byte("x\n"), ".claude/tdd": gitx.Link("../nowhere")}
	if err := s.Commit(context.Background(), "link", hub.Hub{}, map[string][]byte{
		"units/agents/tdd/1/SKILL.md": files["SKILL.md"], "units/agents/tdd/1/.claude/tdd": files[".claude/tdd"],
	}); err != nil {
		t.Fatal(err)
	}
	if got := git(t, s.Dir(), "ls-tree", "HEAD", "units/agents/tdd/1/.claude/tdd"); !strings.HasPrefix(got, "120000 ") {
		t.Errorf("tree = %q, want a link", got)
	}
	if got, err := s.Version("agents/tdd", 1); err != nil || !reflect.DeepEqual(got, files) {
		t.Errorf("Version() = %q, %v", got, err)
	}
}
