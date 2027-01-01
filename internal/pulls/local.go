package pulls

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/gitx"
)

// Local is a branch that CommitLocal made, and the worktree it is checked out
// in, if any.
type Local struct {
	Branch, Worktree string
}

// CommitLocal commits c's files on a new branch of the local copy, instead of
// opening a pull request. It adds a worktree for it when the instance is in a
// folder called rootSubpath.
func CommitLocal(ctx context.Context, git *gitx.Runner, now time.Time, rootSubpath string, c Change) (Local, error) {
	worktrees := rootSubpath != "" && filepath.Base(c.Dir) == rootSubpath
	var l Local
	for n := 1; ; n++ {
		if n > 1000 {
			return Local{}, fmt.Errorf("no free branch name that starts with %s", c.Branch)
		}
		l.Branch = BranchName(c.Branch, now, n)
		if worktrees {
			l.Worktree = filepath.Join(filepath.Dir(c.Dir), strings.ReplaceAll(l.Branch, "/", "-"))
			if _, err := os.Stat(l.Worktree); err == nil {
				continue
			}
		}
		if _, err := git.Run(ctx, c.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+l.Branch); err != nil {
			break // no such branch
		}
	}
	return l, gitx.NewWriter(git).CommitBranch(ctx, c.Dir, c.Head, c.Files, c.Title, l.Branch, l.Worktree)
}
