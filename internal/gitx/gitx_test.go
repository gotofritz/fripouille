package gitx_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/gitx"
)

// TestMain isolates the tests from the machine's git config (for example
// url.insteadOf rewrites), so remotes come back exactly as set.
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

// git runs a git command in dir for test setup, with a fixed identity.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_DATE=2026-11-28T10:00:00Z", "GIT_COMMITTER_DATE=2026-11-28T10:00:00Z")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "README")
	git(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func TestCommand_argsAndEnv(t *testing.T) {
	r := gitx.NewRunner()
	cmd := r.Command(context.Background(), "/repo", "rev-parse", "HEAD")

	wantArgs := []string{"git", "--no-pager", "-c", "core.fsmonitor=false", "-c", "core.quotepath=off", "-C", "/repo", "rev-parse", "HEAD"}
	if !slices.Equal(cmd.Args, wantArgs) {
		t.Errorf("Args = %q, want %q", cmd.Args, wantArgs)
	}
	for _, kv := range []string{"GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0"} {
		if !slices.Contains(cmd.Env, kv) {
			t.Errorf("Env lacks %s", kv)
		}
	}
}

func TestRun_timeout(t *testing.T) {
	r := gitx.NewRunner()
	r.Timeout = time.Nanosecond
	if _, err := r.Run(context.Background(), t.TempDir(), "version"); err == nil {
		t.Fatal("Run() error = nil, want a timeout error")
	}
}

func TestRun_cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := gitx.NewRunner().Run(ctx, t.TempDir(), "version"); err == nil {
		t.Fatal("Run() error = nil, want a cancellation error")
	}
}

func TestFacts(t *testing.T) {
	dir := newRepo(t)
	git(t, dir, "remote", "add", "origin", "git@github.com:acme/api.git")

	f := gitx.NewRunner().Facts(context.Background(), dir)

	if f.Branch != "main" {
		t.Errorf("Branch = %q, want main", f.Branch)
	}
	if len(f.Head) < 7 || strings.ContainsAny(f.Head, " \n") {
		t.Errorf("Head = %q, want a short commit id", f.Head)
	}
	if f.Origin != "git@github.com:acme/api.git" {
		t.Errorf("Origin = %q", f.Origin)
	}
	if f.GitHub != "acme/api" {
		t.Errorf("GitHub = %q, want acme/api", f.GitHub)
	}
}

func TestFacts_missingFactsAreEmpty(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q") // no commit, no remote

	f := gitx.NewRunner().Facts(context.Background(), dir)

	if f.Head != "" || f.Origin != "" || f.GitHub != "" {
		t.Errorf("Facts() = %+v, want empty head, origin and github", f)
	}
	if f.Branch != "main" {
		t.Errorf("Branch = %q, want main even before the first commit", f.Branch)
	}
}

func TestFacts_detachedHeadHasNoBranch(t *testing.T) {
	dir := newRepo(t)
	git(t, dir, "checkout", "-q", "--detach")

	if f := gitx.NewRunner().Facts(context.Background(), dir); f.Branch != "" {
		t.Errorf("Branch = %q, want empty for a detached head", f.Branch)
	}
}

func TestGitHubRepo(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://github.com/acme/api.git", "acme/api"},
		{"https://github.com/acme/api", "acme/api"},
		{"https://github.com/acme/api/", "acme/api"},
		{"git@github.com:acme/api.git", "acme/api"},
		{"git@github.com:acme/api", "acme/api"},
		{"ssh://git@github.com/acme/api.git", "acme/api"},
		{"https://gitlab.com/acme/api.git", ""},
		{"git@gitlab.com:acme/api.git", ""},
		{"https://github.com/acme", ""},
		{"https://github.com/acme/api/extra", ""},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			if got := gitx.GitHubRepo(tt.url); got != tt.want {
				t.Errorf("GitHubRepo(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func TestAvailable(t *testing.T) {
	if !gitx.NewRunner().Available() {
		t.Fatal("Available() = false, but git is installed")
	}
	t.Setenv("PATH", "")
	r := gitx.NewRunner()
	if r.Available() {
		t.Fatal("Available() = true with an empty PATH")
	}
	// The answer is cached: a second call gives the same result.
	if r.Available() {
		t.Fatal("Available() changed between calls")
	}
}

func write(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFiles(t *testing.T) {
	dir := newRepo(t)
	write(t, filepath.Join(dir, ".gitignore"))
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "node_modules", "left-pad", "package.json"))
	write(t, filepath.Join(dir, "tools", "pyproject.toml")) // untracked, not ignored
	write(t, filepath.Join(dir, "third_party", "lib", "go.mod"))
	git(t, filepath.Join(dir, "third_party", "lib"), "init", "-q") // nested repository
	sub := newRepo(t)
	git(t, dir, "-c", "protocol.file.allow=always", "submodule", "add", "-q", sub, "vendored") // gitlink

	got, err := gitx.NewRunner().Files(context.Background(), dir)
	if err != nil {
		t.Fatalf("Files() error = %v", err)
	}
	want := []string{".gitignore", ".gitmodules", "README", "tools/pyproject.toml"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Files() = %v, want %v", got, want)
	}
}

func TestFiles_notARepository(t *testing.T) {
	if _, err := gitx.NewRunner().Files(context.Background(), t.TempDir()); err == nil {
		t.Error("Files() outside a repository: want an error")
	}
}

func TestDirty(t *testing.T) {
	r := gitx.NewRunner()
	ctx := context.Background()
	dir := newRepo(t)
	if dirty, err := r.Dirty(ctx, dir); err != nil || dirty {
		t.Errorf("clean repo: Dirty() = %v, %v", dirty, err)
	}
	write(t, filepath.Join(dir, "new.txt"))
	if dirty, err := r.Dirty(ctx, dir); err != nil || !dirty {
		t.Errorf("untracked file: Dirty() = %v, %v", dirty, err)
	}
	if changed, err := r.TrackedChanges(ctx, dir); err != nil || changed {
		t.Errorf("untracked file: TrackedChanges() = %v, %v", changed, err)
	}
	git(t, dir, "add", "new.txt")
	if changed, err := r.TrackedChanges(ctx, dir); err != nil || !changed {
		t.Errorf("staged file: TrackedChanges() = %v, %v", changed, err)
	}
	git(t, dir, "commit", "-q", "-m", "add")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if dirty, err := r.Dirty(ctx, dir); err != nil || !dirty {
		t.Errorf("modified file: Dirty() = %v, %v", dirty, err)
	}
	if changed, err := r.TrackedChanges(ctx, dir); err != nil || !changed {
		t.Errorf("modified file: TrackedChanges() = %v, %v", changed, err)
	}
	if _, err := r.Dirty(ctx, t.TempDir()); err == nil {
		t.Error("Dirty() outside a repository: want an error")
	}
	if _, err := r.TrackedChanges(ctx, t.TempDir()); err == nil {
		t.Error("TrackedChanges() outside a repository: want an error")
	}
}

func TestLastCommits(t *testing.T) {
	dir := newRepo(t) // README committed 2026-11-28
	write(t, filepath.Join(dir, "Makefile"))
	write(t, filepath.Join(dir, "mk", "go.mk"))
	gitDated(t, dir, "2026-12-01T10:00:00Z", "add", ".")
	gitDated(t, dir, "2026-12-01T10:00:00Z", "commit", "-q", "-m", "make")
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitDated(t, dir, "2026-12-20T10:00:00Z", "commit", "-q", "-am", "change")
	write(t, filepath.Join(dir, "new.mk")) // untracked

	got, err := gitx.NewRunner().LastCommits(context.Background(), dir, []string{"Makefile", "mk/go.mk", "new.mk", "README"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"Makefile": "2026-12-20", "mk/go.mk": "2026-12-01", "README": "2026-11-28"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LastCommits() = %v, want %v", got, want)
	}
}

func TestLastCommits_manyPaths(t *testing.T) {
	dir := newRepo(t)
	var paths []string
	for i := range 250 {
		p := fmt.Sprintf("d/f%03d.mk", i)
		write(t, filepath.Join(dir, filepath.FromSlash(p)))
		paths = append(paths, p)
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "many")
	got, err := gitx.NewRunner().LastCommits(context.Background(), dir, paths)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 250 || got["d/f249.mk"] != "2026-11-28" {
		t.Errorf("LastCommits() gave %d dates, f249 = %q", len(got), got["d/f249.mk"])
	}
}

func TestLastCommits_errors(t *testing.T) {
	if _, err := gitx.NewRunner().LastCommits(context.Background(), t.TempDir(), []string{"x"}); err == nil {
		t.Error("outside a repository: want an error")
	}
	got, err := gitx.NewRunner().LastCommits(context.Background(), t.TempDir(), nil)
	if err != nil || len(got) != 0 {
		t.Errorf("no paths: %v, %v", got, err)
	}
}

func gitDated(t *testing.T, dir, date string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestCommitted(t *testing.T) {
	r := gitx.NewRunner()
	ctx := context.Background()
	dir := newRepo(t)
	got, err := r.Committed(ctx, dir, "README")
	if err != nil || string(got) != "x" {
		t.Errorf("Committed(README) = %q, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.Committed(ctx, dir, "README"); string(got) != "x" {
		t.Errorf("Committed() after an edit = %q, want the committed content", got)
	}
	write(t, filepath.Join(dir, "new.mk"))
	if _, err := r.Committed(ctx, dir, "new.mk"); err == nil {
		t.Error("Committed() of an untracked file: want an error")
	}
}

func TestPathClean(t *testing.T) {
	r := gitx.NewRunner()
	ctx := context.Background()
	dir := newRepo(t)
	if clean, err := r.PathClean(ctx, dir, "README"); err != nil || !clean {
		t.Errorf("committed file: PathClean() = %v, %v", clean, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "new.mk"))
	for _, p := range []string{"README", "new.mk"} {
		if clean, err := r.PathClean(ctx, dir, p); err != nil || clean {
			t.Errorf("%s: PathClean() = %v, %v; want false", p, clean, err)
		}
	}
	if _, err := r.PathClean(ctx, t.TempDir(), "x"); err == nil {
		t.Error("PathClean() outside a repository: want an error")
	}
	if h, err := r.Head(ctx, dir); err != nil || len(h) < 7 {
		t.Errorf("Head() = %q, %v", h, err)
	}
	if _, err := r.Head(ctx, t.TempDir()); err == nil {
		t.Error("Head() outside a repository: want an error")
	}
}
