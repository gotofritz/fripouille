// Package adopt makes a repository's committed unit, such as a shared make
// include, the next canonical version of it, in the store.
package adopt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// ErrUncommitted means a file of the unit has uncommitted changes, was
// deleted, or was never committed.
var ErrUncommitted = errors.New("uncommitted")

// Options configures Run.
type Options struct {
	// Cwd is the working folder; it must be inside an instance.
	Cwd string
	// Component is the component's path in the instance; "" means the
	// component holding Cwd.
	Component string
	// Strand holds the unit; it must be a Unitizer.
	Strand strand.Strand
	// Name is the unit's name: for make, a shared include's.
	Name   string
	Config config.Config
	Git    *gitx.Runner
	Store  *store.Store
}

// Result says what was adopted.
type Result struct {
	Instance  string
	Component string
	Unit      string
	Version   int
	// Created is false when the unit already matched the latest version.
	Created bool
}

// Run adopts opts.Name. It writes the store (one commit) and then the
// instance's .fripouille.yml, which it leaves uncommitted.
func Run(ctx context.Context, opts Options) (Result, error) {
	dir, err := findInstance(opts.Cwd)
	if err != nil {
		return Result{}, err
	}
	h, err := opts.Store.Hub()
	if err != nil {
		return Result{}, err
	}
	sc, err := scan.Run(ctx, scan.Options{Root: dir, Config: opts.Config, Git: opts.Git, Ignored: h.Ignored})
	if err != nil {
		return Result{}, err
	}
	name, project, ok := only(sc.Report)
	if !ok {
		return Result{}, fmt.Errorf("%s is not a repository frip can read", dir)
	}
	name = instanceName(h, dir, name)
	comp, err := pickComponent(opts.Component, opts.Cwd, dir, project.Components)
	if err != nil {
		return Result{}, err
	}
	res := Result{Instance: name, Component: comp, Unit: strand.UnitKey(opts.Strand, opts.Name)}
	u, err := findUnit(opts.Strand, opts.Name, comp, name, owned(sc.Files[name], comp, project.Components))
	if err != nil {
		return Result{}, err
	}
	files, err := committed(ctx, opts.Git, dir, comp, u)
	if err != nil {
		return Result{}, err
	}
	key, file := res.Unit, path.Join(comp, u.Main)

	fp := fingerprint.OfFiles(files)
	unit := h.Units[key]
	latest := unit.Latest()
	inst, _ := instance.Load(dir)
	synced, hasSynced := inst.Synced[comp][key]
	switch {
	case latest > 0 && unit.Versions[latest].Fingerprint == fp:
		res.Version = latest
	case latest > 0 && (!hasSynced || synced.Version != latest):
		return Result{}, fmt.Errorf("%s is at version %d in the hub: update %s/%s to version %d first", key, latest, name, comp, latest)
	default:
		head, err := opts.Git.Head(ctx, dir)
		if err != nil {
			return Result{}, err
		}
		res.Version, res.Created = latest+1, true
		if unit.Versions == nil {
			unit.Versions = map[int]hub.Version{}
		}
		unit.Versions[res.Version] = hub.Version{From: name, Commit: head, Path: file, Fingerprint: fp}
		if h.Units == nil {
			h.Units = map[string]hub.Unit{}
		}
		h.Units[key] = unit
		msg := fmt.Sprintf("adopt %s v%d from %s", key, res.Version, name)
		content := make(map[string][]byte, len(files))
		for p, data := range files {
			content[path.Join(store.VersionPath(key, res.Version), p)] = data
		}
		if err := opts.Store.Commit(ctx, msg, h, content); err != nil {
			return Result{}, err
		}
	}
	mode := synced.Mode
	if err := instance.SetSynced(dir, comp, key, instance.Synced{Version: res.Version, Path: file, Mode: mode}); err != nil {
		return Result{}, err
	}
	return res, nil
}

// findInstance walks up from cwd to the folder holding .fripouille.yml.
func findInstance(cwd string) (string, error) {
	for dir := filepath.Clean(cwd); ; {
		if _, err := os.Stat(filepath.Join(dir, instance.FileName)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s is not inside an instance (a repository with %s): run frip discover to register it", cwd, instance.FileName)
		}
		dir = parent
	}
}

func only(r report.Report) (string, report.Project, bool) {
	for name, p := range r.ByProject {
		return name, p, len(r.ByProject) == 1
	}
	return "", report.Project{}, false
}

// instanceName is the hub's name for dir, else the scan's.
func instanceName(h hub.Hub, dir, fallback string) string {
	for name, in := range h.Instances {
		if filepath.Clean(in.Path) == dir {
			return name
		}
	}
	return fallback
}

// pickComponent is the named component, else the nearest one holding cwd,
// else ".".
func pickComponent(named, cwd, dir string, comps map[string]report.Component) (string, error) {
	if named != "" {
		clean := path.Clean(filepath.ToSlash(named))
		if _, ok := comps[clean]; !ok && clean != "." {
			return "", fmt.Errorf("%s is not a component of %s", named, dir)
		}
		return clean, nil
	}
	rel, err := filepath.Rel(dir, cwd)
	if err != nil {
		return ".", nil //nolint:nilerr // cwd is inside dir, found by walking up from it
	}
	for p := filepath.ToSlash(rel); p != "."; p = path.Dir(p) {
		if _, ok := comps[p]; ok {
			return p, nil
		}
	}
	return ".", nil
}

// owned lists comp's files, relative to it.
func owned(files []string, comp string, comps map[string]report.Component) []string {
	var out []string
	for _, f := range files {
		if owner(f, comps) == comp {
			out = append(out, strings.TrimPrefix(f, comp+"/"))
		}
	}
	return out
}

// findUnit finds the unit called name among a component's files.
func findUnit(s strand.Strand, name, comp, inst string, files []string) (strand.Unit, error) {
	uz, ok := s.(strand.Unitizer)
	if !ok {
		return strand.Unit{}, fmt.Errorf("the %s strand has no units to adopt", s.Name())
	}
	languages := stack.Languages()
	if !slices.Contains(uz.UnitNames(languages), name) {
		return strand.Unit{}, fmt.Errorf("%s is not a shared include: they are named common or after a language (%s)", name, strings.Join(languages, ", "))
	}
	for _, u := range uz.Units(files, languages) {
		if u.Name == name {
			return u, nil
		}
	}
	return strand.Unit{}, fmt.Errorf("component %s of %s has no mk/%s.mk", comp, inst, name)
}

// committed returns the unit's files as committed at HEAD, keyed as in a
// version. It fails when the working tree differs from HEAD in any of
// them, or in the helper files' folder.
func committed(ctx context.Context, git *gitx.Runner, dir, comp string, u strand.Unit) (map[string][]byte, error) {
	helpers := strings.TrimSuffix(u.Main, path.Ext(u.Main))
	for _, f := range append(slices.Clone(u.Files), helpers) {
		f = path.Join(comp, f)
		clean, err := git.PathClean(ctx, dir, f)
		if err != nil {
			return nil, err
		}
		if !clean {
			return nil, fmt.Errorf("%s has changes that are not committed: commit it first: %w", f, ErrUncommitted)
		}
	}
	files := make(map[string][]byte, len(u.Files))
	for _, f := range u.Files {
		content, err := git.Committed(ctx, dir, path.Join(comp, f))
		if err != nil {
			return nil, err
		}
		files[u.Rel(f)] = content
	}
	return files, nil
}

// owner returns the nearest component folder above f, "." when none.
func owner(f string, comps map[string]report.Component) string {
	for d := path.Dir(f); d != "."; d = path.Dir(d) {
		if _, ok := comps[d]; ok {
			return d
		}
	}
	return "."
}
