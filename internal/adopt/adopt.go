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
	"strings"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// ErrUncommitted means a file of the unit has uncommitted changes, was
// deleted, or was never committed.
var ErrUncommitted = errors.New("uncommitted")

// Ref names a unit.
type Ref struct {
	// Strand holds the unit; it must be a Unitizer.
	Strand strand.Strand
	// Name is the unit's name: for make, a shared include's.
	Name string
}

// Options configures Make and Apply.
type Options struct {
	// Cwd is the working folder; it must be inside an instance.
	Cwd string
	// Component is the component's path in the instance; "" means the
	// component holding Cwd. Only "." or "" suit a strand whose units
	// belong to the whole repository.
	Component string
	Units     []Ref
	Config    config.Config
	Git       *gitx.Runner
	Store     *store.Store
	// Pulls adopts from the default branch on GitHub, for Open, instead of
	// from the head commit, for Apply. Nil without a pull request.
	Pulls *pulls.Options
}

// Result says what becomes of one unit.
type Result struct {
	Instance  string
	Component string
	Unit      string
	Version   int
	// Created is false when the unit already matches the latest version.
	Created bool
}

// UnitPlan is one unit to adopt.
type UnitPlan struct {
	Result
	// Old and New are the files of the latest version and of this one, by
	// path in the repository. They are only set with Options.Pulls, and
	// Old only when Created is true and there is a version already.
	Old, New map[string][]byte
	synced   instance.Synced
}

// Plan is what Apply writes.
type Plan struct {
	Units []UnitPlan
	// Repo is the repository on GitHub, and Files what the pull request
	// changes, by path: empty when there is nothing to record. They are only
	// set with Options.Pulls.
	Repo  string
	Files map[string][]byte
	dir   string
	start pulls.Start
	// hub and stored are what the store gets.
	hub    hub.Hub
	stored map[string][]byte
}

// source is where the units come from.
type source struct {
	scan.Located
	// rev is the commit that has the content.
	rev  string
	inst instance.File
	// base is the branch, yml the content of inst, and local the files in the
	// folder. They are only set with Options.Pulls.
	base  string
	yml   []byte
	local []string
}

// Make checks every unit and plans its version. It writes nothing.
func Make(ctx context.Context, opts Options) (Plan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	in, err := scan.Locate(ctx, opts.Cwd, opts.Config, opts.Git, h)
	if err != nil {
		return Plan{}, err
	}
	src, p := source{Located: in, rev: "HEAD"}, Plan{}
	if opts.Pulls == nil {
		src.inst, _ = instance.Load(in.Dir)
	} else if src, p.start, err = onGitHub(ctx, opts, h, in); err != nil {
		return Plan{}, err
	}
	if h.Units == nil {
		h.Units = map[string]hub.Unit{}
	}
	p.Repo, p.dir, p.hub, p.stored = p.start.Repo, in.Dir, h, map[string][]byte{}
	seen := map[string]bool{}
	for _, ref := range opts.Units {
		key := strand.UnitKey(ref.Strand, ref.Name)
		if seen[key] {
			continue
		}
		seen[key] = true
		if strand.Computed(ref.Strand, ref.Name) {
			return Plan{}, fmt.Errorf("%s has no versions to adopt: frip works it out for each repository, and frip setup %s puts it there", key, ref.Strand.Name())
		}
		u, err := p.plan(ctx, opts, src, ref)
		if err != nil {
			return Plan{}, err
		}
		p.Units = append(p.Units, u)
	}
	if opts.Pulls != nil {
		err = p.record(src)
	}
	return p, err
}

// plan plans ref's version, and adds it to what the store gets.
func (p *Plan) plan(ctx context.Context, opts Options, src source, ref Ref) (UnitPlan, error) {
	key := strand.UnitKey(ref.Strand, ref.Name)
	comp := "."
	if strand.OfRepository(ref.Strand, ref.Name) {
		if opts.Component != "" && path.Clean(filepath.ToSlash(opts.Component)) != comp {
			return UnitPlan{}, fmt.Errorf("%s belongs to the whole repository: leave --component out", key)
		}
	} else {
		var err error
		if comp, err = src.Component(opts.Component, opts.Cwd); err != nil {
			return UnitPlan{}, err
		}
	}
	files := src.files(ref.Strand, comp, func(f string) string {
		data, err := opts.Git.FileAt(ctx, src.Dir, src.rev, path.Join(comp, f))
		if err != nil {
			return "" // not committed
		}
		return string(data)
	})
	u, err := findUnit(ref.Strand, ref.Name, comp, src.Name, files)
	if opts.Pulls != nil {
		if differs := src.sameHere(ctx, opts, ref, comp, u); differs != nil {
			err = differs // it says more than that the unit is missing there
		}
	} else if err == nil {
		err = checkCommitted(ctx, opts.Git, src.Dir, comp, u)
	}
	if err != nil {
		return UnitPlan{}, err
	}
	content, err := contentAt(ctx, opts.Git, src.Dir, src.rev, comp, u)
	if err != nil {
		return UnitPlan{}, err
	}

	out := UnitPlan{Result: Result{Instance: src.Name, Component: comp, Unit: key}}
	fp := fingerprint.OfFiles(content)
	unit := p.hub.Units[key]
	latest := unit.Latest()
	synced, hasSynced := src.inst.Synced[comp][key]
	main := path.Join(comp, u.Main)
	switch {
	case latest > 0 && unit.Versions[latest].Fingerprint == fp:
		out.Version = latest
	case latest > 0 && (!hasSynced || synced.Version != latest):
		return UnitPlan{}, fmt.Errorf("%s is at version %d in the hub: update %s/%s to version %d first", key, latest, src.Name, comp, latest)
	default:
		head, err := opts.Git.Run(ctx, src.Dir, "rev-parse", "--short", src.rev)
		if err != nil {
			return UnitPlan{}, err
		}
		out.Version, out.Created = latest+1, true
		if unit.Versions == nil {
			unit.Versions = map[int]hub.Version{}
		}
		unit.Versions[out.Version] = hub.Version{From: src.Name, Commit: strings.TrimSpace(head), Path: main, Fingerprint: fp}
		p.hub.Units[key] = unit
		for f, data := range content {
			p.stored[path.Join(store.VersionPath(key, out.Version), f)] = data
		}
	}
	if opts.Pulls != nil {
		out.New = inRepository(content, comp, u)
		if out.Created && latest > 0 {
			old, err := opts.Store.Verified(p.hub, key, latest)
			if err != nil {
				return UnitPlan{}, fmt.Errorf("%s: %w", key, err)
			}
			out.Old = inRepository(old, comp, u)
		}
	}
	out.synced = instance.Synced{Version: out.Version, Path: main, Mode: synced.Mode}
	return out, nil
}

// Apply writes the store (one commit) and then the instance's
// .fripouille.yml, which it leaves uncommitted.
func Apply(ctx context.Context, opts Options, p Plan) error {
	if err := save(ctx, opts, p); err != nil {
		return err
	}
	for _, u := range p.Units {
		if err := instance.SetSynced(p.dir, u.Component, u.Unit, u.synced); err != nil {
			return err
		}
	}
	return nil
}

// save commits the new versions, if any, to the store.
func save(ctx context.Context, opts Options, p Plan) error {
	var created []string
	for _, u := range p.Units {
		if u.Created {
			created = append(created, fmt.Sprintf("%s v%d", u.Unit, u.Version))
		}
	}
	if len(created) == 0 {
		return nil
	}
	msg := fmt.Sprintf("adopt %s from %s", strings.Join(created, ", "), p.Units[0].Instance)
	return opts.Store.Commit(ctx, msg, p.hub, p.stored)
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
	if b, ok := strand.BlockOf(s, name); ok {
		return strand.Unit{}, fmt.Errorf("%s has no block %s in %s", inst, strand.UnitKey(s, name), b.File)
	}
	return strand.Unit{}, fmt.Errorf("component %s of %s has no %s", comp, inst, uz.Main(name))
}

// files are those that s's units in comp are looked for in, relative to comp.
func (src source) files(s strand.Strand, comp string, read func(file string) string) []string {
	if strand.RepositoryWide(s) {
		return src.Files
	}
	return strand.Held(s, comp, src.Owned(comp), read)
}

// checkCommitted fails when the working tree differs from HEAD in any of the
// unit's files, or in a file the unit gained or lost.
func checkCommitted(ctx context.Context, git *gitx.Runner, dir, comp string, u strand.Unit) error {
	for _, f := range append(slices.Clone(u.Files), u.Scope...) {
		f = path.Join(comp, f)
		clean, err := git.PathClean(ctx, dir, f)
		if err != nil {
			return err
		}
		if !clean {
			return fmt.Errorf("%s has changes that are not committed: commit it first: %w", f, ErrUncommitted)
		}
	}
	return nil
}

// contentAt returns the unit's files as they are in the commit rev, keyed as
// in a version.
func contentAt(ctx context.Context, git *gitx.Runner, dir, rev, comp string, u strand.Unit) (map[string][]byte, error) {
	files := make(map[string][]byte, len(u.Files))
	for _, f := range u.Files {
		p := path.Join(comp, f)
		content, err := git.FileAt(ctx, dir, rev, p)
		if err != nil {
			return nil, err
		}
		if target, ok := gitx.LinkTarget(content); ok && gitx.LinkLeaves(p, target) {
			return nil, fmt.Errorf("%s is a link to %s, which another copy of the repository does not have: link to a file of the repository, by a relative path", p, target)
		}
		if files[u.Rel(f)], err = u.Of(content); err != nil {
			return nil, err
		}
	}
	return files, nil
}
