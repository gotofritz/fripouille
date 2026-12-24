package discover_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/discover"
	"github.com/gotofritz/fripouille/internal/ignore"
)

// tree creates the given directories (slash-separated) under a temp root.
// A path ending in "/.git" makes a .git directory; "=.git" makes a .git file,
// as in a worktree.
func tree(t *testing.T, paths ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, p := range paths {
		if strings.HasSuffix(p, "=.git") {
			dir := filepath.Join(root, filepath.FromSlash(strings.TrimSuffix(p, "=.git")))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: x"), 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(p)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func names(r discover.Result) []string {
	var out []string
	for _, p := range r.Projects {
		out = append(out, p.Name)
	}
	return out
}

func skipped(r discover.Result) []string {
	var out []string
	for _, s := range r.Skipped {
		out = append(out, s.Path)
	}
	return out
}

func find(t *testing.T, opts discover.Options) discover.Result {
	t.Helper()
	r, err := discover.Find(opts)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}
	return r
}

func TestFind_byGit(t *testing.T) {
	tests := []struct {
		name        string
		paths       []string
		maxDepth    int
		wantNames   []string
		wantSkipped []string
	}{
		{name: "repositories one level down", paths: []string{"a/.git", "b/.git"}, maxDepth: 2, wantNames: []string{"a", "b"}},
		{name: "worktree .git file counts", paths: []string{"a=.git"}, maxDepth: 2, wantNames: []string{"a"}},
		{name: "repository within depth", paths: []string{"x/y/z/.git"}, maxDepth: 2, wantNames: []string{"x/y/z"}},
		{name: "repository deeper than max_depth", paths: []string{"x/y/z/repo/.git"}, maxDepth: 2, wantSkipped: []string{"x"}},
		{name: "nested repository not reported", paths: []string{"a/.git", "a/vendor/lib/.git"}, maxDepth: 2, wantNames: []string{"a"}},
		{name: "siblings are still searched", paths: []string{"c/p2/.git", "c/p3/.git", "c/notes"}, maxDepth: 2, wantNames: []string{"c/p2", "c/p3"}},
		{name: "hidden folders are not entered", paths: []string{".cache/r/.git", "a/.git"}, maxDepth: 2, wantNames: []string{"a"}},
		{name: "depth zero only checks children", paths: []string{"a/.git", "b/c/.git"}, maxDepth: 0, wantNames: []string{"a"}, wantSkipped: []string{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := tree(t, tt.paths...)
			r := find(t, discover.Options{Root: root, MaxDepth: tt.maxDepth})
			if got := names(r); !reflect.DeepEqual(got, tt.wantNames) {
				t.Errorf("projects = %q, want %q", got, tt.wantNames)
			}
			if got := skipped(r); !reflect.DeepEqual(got, tt.wantSkipped) {
				t.Errorf("skipped = %q, want %q", got, tt.wantSkipped)
			}
		})
	}
}

func TestFind_bySubpath(t *testing.T) {
	root := tree(t, "project1/main/.git", "project1/feature-x/.git", "clientA/project2/main=.git", "clientA/p3/main/.git", "notes/main", "drafts/old")
	r := find(t, discover.Options{Root: root, RootSubpath: "main", MaxDepth: 2})

	want := []discover.Project{
		{Name: "clientA/p3", Path: filepath.Join(root, "clientA", "p3", "main"), HasGit: true},
		{Name: "clientA/project2", Path: filepath.Join(root, "clientA", "project2", "main"), HasGit: true},
		{Name: "notes", Path: filepath.Join(root, "notes", "main"), HasGit: false},
		{Name: "project1", Path: filepath.Join(root, "project1", "main"), HasGit: true},
	}
	if !reflect.DeepEqual(r.Projects, want) {
		t.Errorf("projects = %+v\nwant %+v", r.Projects, want)
	}
	if len(r.Skipped) != 1 || r.Skipped[0].Path != "drafts" {
		t.Fatalf("skipped = %+v, want drafts", r.Skipped)
	}
	if reason := r.Skipped[0].Reason; !strings.Contains(reason, `"main"`) || !strings.Contains(reason, "2") {
		t.Errorf("reason = %q, want it to name main and the depth", reason)
	}
}

func TestFind_gitSkipReason(t *testing.T) {
	r := find(t, discover.Options{Root: tree(t, "notes/drafts"), MaxDepth: 2})
	if len(r.Skipped) != 1 || !strings.Contains(r.Skipped[0].Reason, "2") {
		t.Errorf("skipped = %+v, want one entry naming the depth", r.Skipped)
	}
}

func TestFind_ignore(t *testing.T) {
	root := tree(t, "archive/old/.git", "a/.git")
	r := find(t, discover.Options{Root: root, MaxDepth: 2, Ignore: ignore.New([]string{filepath.ToSlash(filepath.Join(root, "archive")) + "/"})})
	if got := names(r); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("projects = %q, want [a]", got)
	}
	if len(r.Skipped) != 0 {
		t.Errorf("skipped = %+v, want none (ignored folders are not skipped)", r.Skipped)
	}
}

func TestFind_ignoreBelowChild(t *testing.T) {
	root := tree(t, "c/old/.git", "c/new/.git")
	r := find(t, discover.Options{Root: root, MaxDepth: 2, Ignore: ignore.New([]string{filepath.ToSlash(filepath.Join(root, "c", "old"))})})
	if got := names(r); !reflect.DeepEqual(got, []string{"c/new"}) {
		t.Errorf("projects = %q, want [c/new]", got)
	}
}

func TestFind_symlinksNotFollowed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need extra privileges on Windows")
	}
	elsewhere := tree(t, "repo/.git")
	root := tree(t, "a/.git")
	if err := os.Symlink(filepath.Join(elsewhere, "repo"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	r := find(t, discover.Options{Root: root, MaxDepth: 2})
	if got := names(r); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("projects = %q, want [a]", got)
	}
	if len(r.Skipped) != 0 {
		t.Errorf("skipped = %+v, want none", r.Skipped)
	}
}

func TestFind_rootIsAProject(t *testing.T) {
	tests := []struct {
		name     string
		paths    []string
		sub      string
		subpath  string
		wantName string
	}{
		{name: "root has .git", paths: []string{"api/.git", "api/x/.git"}, sub: "api", wantName: "api"},
		{name: "root is the subpath folder", paths: []string{"project1/main/.git"}, sub: "project1/main", subpath: "main", wantName: "project1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := tree(t, tt.paths...)
			root := filepath.Join(base, filepath.FromSlash(tt.sub))
			r := find(t, discover.Options{Root: root, RootSubpath: tt.subpath, MaxDepth: 2})
			if len(r.Projects) != 1 || r.Projects[0].Name != tt.wantName || r.Projects[0].Path != root {
				t.Errorf("projects = %+v, want only %s at %s", r.Projects, tt.wantName, root)
			}
		})
	}
}

func TestFind_childNamedLikeSubpath(t *testing.T) {
	root := tree(t, "main/.git")
	r := find(t, discover.Options{Root: root, RootSubpath: "main", MaxDepth: 2})
	if got := names(r); !reflect.DeepEqual(got, []string{"main"}) {
		t.Errorf("projects = %q, want [main]", got)
	}
}

func TestFind_rootErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "nope")
	for _, root := range []string{missing, file} {
		_, err := discover.Find(discover.Options{Root: root})
		if err == nil || !strings.Contains(err.Error(), root) {
			t.Errorf("Find(%q) error = %v, want one naming the root", root, err)
		}
	}
}
