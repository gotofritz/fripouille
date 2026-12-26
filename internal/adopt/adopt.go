// Package adopt makes a repository's committed unit, such as a shared make
// include, the next canonical version of it, in the store.
package adopt

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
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
	// component holding Cwd. Only "." or "" suit a strand whose units
	// belong to the whole repository.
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
	h, err := opts.Store.Hub()
	if err != nil {
		return Result{}, err
	}
	in, err := scan.Locate(ctx, opts.Cwd, opts.Config, opts.Git, h)
	if err != nil {
		return Result{}, err
	}
	dir, name := in.Dir, in.Name
	var comp string
	files := in.Files
	if strand.RepositoryWide(opts.Strand) {
		if comp = "."; opts.Component != "" && path.Clean(filepath.ToSlash(opts.Component)) != comp {
			return Result{}, fmt.Errorf("%s belongs to the whole repository: leave --component out", strand.UnitKey(opts.Strand, opts.Name))
		}
	} else {
		if comp, err = in.Component(opts.Component, opts.Cwd); err != nil {
			return Result{}, err
		}
		files = in.Owned(comp)
	}
	res := Result{Instance: name, Component: comp, Unit: strand.UnitKey(opts.Strand, opts.Name)}
	u, err := findUnit(opts.Strand, opts.Name, comp, name, files)
	if err != nil {
		return Result{}, err
	}
	content, err := committed(ctx, opts.Git, dir, comp, u)
	if err != nil {
		return Result{}, err
	}
	key, file := res.Unit, path.Join(comp, u.Main)

	fp := fingerprint.OfFiles(content)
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
		stored := make(map[string][]byte, len(content))
		for p, data := range content {
			stored[path.Join(store.VersionPath(key, res.Version), p)] = data
		}
		if err := opts.Store.Commit(ctx, msg, h, stored); err != nil {
			return Result{}, err
		}
	}
	mode := synced.Mode
	if err := instance.SetSynced(dir, comp, key, instance.Synced{Version: res.Version, Path: file, Mode: mode}); err != nil {
		return Result{}, err
	}
	return res, nil
}

// findUnit finds the unit called name among files, relative to comp.
func findUnit(s strand.Strand, name, comp, inst string, files []string) (strand.Unit, error) {
	uz, ok := s.(strand.Unitizer)
	if !ok {
		return strand.Unit{}, fmt.Errorf("the %s strand has no units to adopt", s.Name())
	}
	languages := stack.Languages()
	if !slices.Contains(uz.UnitNames(languages), name) {
		return strand.Unit{}, errors.New(uz.NotUnit(name, languages))
	}
	for _, u := range uz.Units(files, languages) {
		if u.Name == name {
			return u, nil
		}
	}
	return strand.Unit{}, fmt.Errorf("component %s of %s has no %s", comp, inst, uz.Main(name))
}

// committed returns the unit's files as committed at HEAD, keyed as in a
// version. It fails when the working tree differs from HEAD in any of
// them, or in a file the unit gained or lost.
func committed(ctx context.Context, git *gitx.Runner, dir, comp string, u strand.Unit) (map[string][]byte, error) {
	for _, f := range append(slices.Clone(u.Files), u.Scope...) {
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
