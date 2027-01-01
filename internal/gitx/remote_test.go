package gitx_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
)

func gitDo(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// behindClone is a clone whose origin has one commit more.
func behindClone(t *testing.T) (origin, clone, newest string) {
	t.Helper()
	root := t.TempDir()
	origin, clone = filepath.Join(root, "origin.git"), filepath.Join(root, "clone")
	other := filepath.Join(root, "other")
	gitDo(t, root, "init", "-q", "--bare", origin)
	// Or a push starts a gc there that outlives the test.
	gitDo(t, root, "-C", origin, "config", "receive.autogc", "false")
	gitDo(t, root, "clone", "-q", origin, other)
	gitDo(t, other, "commit", "-q", "--allow-empty", "-m", "one")
	gitDo(t, other, "push", "-q", "origin", "HEAD:main")
	gitDo(t, root, "clone", "-q", origin, clone)
	gitDo(t, other, "commit", "-q", "--allow-empty", "-m", "two")
	gitDo(t, other, "push", "-q", "origin", "HEAD:main")
	return origin, clone, gitDo(t, other, "rev-parse", "HEAD")
}

func TestWriter_Fetch(t *testing.T) {
	_, clone, newest := behindClone(t)
	before, branches := snapshot(t, clone), gitDo(t, clone, "branch", "-v")
	got, err := gitx.NewWriter(gitx.NewRunner()).Fetch(context.Background(), clone, "main")
	if err != nil || got != newest {
		t.Errorf("Fetch() = %q, %v, want %s", got, err, newest)
	}
	if after := snapshot(t, clone); after != before {
		t.Errorf("the checkout changed:\n%s\nwas\n%s", after, before)
	}
	if after := gitDo(t, clone, "branch"); after != "* main" || !strings.Contains(branches, "one") || !strings.Contains(gitDo(t, clone, "log", "-1", "--format=%s", "main"), "one") {
		t.Errorf("the local branches changed: %q", after)
	}
	if _, err := gitx.NewWriter(gitx.NewRunner()).Fetch(context.Background(), clone, "gone"); err == nil {
		t.Error("Fetch() of a missing branch gave no error")
	}
}

func TestWriter_PushNew(t *testing.T) {
	ctx := context.Background()
	origin, clone, _ := behindClone(t)
	w := gitx.NewWriter(gitx.NewRunner())
	base := gitDo(t, clone, "rev-parse", "HEAD")
	first, err := w.CommitFiles(ctx, clone, base, map[string][]byte{"a": []byte("1")}, "first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := w.CommitFiles(ctx, clone, first, map[string][]byte{"a": []byte("2")}, "second")
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, clone) + gitDo(t, clone, "branch")
	if err := w.PushNew(ctx, clone, first, "frip/update-x-1"); err != nil {
		t.Fatal(err)
	}
	if got := gitDo(t, origin, "rev-parse", "frip/update-x-1"); got != first {
		t.Errorf("pushed %s, want %s", got, first)
	}
	// second would be a fast-forward: it is refused because the branch is there.
	if err := w.PushNew(ctx, clone, second, "frip/update-x-1"); err == nil {
		t.Error("a second push to the same branch gave no error")
	}
	if got := gitDo(t, origin, "rev-parse", "frip/update-x-1"); got != first {
		t.Errorf("the branch moved to %s", got)
	}
	if after := snapshot(t, clone) + gitDo(t, clone, "branch"); after != before {
		t.Errorf("the checkout changed:\n%s\nwas\n%s", after, before)
	}
	got, err := w.RemoteBranches(ctx, clone, "frip/update-")
	if err != nil || !reflect.DeepEqual(got, []string{"frip/update-x-1"}) {
		t.Errorf("RemoteBranches() = %v, %v", got, err)
	}
}

func TestRunner_atRevision(t *testing.T) {
	ctx := context.Background()
	_, clone, _ := behindClone(t)
	r := gitx.NewRunner()
	rev, err := gitx.NewWriter(r).CommitFiles(ctx, clone, "HEAD", map[string][]byte{"d/a": []byte("1")}, "new")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.FileAt(ctx, clone, rev, "d/a"); err != nil || string(got) != "1" {
		t.Errorf("FileAt() = %q, %v", got, err)
	}
	if got, err := r.FilesAt(ctx, clone, rev, "."); err != nil || !reflect.DeepEqual(got, []string{"d/a"}) {
		t.Errorf("FilesAt() = %v, %v", got, err)
	}
	if _, err := r.Committed(ctx, clone, "d/a"); err == nil {
		t.Error("Committed() found a file that HEAD does not have")
	}
}

// A plan reads the same files of a commit many times, and each git call is slow.
func TestRunner_FileAt_once(t *testing.T) {
	ctx, r, dir := context.Background(), gitx.NewRunner(), t.TempDir()
	gitDo(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitDo(t, dir, "add", "a")
	gitDo(t, dir, "commit", "-q", "-m", "one")
	rev := gitDo(t, dir, "rev-parse", "HEAD")
	for _, rev := range []string{rev, "HEAD"} {
		got, err := r.FileAt(ctx, dir, rev, "a")
		if err != nil {
			t.Fatal(err)
		}
		got[0] = 'x'
	}
	if err := os.Rename(filepath.Join(dir, ".git"), filepath.Join(dir, "gone")); err != nil {
		t.Fatal(err)
	}
	if got, err := r.FileAt(ctx, dir, rev, "a"); err != nil || string(got) != "1" {
		t.Errorf("FileAt() of a commit = %q, %v; want what was read before", got, err)
	}
	if _, err := r.FileAt(ctx, dir, "HEAD", "a"); err == nil {
		t.Error("FileAt() remembers HEAD, which can move")
	}
}

func TestRunner_HeadIncludes(t *testing.T) {
	ctx, r := context.Background(), gitx.NewRunner()
	_, clone, newest := behindClone(t)
	check := func(what, commit string, want bool) {
		t.Helper()
		if got, err := r.HeadIncludes(ctx, clone, commit); err != nil || got != want {
			t.Errorf("%s: HeadIncludes() = %v, %v, want %v", what, got, err, want)
		}
	}
	first := gitDo(t, clone, "rev-parse", "HEAD")
	check("its own", first, true)
	check("never seen", newest, false)
	gitDo(t, clone, "fetch", "-q")
	check("fetched", newest, false)
	gitDo(t, clone, "commit", "-q", "--allow-empty", "-m", "mine")
	check("one more here", first, true)
	if _, err := r.HeadIncludes(ctx, t.TempDir(), first); err == nil {
		t.Error("no error outside a repository")
	}
}
