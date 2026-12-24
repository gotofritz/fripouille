// Package adopt makes a repository's committed required target the next
// canonical version of its unit, in the store.
package adopt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// ErrUncommitted means the file holding the target has uncommitted
// changes or was never committed.
var ErrUncommitted = errors.New("uncommitted")

// Options configures Run.
type Options struct {
	// Cwd is the working folder; it must be inside an instance.
	Cwd string
	// Component is the component's path in the instance; "" means the
	// component holding Cwd.
	Component string
	// Strand holds the item; it must have required items (a Requirer)
	// made of parts (an Itemizer).
	Strand strand.Strand
	// Target is the item to adopt: for make, a target.
	Target string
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
	// Created is false when the target already matched the latest version.
	Created bool
}

// Run adopts opts.Target. It writes the store (one commit) and then the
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
	info := project.Components[comp]
	res := Result{Instance: name, Component: comp}

	mk := opts.Strand
	if _, ok := mk.(strand.Itemizer); !ok {
		return Result{}, fmt.Errorf("the %s strand has no units to adopt", mk.Name())
	}
	if _, ok := mk.(strand.Requirer); !ok {
		return Result{}, fmt.Errorf("the %s strand has no units to adopt", mk.Name())
	}
	file, text, err := committedTarget(ctx, opts.Git, dir, comp, sc.Files[name], project.Components, mk, opts.Target)
	if err != nil {
		return Result{}, err
	}
	key, ok := strand.UnitKey(mk, info.Languages, info.Function, opts.Target)
	if !ok {
		return Result{}, fmt.Errorf("%s is a local target of %s/%s: only required targets are units", opts.Target, name, comp)
	}
	res.Unit = key
	clean, err := opts.Git.PathClean(ctx, dir, file)
	if err != nil {
		return Result{}, err
	}
	if !clean {
		return Result{}, fmt.Errorf("%s has changes that are not committed: commit it first: %w", file, ErrUncommitted)
	}

	fp := fingerprint.Of(text)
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
		if err := opts.Store.Commit(ctx, msg, h, map[string][]byte{store.VersionPath(key, res.Version): text}); err != nil {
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

// committedTarget finds target in comp's make files as committed at HEAD,
// the first definition in path order. It returns the file and the text.
func committedTarget(ctx context.Context, git *gitx.Runner, dir, comp string, files []string, comps map[string]report.Component, mk strand.Strand, target string) (string, []byte, error) {
	var mine []string
	for _, f := range files {
		if mk.Includes(f) && owner(f, comps) == comp {
			mine = append(mine, f)
		}
	}
	sort.Strings(mine)
	itemizer := mk.(strand.Itemizer)
	for _, f := range mine {
		content, err := git.Committed(ctx, dir, f)
		if err != nil {
			continue // never committed: its targets cannot be adopted
		}
		for _, it := range itemizer.Items(string(content)) {
			if it.Name == target {
				return f, it.Text, nil
			}
		}
	}
	return "", nil, fmt.Errorf("component %s has no committed target %s", comp, target)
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
