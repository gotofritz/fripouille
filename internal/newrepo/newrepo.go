// Package newrepo makes a new repository: the manifest of its language and the
// units it should have, in one commit, and no code.
package newrepo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/setup"
	"github.com/gotofritz/fripouille/internal/store"
)

const settingsKey = "github/settings"

// Options says what to make.
type Options struct {
	Name, Language string
	Tags           []string
	// Without are the keys of units to leave out, recorded as not needed.
	Without []string
	Config  config.Config
	Store   *store.Store
}

// Plan is a repository to make. Nothing is written yet.
type Plan struct {
	// Dir is where the checkout will be, and Top the folder called Name that
	// is or holds it.
	Dir, Top string
	setup.First
	// Settings is true when the store has github/settings, which needs the
	// repository on GitHub first.
	Settings bool
	// NoGoVersion is true when go.mod has no go line.
	NoGoVersion bool

	name, message string
	hub           hub.Hub
}

// Make plans the repository.
func Make(ctx context.Context, o Options) (Plan, error) {
	if err := errors.Join(CheckLanguage(o.Language), CheckTags(o.Language, o.Tags), CheckName(o.Name, o.Language)); err != nil {
		return Plan{}, err
	}
	p := Plan{name: o.Name, message: "chore: frip new " + strings.Join(append([]string{o.Name, o.Language}, o.Tags...), " ")}
	var err error
	if p.hub, err = o.Store.Hub(); err != nil {
		return Plan{}, err
	}
	if p.Top, err = free(p.hub, o.Name); err != nil {
		return Plan{}, err
	}
	p.Dir = filepath.Join(p.Top, filepath.FromSlash(o.Config.RootSubpath))

	if p.First, err = first(ctx, o, p.hub, nil); err != nil {
		return Plan{}, err
	}
	if len(o.Without) > 0 {
		for _, w := range o.Without {
			if !slices.Contains(p.Units, w) {
				return Plan{}, fmt.Errorf("%s is not among the units this repository would get: %s", w, strings.Join(p.Units, ", "))
			}
		}
		if p.First, err = first(ctx, o, p.hub, o.Without); err != nil {
			return Plan{}, err
		}
		p.Notes = slices.DeleteFunc(p.Notes, func(n string) bool { // the user has just said so
			return slices.ContainsFunc(o.Without, func(w string) bool { return strings.HasPrefix(n, w+" is declared as not needed") })
		})
	}
	p.Settings = p.hub.Units[settingsKey].Latest() > 0
	p.Notes = slices.DeleteFunc(p.Notes, func(n string) bool { return strings.HasPrefix(n, settingsKey) })
	p.NoGoVersion = o.Language == "go" && latestGo(p.hub) == ""
	return p, nil
}

// free is the folder for name in the hub's root, where nothing is yet.
func free(h hub.Hub, name string) (string, error) {
	root, err := h.RootDir()
	switch {
	case err != nil:
		return "", err
	case root == "":
		return "", errors.New("the hub has no root, the folder your repositories are in: run frip init --root <folder>")
	}
	if in, ok := h.Instances[name]; ok {
		return "", fmt.Errorf("frip has a repository called %s already, at %s", name, in.Path)
	}
	top := filepath.Join(root, name)
	return top, absent(top)
}

func absent(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s exists already: choose another name, or move it", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// first plans the files and units, without those called without.
func first(ctx context.Context, o Options, h hub.Hub, without []string) (setup.First, error) {
	components := map[string][]string{}
	if o.Language != NoCode {
		components["."] = o.Tags
	}
	yml := instance.New(components)
	for _, w := range without {
		var err error
		if yml, err = instance.WithNotNeeded(yml, ".", w); err != nil {
			return setup.First{}, err
		}
	}
	files := map[string][]byte{instance.FileName: yml}
	stored := func(unit string) bool {
		key := "tooling/" + unit
		return h.Units[key].Latest() > 0 && !slices.Contains(without, key)
	}
	for p, text := range manifest(o, h, stored) {
		files[p] = []byte(text)
	}
	return setup.MakeFirst(ctx, setup.Options{Config: o.Config, Git: o.Store.Git(), Store: o.Store}, h, o.Name, files)
}

// Apply makes the repository and records it in the hub. When it fails there is
// no repository, unless only the hub could not be written.
func Apply(ctx context.Context, o Options, p Plan) (err error) {
	if err := o.Store.CheckClean(ctx); err != nil {
		return err
	}
	// Built under a hidden name, which frip discover passes over, so that
	// nothing half done is ever at p.Top.
	tmp, err := os.MkdirTemp(filepath.Dir(p.Top), ".frip-new-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(tmp)) }()
	built := filepath.Join(tmp, p.name)
	sub, err := filepath.Rel(p.Top, p.Dir)
	if err != nil {
		return err
	}
	dir := filepath.Join(built, sub)
	if err := os.MkdirAll(dir, 0o777); err != nil { //nolint:gosec // the user's umask decides, as for a folder git makes
		return err
	}
	if err := gitx.NewWriter(o.Store.Git()).Create(ctx, dir, p.Files, p.message); err != nil {
		return err
	}
	if err := errors.Join(ctx.Err(), absent(p.Top)); err != nil {
		return err
	}
	if err := os.Rename(built, p.Top); err != nil {
		return err
	}
	p.hub.Instances[p.name] = hub.Instance{Path: p.Dir}
	p.hub.Unignore(p.Dir)
	if err := o.Store.Commit(ctx, "new: "+p.name, p.hub, nil); err != nil {
		return fmt.Errorf("%s is made, but frip could not record it: run frip discover: %w", p.Dir, err)
	}
	return nil
}
