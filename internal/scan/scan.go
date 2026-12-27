// Package scan ties config, discovery, git and stack detection together
// into a report. It only reads.
package scan

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/discover"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/ignore"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// Options configures a scan.
type Options struct {
	// Root is the root to scan; a relative path is resolved against the
	// working directory.
	Root   string
	Config config.Config
	Git    *gitx.Runner
	// Ignored is the hub's ignored list: absolute or "~/" paths, with
	// gitignore-style wildcards. Matching folders are left out.
	Ignored []string
	// Now gives the scan time; time.Now when nil.
	Now func() time.Time
}

// Project statuses in the report.
const (
	StatusKnown   = "known"
	StatusNew     = "new"
	StatusCreated = "created"
	// StatusWaiting is for a project whose instance file is in a pull request
	// that is not in the folder yet. Run does not know about those.
	StatusWaiting = "waiting"
)

// Result is the report plus warnings for standard error.
type Result struct {
	Report   report.Report
	Warnings []string
	// Files lists, by project name, the files component search considered
	// and those in the top .github folder: slash-separated, relative to the
	// project.
	Files map[string][]string
	// HasGit says, by project name, whether git facts and dates can be read.
	HasGit map[string]bool
}

// Run scans opts.Root. It only reads: nothing under the root is written
// or executed, and git is used only for read-only queries.
func Run(ctx context.Context, opts Options) (Result, error) {
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return Result{}, fmt.Errorf("root %s: %w", opts.Root, err)
	}
	ignored, err := ignoredMatcher(opts.Ignored)
	if err != nil {
		return Result{}, err
	}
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
		DiscoveredAt: now().UTC().Format(time.RFC3339),
		Root:         root,
		ByProject:    map[string]report.Project{},
	}, Files: map[string][]string{}, HasGit: map[string]bool{}}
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
		if ignored.MatchAbs(p.Path, true) {
			continue
		}
		entry := report.Project{Path: p.Path, Status: StatusNew}
		rel, _ := filepath.Rel(root, p.Path)
		rel = filepath.ToSlash(rel)
		switch {
		case !p.HasGit:
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s has no .git: reported without git facts", rel))
		case gitOK:
			f := opts.Git.Facts(ctx, p.Path)
			entry.GitHub, entry.Branch, entry.Head = f.GitHub, f.Branch, f.Head
		}
		files, warnings := lister.files(ctx, p)
		res.Files[p.Name] = files
		res.HasGit[p.Name] = p.HasGit && gitOK
		res.Warnings = append(res.Warnings, warnings...)
		inst, warnings := instance.Load(p.Path)
		for _, w := range warnings {
			res.Warnings = append(res.Warnings, p.Name+": "+w)
		}
		res.Warnings = append(res.Warnings, notUnits(p.Name, inst)...)
		comps, warnings := components(stack.Find(outsideGithub(files), stack.Options{MaxDepth: opts.Config.MaxDepth}), inst, p.Name)
		res.Warnings = append(res.Warnings, warnings...)
		entry.Components = comps
		if inst.Exists {
			entry.Status = StatusKnown
		}
		res.Report.ByProject[p.Name] = entry
	}
	return res, nil
}

// notUnits warns about synced keys no strand has a unit for, such as the single
// targets that were units once, and about not_needed keys that are neither
// units nor required targets.
func notUnits(project string, inst instance.File) []string {
	var out []string
	for _, units := range inst.Synced {
		for key := range units {
			if !strand.IsUnitKey(key, stack.Languages()) {
				out = append(out, fmt.Sprintf("%s: %s: synced: %s is not a unit", project, instance.FileName, key))
			}
		}
	}
	for _, keys := range inst.NotNeeded {
		for _, key := range keys {
			if !strand.IsUnitKey(key, stack.Languages()) && !strand.IsRequiredKey(key) {
				out = append(out, fmt.Sprintf("%s: %s: not_needed: %s is neither a unit nor a required target", project, instance.FileName, key))
			}
		}
	}
	sort.Strings(out)
	return out
}

// ignoredMatcher turns the hub's ignored entries into a matcher of absolute
// paths, expanding a leading "~/" to the home folder.
// IgnoredBy returns the first entry of the hub's ignored list that matches
// the absolute folder path or a folder above it, or "".
func IgnoredBy(entries []string, path string) (string, error) {
	for _, e := range entries {
		m, err := ignoredMatcher([]string{e})
		if err != nil {
			return "", err
		}
		if m.MatchAbs(filepath.ToSlash(path), true) {
			return e, nil
		}
	}
	return "", nil
}

func ignoredMatcher(entries []string) (*ignore.Matcher, error) {
	patterns := make([]string, 0, len(entries))
	for _, e := range entries {
		if e == "~" || strings.HasPrefix(e, "~/") {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("ignored entry %s: %w", e, err)
			}
			e = filepath.Join(home, strings.TrimPrefix(e, "~"))
		}
		p := filepath.ToSlash(e)
		if !strings.HasPrefix(p, "/") {
			p = "/" + p // anchor Windows paths ("C:/...") at the start too
		}
		patterns = append(patterns, p)
	}
	return ignore.New(patterns), nil
}
