package gitx_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
)

// needLinks skips where a link cannot be made, or git checks it out as a file.
func needLinks(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
}

func symlink(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

func TestLink(t *testing.T) {
	const target = "../../.agents/skills/tdd"
	data := gitx.Link(target)
	if got, ok := gitx.LinkTarget(data); !ok || got != target {
		t.Errorf("LinkTarget = %q, %v", got, ok)
	}
	if _, ok := gitx.LinkTarget([]byte(target)); ok {
		t.Error("a file holding a path is not a link")
	}
}

func TestLinkLeaves(t *testing.T) {
	for _, tt := range []struct {
		target string
		want   bool
	}{
		{"../../.agents/skills/tdd", false},
		{"other", false},
		{"../../..", true},
		{"../../../elsewhere", true},
		{"/Users/me/skills/tdd", true},
		{`C:\skills\tdd`, true},
		{"", true},
	} {
		if got := gitx.LinkLeaves(".claude/skills/tdd", tt.target); got != tt.want {
			t.Errorf("LinkLeaves(%q) = %v, want %v", tt.target, got, tt.want)
		}
	}
}

func TestReadWriteFile_link(t *testing.T) {
	needLinks(t)
	dir := t.TempDir()
	p := filepath.Join(dir, "a", "link")
	if err := gitx.WriteFile(p, gitx.Link("../elsewhere")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(p); err != nil || got != "../elsewhere" {
		t.Errorf("link = %q, %v", got, err)
	}
	got, err := gitx.ReadFile(p) // its target does not exist
	if err != nil || !bytes.Equal(got, gitx.Link("../elsewhere")) {
		t.Errorf("ReadFile = %q, %v", got, err)
	}
	if err := gitx.WriteFile(filepath.Join(dir, "a", "file"), []byte("text")); err != nil {
		t.Fatal(err)
	}
	if got, err := gitx.ReadFile(filepath.Join(dir, "a", "file")); err != nil || string(got) != "text" {
		t.Errorf("ReadFile = %q, %v", got, err)
	}
	if _, err := gitx.ReadFile(filepath.Join(dir, "none")); err == nil {
		t.Error("want an error for a missing file")
	}
}

func TestFileAt_link(t *testing.T) {
	needLinks(t)
	dir := newRepo(t)
	symlink(t, "../skills/tdd", filepath.Join(dir, ".claude", "tdd"))
	put(t, filepath.Join(dir, "path.txt"), "../skills/tdd")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "link")
	r := gitx.NewRunner()
	if got, err := r.Committed(context.Background(), dir, ".claude/tdd"); err != nil || !bytes.Equal(got, gitx.Link("../skills/tdd")) {
		t.Errorf("link = %q, %v", got, err)
	}
	if got, err := r.Committed(context.Background(), dir, "path.txt"); err != nil || string(got) != "../skills/tdd" {
		t.Errorf("file = %q, %v", got, err)
	}
}

// A folder gives way to a link, and the other way round.
func TestCommitFiles_link(t *testing.T) {
	dir := newRepo(t)
	if err := os.MkdirAll(filepath.Join(dir, "skills", "tdd"), 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "skills", "tdd", "SKILL.md"), "own\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "folder")
	w, ctx := gitx.NewWriter(gitx.NewRunner()), context.Background()
	linked, err := w.CommitFiles(ctx, dir, "HEAD", map[string][]byte{"skills/tdd": gitx.Link("../shared/tdd"), "skills/tdd/SKILL.md": nil}, "link")
	if err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "ls-tree", linked, "skills/"); !strings.HasPrefix(got, "120000 blob ") {
		t.Errorf("tree = %q, want a link", got)
	}
	if got := gitOut(t, dir, "show", linked+":skills/tdd"); got != "../shared/tdd" {
		t.Errorf("target = %q", got)
	}
	back, err := w.CommitFiles(ctx, dir, linked, map[string][]byte{"skills/tdd": nil, "skills/tdd/SKILL.md": []byte("own\n")}, "folder")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := gitx.NewRunner().FilesAt(ctx, dir, back, "skills"); err != nil || !reflect.DeepEqual(got, []string{"skills/tdd/SKILL.md"}) {
		t.Errorf("files = %v, %v", got, err)
	}
}

func TestDiff_link(t *testing.T) {
	got, err := gitx.NewRunner().Diff(context.Background(), "skills/tdd", nil, gitx.Link("../shared/tdd"))
	if err != nil || !strings.Contains(got, "+link to ../shared/tdd\n") {
		t.Errorf("diff = %q, %v", got, err)
	}
}
