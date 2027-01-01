// Package forget takes a repository out of frip: out of the hub, and its
// instance file out of the repository. Everything else there stays.
package forget

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

// Options say which repository to forget, and how.
type Options struct {
	Cwd string
	// Name is the instance's; "" is the one that holds Cwd.
	Name  string
	Git   *gitx.Runner
	Store *store.Store
	// Pulls is where to open the pull request; nil deletes the file here.
	Pulls *pulls.Options
}

// Plan is what Apply does.
type Plan struct {
	Name, Dir string
	// Gone says that the folder does not exist.
	Gone bool
	// File is the instance file to delete in the folder, if any.
	File string
	// Repo is the GitHub repository that gets the pull request, if any.
	Repo string
	// Waits is the pull request the instance waited for, if any.
	Waits string

	start pulls.Start
}

// Result is what Apply did besides the hub.
type Result struct {
	Deleted bool
	Pull    pulls.Pull
}

// Make plans and changes nothing.
func Make(ctx context.Context, opts Options) (Plan, error) {
	if err := opts.Store.CheckClean(ctx); err != nil {
		return Plan{}, err
	}
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	p, err := locate(h, opts)
	if err != nil {
		return Plan{}, err
	}
	p.Waits = h.PullOf(p.Dir)
	switch _, err := os.Stat(p.Dir); {
	case errors.Is(err, os.ErrNotExist):
		p.Gone = true
		return p, nil
	case err != nil:
		return Plan{}, err
	}
	if opts.Pulls != nil {
		err = p.onGitHub(ctx, opts)
	} else {
		err = p.inFolder(ctx, opts.Git)
	}
	if err != nil {
		return Plan{}, fmt.Errorf("%s: %w", p.Name, err)
	}
	return p, nil
}

// locate finds the instance by its name, or the folder that holds opts.Cwd
// and is an instance or has the file of one.
func locate(h hub.Hub, opts Options) (Plan, error) {
	if opts.Name != "" {
		if in, ok := h.Instances[opts.Name]; ok {
			return Plan{Name: opts.Name, Dir: in.Path}, nil
		}
		return Plan{}, fmt.Errorf("frip knows no repository %q; it knows: %s", opts.Name, known(h))
	}
	for dir := filepath.Clean(opts.Cwd); ; dir = filepath.Dir(dir) {
		for name, in := range h.Instances {
			if filepath.Clean(in.Path) == dir {
				return Plan{Name: name, Dir: in.Path}, nil
			}
		}
		if _, err := os.Stat(filepath.Join(dir, instance.FileName)); err == nil {
			return Plan{Name: filepath.Base(dir), Dir: dir}, nil
		}
		if dir == filepath.Dir(dir) {
			return Plan{}, fmt.Errorf("%s is in no repository that frip knows: name one, as in \"frip forget <name>\"; it knows: %s", opts.Cwd, known(h))
		}
	}
}

func known(h hub.Hub) string {
	if len(h.Instances) == 0 {
		return "none"
	}
	names := make([]string, 0, len(h.Instances))
	for name := range h.Instances {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// inFolder plans to delete the file, which git must be able to bring back.
func (p *Plan) inFolder(ctx context.Context, git *gitx.Runner) error {
	file := filepath.Join(p.Dir, instance.FileName)
	switch _, err := os.Lstat(file); {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return err
	}
	if _, err := git.Committed(ctx, p.Dir, instance.FileName); err != nil {
		return fmt.Errorf("git does not have %s, so deleting it would lose it: commit it, or delete it yourself, and try again", file)
	}
	clean, err := git.PathClean(ctx, p.Dir, instance.FileName)
	if err != nil {
		return err
	}
	if !clean {
		return fmt.Errorf("%s has changes that are not committed: commit or discard them first", file)
	}
	p.File = file
	return nil
}

// onGitHub plans the pull request, if the default branch has the file.
func (p *Plan) onGitHub(ctx context.Context, opts Options) error {
	if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
		return err
	}
	start, err := pulls.Find(ctx, *opts.Pulls, p.Dir)
	if errors.Is(err, pulls.ErrNoOrigin) {
		return fmt.Errorf("%w, so there is nowhere to open a pull request: run it without --pr", err)
	}
	if err != nil {
		return err
	}
	if start.Open != "" {
		return fmt.Errorf("frip has a pull request open there, %s: merge it or close it first", start.Open)
	}
	files, err := opts.Git.FilesAt(ctx, p.Dir, start.Head, instance.FileName)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		p.Repo, p.start = start.Repo, start
	}
	return nil
}

// Apply carries p out. With a pull request the hub comes last, as GitHub can
// refuse; in the folder it comes first, as deleting the file again is easy.
func Apply(ctx context.Context, opts Options, p Plan) (Result, error) {
	var r Result
	if p.Repo != "" {
		pull, err := pulls.Open(ctx, *opts.Pulls, pulls.Change{
			Start: p.start, Name: p.Name, Dir: p.Dir,
			Files:  map[string][]byte{instance.FileName: nil},
			Branch: pulls.ForgetPrefix,
			Title:  "chore: stop managing this repository with frip",
			Body: "This deletes `" + instance.FileName + "`, so frip no longer manages this repository.\n\n" +
				"The files that frip copied here stay, and are this repository's own from now on.\n",
		})
		if err != nil {
			return r, fmt.Errorf("%s: %w\nfrip still knows it: to forget it without a pull request, run \"frip forget %s\" without --pr", p.Name, err, p.Name)
		}
		r.Pull = pull
	}
	h, err := opts.Store.Hub()
	if err != nil {
		return r, err
	}
	if p.Gone {
		h.Forget(p.Dir)
	} else {
		h.Ignore(p.Dir)
	}
	if err := opts.Store.Commit(ctx, "forget "+p.Name, h, nil); err != nil {
		return r, err
	}
	if p.File != "" {
		if err := os.Remove(p.File); err != nil {
			return r, fmt.Errorf("frip has forgotten %s, but its file is still there, so delete it yourself: %w", p.Name, err)
		}
		r.Deleted = true
	}
	return r, nil
}
