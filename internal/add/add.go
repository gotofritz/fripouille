// Package add works out what to put on top of a commit so that a repository has
// the units it lacks, with the first version of the files that are its own. It
// reads only what is committed, and writes nothing.
package add

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// SettingsKey is the unit that needs more than files: frip provision adds it.
const SettingsKey = "github/settings"

// Scope is the part of the units that a command is for.
type Scope struct {
	// Strand is the only strand, nil for every one, and Unit the only one of
	// its units, "" for all.
	Strand strand.Strand
	Unit   string
	// Component is the path of the only component; "" means all.
	Component string
}

// Covers reports whether the unit called key of comp is in the scope.
func (s Scope) Covers(comp, key string) bool {
	strandName, unit, _ := strings.Cut(key, "/")
	return (s.Strand == nil || s.Strand.Name() == strandName) && (s.Unit == "" || s.Unit == unit) && s.in(comp)
}

func (s Scope) in(comp string) bool {
	return s.Component == "" || path.Clean(filepath.ToSlash(s.Component)) == comp
}

// Options says what to add to.
type Options struct {
	Scope
	Git   *gitx.Runner
	Store *store.Store
	Hub   hub.Hub
	// In is the instance as it is in the commit Rev. Rev is "" for a repository
	// that is not made yet, whose files are all in Before.
	In  scan.Located
	Rev string
	// Before are the changes made on top of Rev already, by path; nil deletes.
	Before map[string][]byte
	// Without are units and documents to record as not needed instead.
	Without []Item
	// Settings are the repository's settings on GitHub. With them only
	// github/settings is added, and without them it is left out.
	Settings *strand.Settings
}

// Item is a unit, or a document that a repository writes itself, in the
// component that gets it.
type Item struct {
	Component, Key string
	// Version is 0 for a document, and for a block that frip works out.
	Version int
}

func (i Item) String() string {
	name := i.Key
	if i.Version > 0 {
		name += fmt.Sprintf(" version %d", i.Version)
	}
	return name + in(i.Component)
}

func in(comp string) string {
	if comp == "." {
		return ""
	}
	return " in " + comp
}

// Manual is text for the user to put somewhere, and where.
type Manual struct {
	Title, Text string
}

// Filled is what frip adds to File, one of the repository's own that is there.
type Filled struct {
	File  string
	Lines []string
}

// Plan is what to add.
type Plan struct {
	// Files are the writes on top of Before; nil deletes.
	Files map[string][]byte
	// Units are those added, and Documents those started.
	Units, Documents []Item
	// First are the files that are the repository's own and that it gets a first
	// version of, and Blocks those there already that get a block.
	First, Blocks []string
	// Filled are the lines added to files of the repository's own that are there.
	Filled []Filled
	// Replaced and Removed are files that were there and not recorded.
	Replaced, Removed []string
	// Again are the blocks there that are worked out again.
	Again []scan.Reworked
	// Leave are the things for the user to do by hand.
	Leave []Manual
	// Notes say what was left alone, and why, and NotStored which units are
	// missing that the store lacks too.
	Notes, NotStored []string
}

// Make plans what o.In lacks, each strand for the commit as the ones before it
// leave it, and last the blocks that frip works out from the rest.
func Make(ctx context.Context, o Options) (Plan, error) {
	o.In.Files = withFiles(o.In.Files, o.Before)
	p := Plan{Files: map[string][]byte{}}
	base := planner{o: o, in: o.In, before: o.Before}
	yml, err := base.fileAt(ctx, instance.FileName)
	if err != nil {
		return p, err
	}
	for _, w := range o.Without {
		if yml, err = instance.WithNotNeeded(yml, w.Component, w.Key); err != nil {
			return p, err
		}
		p.Files[instance.FileName] = yml
	}
	for _, s := range strand.All() {
		uz, ok := s.(strand.Unitizer)
		if !ok || o.Strand != nil && o.Strand.Name() != s.Name() {
			continue
		}
		before := maps.Clone(o.Before)
		if before == nil {
			before = map[string][]byte{}
		}
		maps.Copy(before, p.Files)
		one := planner{o: o, s: s, uz: uz, in: o.In, yml: yml, before: before, files: map[string][]byte{}}
		one.in.Files = withFiles(o.In.Files, p.Files)
		one.inst, _ = instance.Parse(yml)
		one.choose()
		if err := one.fill(ctx, &p); err != nil {
			return p, err
		}
		maps.Copy(p.Files, one.files)
		yml = one.yml
	}
	if err := base.rework(ctx, &p, yml); err != nil {
		return p, err
	}
	for _, f := range sortedKeys(p.Files) {
		old, err := base.fileAt(ctx, f)
		switch {
		case err != nil || f == instance.FileName || p.Edits(f):
		case p.Files[f] == nil:
			p.Removed = append(p.Removed, f)
		case !bytes.Equal(old, p.Files[f]):
			p.Replaced = append(p.Replaced, f)
		}
	}
	return p, nil
}

// Edits reports whether p changes the file f of the repository's own, which is
// there, and nothing but some lines of it.
func (p Plan) Edits(f string) bool {
	return slices.Contains(p.Blocks, f) || slices.ContainsFunc(p.Filled, func(l Filled) bool { return l.File == f }) ||
		slices.ContainsFunc(p.Again, func(b scan.Reworked) bool { return b.File == f })
}

// withFiles are files once changes, by path, are made: nil deletes.
func withFiles(files []string, changes map[string][]byte) []string {
	out := slices.DeleteFunc(slices.Clone(files), func(f string) bool { _, changed := changes[f]; return changed })
	for _, f := range sortedKeys(changes) {
		if changes[f] != nil {
			out = append(out, f)
		}
	}
	return out
}
