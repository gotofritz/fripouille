package gitx

import (
	"context"
	"strings"
	"time"
)

// remoteTimeout bounds each git call that talks to origin.
const remoteTimeout = 2 * time.Minute

// Fetch downloads branch from origin and returns its newest commit. It moves
// only origin's remote-tracking branch, never a branch of the user's.
func (w *Writer) Fetch(ctx context.Context, dir, branch string) (string, error) {
	tracking := "refs/remotes/origin/" + branch
	if _, err := w.runFor(ctx, remoteTimeout, dir, nil, nil,
		"fetch", "-q", "--no-tags", "--recurse-submodules=no", "origin", "+refs/heads/"+branch+":"+tracking); err != nil {
		return "", err
	}
	out, err := w.r.Run(ctx, dir, "rev-parse", "--verify", tracking)
	return strings.TrimSpace(out), err
}

// RemoteBranches lists origin's branches whose names start with prefix.
func (w *Writer) RemoteBranches(ctx context.Context, dir, prefix string) ([]string, error) {
	out, err := w.runFor(ctx, remoteTimeout, dir, nil, nil, "ls-remote", "--heads", "origin", "refs/heads/"+prefix+"*")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if _, ref, ok := strings.Cut(line, "\t"); ok {
			names = append(names, strings.TrimPrefix(ref, "refs/heads/"))
		}
	}
	return names, nil
}

// PushNew pushes commit to origin as a new branch, and makes no local one.
// It is refused when origin already has the branch.
func (w *Writer) PushNew(ctx context.Context, dir, commit, branch string) error {
	ref := "refs/heads/" + branch
	_, err := w.runFor(ctx, remoteTimeout, dir, nil, nil,
		"push", "-q", "--no-follow-tags", "--recurse-submodules=no", "--force-with-lease="+ref+":", "origin", commit+":"+ref)
	return err
}
