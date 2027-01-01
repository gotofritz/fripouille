package pulls_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/pulls"
)

func TestCommitLocal(t *testing.T) {
	dir, _ := clone(t)
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	commit := func(dir, subpath string) pulls.Local {
		t.Helper()
		l, err := pulls.CommitLocal(context.Background(), gitx.NewRunner(), now, subpath, pulls.Change{
			Start: pulls.Start{Head: git(t, dir, "rev-parse", "HEAD")}, Dir: dir, Branch: "frip/update-", Title: "chore: x",
			Files: map[string][]byte{"new": []byte("1\n")},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := git(t, dir, "show", l.Branch+":new"); got != "1" {
			t.Errorf("%s has %q", l.Branch, got)
		}
		return l
	}
	if l := commit(dir, ""); l != (pulls.Local{Branch: "frip/update-2026-12-25-1"}) {
		t.Errorf("first = %+v", l)
	}

	// With the worktree layout it also keeps off a folder that is there.
	main := filepath.Join(t.TempDir(), "main")
	git(t, dir, "worktree", "add", "-q", "-b", "other", main)
	taken := filepath.Join(filepath.Dir(main), "frip-update-2026-12-25-2")
	if err := os.Mkdir(taken, 0o750); err != nil {
		t.Fatal(err)
	}
	want := pulls.Local{Branch: "frip/update-2026-12-25-3", Worktree: filepath.Join(filepath.Dir(main), "frip-update-2026-12-25-3")}
	if l := commit(main, "main"); l != want {
		t.Errorf("worktree = %+v, want %+v", l, want)
	}
	if data, err := os.ReadFile(filepath.Join(want.Worktree, "new")); err != nil || len(data) == 0 {
		t.Errorf("the worktree has %q, %v", data, err)
	}
}
