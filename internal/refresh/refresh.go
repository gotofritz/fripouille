// Package refresh brings the copies that are behind GitHub up to date, and
// leaves alone those where that could lose work or surprise. status says
// which are behind.
package refresh

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/status"
)

// Result is what became of a copy that was behind.
type Result struct {
	Name string
	// Left is why it was not pulled, nil when it was.
	Left error
}

// Run pulls the copies among insts that are behind, all at the same time,
// and returns what became of each by name.
func Run(ctx context.Context, git *gitx.Runner, insts map[string]status.Instance) []Result {
	var behind []string
	for name, in := range insts {
		if in.Copy != nil && in.Copy.State == status.CopyBehind {
			behind = append(behind, name)
		}
	}
	slices.Sort(behind)
	out := make([]Result, len(behind))
	var wg sync.WaitGroup
	for i, name := range behind {
		wg.Go(func() { out[i] = Result{Name: name, Left: pull(ctx, git, insts[name])} })
	}
	wg.Wait()
	return out
}

// pull returns why the copy is left alone, nil when it was pulled.
func pull(ctx context.Context, git *gitx.Runner, in status.Instance) error {
	switch in.Copy.Branch {
	case in.Copy.DefaultBranch:
	case "":
		return errors.New("no branch is checked out")
	default:
		return fmt.Errorf("%s is checked out", in.Copy.Branch)
	}
	// Untracked files are git's to judge: it stops when one is in the way.
	changed, err := git.TrackedChanges(ctx, in.Path)
	if err != nil {
		return err
	}
	if changed {
		return errors.New("it has unsaved changes")
	}
	return gitx.NewPuller(git).Pull(ctx, in.Path, in.Copy.DefaultBranch)
}
