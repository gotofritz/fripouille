// Package survey ties config, discovery and git together into a report.
package survey

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/discover"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/ignore"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/stack"
)

// Options configures a survey.
type Options struct {
	// Root is the survey root; a relative path is resolved against the
	// working directory.
	Root   string
	Config config.Config
	Git    *gitx.Runner
	// Now gives the survey time; time.Now when nil.
	Now func() time.Time
}

// Result is the report plus warnings for standard error.
type Result struct {
	Report   report.Report
	Warnings []string
}

// Run surveys opts.Root. It only reads: nothing under the root is written
// or executed, and git is used only for read-only queries.
func Run(ctx context.Context, opts Options) (Result, error) {
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return Result{}, fmt.Errorf("survey root %s: %w", opts.Root, err)
	}
	ignored := ignore.New(opts.Config.Ignore)
	found, err := discover.Find(discover.Options{
		Root:        root,
		RootSubpath: opts.Config.RootSubpath,
		MaxDepth:    opts.Config.MaxDepth,
		Ignore:      ignored,
	})
	if err != nil {
		return Result{}, err
	}

	now := time.Now
	if opts.Now != nil {
		now = opts.Now
	}
	res := Result{Report: report.Report{
		SurveyedAt: now().UTC().Format(time.RFC3339),
		Root:       root,
		ByProject:  map[string]report.Project{},
	}}
	for _, s := range found.Skipped {
		res.Report.Skipped = append(res.Report.Skipped, report.Skipped{Path: s.Path, Reason: s.Reason})
	}

	gitOK := opts.Git.Available()
	lister := fileLister{maxDepth: opts.Config.MaxDepth, ignore: ignored}
	if gitOK {
		lister.git = opts.Git
	} else {
		res.Warnings = append(res.Warnings, "git not found on PATH: git facts are left empty")
	}
	for _, p := range found.Projects {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		entry := report.Project{Path: p.Path}
		rel, _ := filepath.Rel(root, p.Path)
		rel = filepath.ToSlash(rel)
		switch {
		case !p.HasGit:
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s has no .git: surveyed without git facts", rel))
		case gitOK:
			f := opts.Git.Facts(ctx, p.Path)
			entry.GitHub, entry.Branch, entry.Head = f.GitHub, f.Branch, f.Head
		}
		files, warnings := lister.files(ctx, p, rel)
		res.Warnings = append(res.Warnings, warnings...)
		inst, warnings := instance.Load(p.Path)
		for _, w := range warnings {
			res.Warnings = append(res.Warnings, p.Name+": "+w)
		}
		comps, warnings := components(stack.Find(files, stack.Options{MaxDepth: opts.Config.MaxDepth}), inst, p.Name)
		res.Warnings = append(res.Warnings, warnings...)
		entry.Components = comps
		res.Report.ByProject[p.Name] = entry
	}
	return res, nil
}
