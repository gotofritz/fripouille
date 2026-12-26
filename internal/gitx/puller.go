package gitx

import (
	"context"
	"errors"
	"os/exec"
	"strings"
)

// ErrDiverged is that a branch has commits that origin's does not.
var ErrDiverged = errors.New("it has commits that GitHub does not")

// Puller brings a checkout up to date with origin: the one thing in frip that
// changes a user's checked out files. It only fast-forwards, with hooks off.
type Puller struct {
	w *Writer
}

// NewPuller returns a Puller using r's git and safety flags.
func NewPuller(r *Runner) *Puller { return &Puller{w: NewWriter(r)} }

// Pull fetches branch, which has to be the one checked out, and
// fast-forwards to it. As with git pull, a new file replaces an ignored one
// of the same name, and an untracked one that is in the way stops it.
func (p *Puller) Pull(ctx context.Context, dir, branch string) error {
	latest, err := p.w.Fetch(ctx, dir, branch)
	if err != nil {
		return oneLine(err)
	}
	_, err = p.w.r.Run(ctx, dir, "merge-base", "--is-ancestor", "HEAD", latest)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return ErrDiverged
	}
	if err != nil {
		return err
	}
	// Stopping git half way would leave some files changed, so it gets as
	// long as a fetch.
	_, err = p.w.runFor(ctx, remoteTimeout, dir, nil, nil, "merge", "-q", "--ff-only", latest)
	return oneLine(err)
}

// oneLine is err with git's own lines joined.
func oneLine(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(strings.Join(strings.Fields(err.Error()), " "))
}
