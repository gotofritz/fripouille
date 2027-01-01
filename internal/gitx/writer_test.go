package gitx_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
)

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitx.NewRunner().Run(context.Background(), dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMergeFile(t *testing.T) {
	w := gitx.NewWriter(gitx.NewRunner())
	base := "a\nb\nc\nd\ne\n"
	tests := []struct {
		name, ours, theirs, want string
		conflicts                []gitx.LineRange
	}{
		{"clean", "A\nb\nc\nd\ne\n", "a\nb\nc\nd\nE\n", "A\nb\nc\nd\nE\n", nil},
		{"identical inputs", base, base, base, nil},
		{"same change both sides", "a\nB\nc\nd\ne\n", "a\nB\nc\nd\ne\n", "a\nB\nc\nd\ne\n", nil},
		{"conflict", "a\nX\nc\nd\ne\n", "a\nY\nc\nd\ne\n", "", []gitx.LineRange{{Start: 2, End: 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, conflicts, err := w.MergeFile(context.Background(), []byte(base), []byte(tt.ours), []byte(tt.theirs))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(conflicts, tt.conflicts) {
				t.Errorf("conflicts = %v, want %v", conflicts, tt.conflicts)
			}
			if tt.conflicts == nil && string(got) != tt.want {
				t.Errorf("merged = %q, want %q", got, tt.want)
			}
		})
	}
}

// snapshot is what the user has checked out: HEAD, the index and the
// working files.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	s := gitOut(t, dir, "rev-parse", "HEAD") + gitOut(t, dir, "symbolic-ref", "HEAD") + gitOut(t, dir, "ls-files", "--stage")
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.Name() == ".git" {
				return filepath.SkipDir
			}
			return err
		}
		data, err := os.ReadFile(p)
		s += p + "\n" + string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCommitFilesAndBranch(t *testing.T) {
	dir := newRepo(t)
	write(t, filepath.Join(dir, "mk", "go.mk"))
	write(t, filepath.Join(dir, "mk", "go", "old.sh"))
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "mk")
	// An uncommitted edit and a staged file the commit must not pick up.
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "staged"))
	git(t, dir, "add", "staged")
	before := snapshot(t, dir)

	ctx := context.Background()
	w := gitx.NewWriter(gitx.NewRunner())
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	commit, err := w.CommitFiles(ctx, dir, head, map[string][]byte{
		"mk/go.mk":     []byte("new\n"),
		"mk/go/new.sh": []byte("echo\n"),
		"mk/go/old.sh": nil,
	}, "frip update")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.CreateBranch(ctx, dir, "frip/update-1", commit); err != nil {
		t.Fatal(err)
	}
	if got := snapshot(t, dir); got != before {
		t.Errorf("the checkout changed:\nbefore %s\nafter %s", before, got)
	}
	if got := gitOut(t, dir, "ls-tree", "-r", "--name-only", "frip/update-1"); got != "README\nmk/go.mk\nmk/go/new.sh\n" {
		t.Errorf("branch tree = %q", got)
	}
	if got := gitOut(t, dir, "show", "frip/update-1:mk/go.mk"); got != "new\n" {
		t.Errorf("mk/go.mk = %q", got)
	}
	if got := gitOut(t, dir, "show", "-s", "--format=%P %an %s", "frip/update-1"); got != head+" frip frip update\n" {
		t.Errorf("commit = %q", got)
	}
	if err := w.CreateBranch(ctx, dir, "frip/update-1", commit); err == nil {
		t.Error("CreateBranch over an existing branch succeeded")
	}
}

func TestCommitFiles_badParent(t *testing.T) {
	_, err := gitx.NewWriter(gitx.NewRunner()).CommitFiles(context.Background(), newRepo(t), "nope", map[string][]byte{"a": []byte("x")}, "m")
	if err == nil {
		t.Error("CommitFiles with a bad parent succeeded")
	}
}

func TestAddWorktree(t *testing.T) {
	parent := t.TempDir()
	main := filepath.Join(parent, "main")
	if err := os.Mkdir(main, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, main, "init", "-q")
	write(t, filepath.Join(main, "README"))
	git(t, main, "add", ".")
	git(t, main, "commit", "-q", "-m", "init")
	git(t, main, "branch", "frip/update-1")
	before := snapshot(t, main)

	path := filepath.Join(parent, "frip-update-1")
	if err := gitx.NewWriter(gitx.NewRunner()).AddWorktree(context.Background(), main, path, "frip/update-1"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(gitOut(t, path, "symbolic-ref", "--short", "HEAD")); got != "frip/update-1" {
		t.Errorf("worktree branch = %q", got)
	}
	if got := snapshot(t, main); got != before {
		t.Error("the main checkout changed")
	}
	if err := gitx.NewWriter(gitx.NewRunner()).AddWorktree(context.Background(), main, path, "frip/update-1"); err == nil {
		t.Error("AddWorktree into an existing folder succeeded")
	}
}

func TestCommittedFiles(t *testing.T) {
	dir := newRepo(t)
	write(t, filepath.Join(dir, "mk", "go.mk"))
	write(t, filepath.Join(dir, "mk", "go", "a.sh"))
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "mk")
	write(t, filepath.Join(dir, "mk", "go", "untracked.sh"))
	got, err := gitx.NewRunner().CommittedFiles(context.Background(), dir, "mk")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"mk/go.mk", "mk/go/a.sh"}; !reflect.DeepEqual(got, want) {
		t.Errorf("CommittedFiles = %v, want %v", got, want)
	}
}

func TestDiff(t *testing.T) {
	r := gitx.NewRunner()
	ctx := context.Background()
	out, err := r.Diff(ctx, "mk/go.mk", []byte("a\nb\n"), []byte("a\nc\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--- a/mk/go.mk", "+++ b/mk/go.mk", "-b", "+c"} {
		if !strings.Contains(out, want) {
			t.Errorf("diff lacks %q:\n%s", want, out)
		}
	}
	if out, err := r.Diff(ctx, "x", []byte("same\n"), []byte("same\n")); err != nil || out != "" {
		t.Errorf("diff of equal content = %q, %v", out, err)
	}
	out, err = r.Diff(ctx, "new.sh", nil, []byte("x\n"))
	if err != nil || !strings.Contains(out, "+++ b/new.sh") || !strings.Contains(out, "--- /dev/null") {
		t.Errorf("diff of a new file = %q, %v", out, err)
	}
	out, err = r.Diff(ctx, "old.sh", []byte("x\n"), nil)
	if err != nil || !strings.Contains(out, "+++ /dev/null") {
		t.Errorf("diff of a deleted file = %q, %v", out, err)
	}
}

func TestCreate(t *testing.T) {
	ctx := context.Background()
	w := gitx.NewWriter(gitx.NewRunner())
	dir := filepath.Join(t.TempDir(), "new")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"go.mod": []byte("module x\n"), ".agents/a.md": []byte("a\n"), "link": gitx.Link(".agents/a.md")}
	if err := w.Create(ctx, dir, files, "chore: start"); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "log", "--format=%s %an %P", "main"); got != "chore: start frip \n" {
		t.Errorf("log = %q", got)
	}
	if got := gitOut(t, dir, "symbolic-ref", "--short", "HEAD") + gitOut(t, dir, "status", "--porcelain"); got != "main\n" {
		t.Errorf("branch and status = %q", got)
	}
	// What is committed: the status says that the folder is the same, and on
	// Windows git may check a link out as a file.
	for p, want := range files {
		if got, err := gitx.NewRunner().FileAt(ctx, dir, "main", p); err != nil || string(got) != string(want) {
			t.Errorf("%s = %q, %v; want %q", p, got, err, want)
		}
	}
	if err := w.Create(ctx, dir, files, "again"); err == nil || !strings.Contains(err.Error(), "is a repository already") {
		t.Errorf("again: error = %v", err)
	}
	if got := gitOut(t, dir, "rev-list", "--count", "main"); got != "1\n" {
		t.Errorf("commits = %q", got)
	}
}
