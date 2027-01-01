package setup

import (
	"context"
	"maps"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/scan"
)

// First is what a repository that does not exist yet starts with.
type First struct {
	// Files are all of them, those it was made from too.
	Files map[string][]byte
	// Units are the keys of the units among them.
	Units []string
	Leave []Manual
	Notes []string
}

// MakeFirst plans every strand for a repository called name that so far has
// only files. It writes nothing.
func MakeFirst(ctx context.Context, opts Options, h hub.Hub, name string, files map[string][]byte) (First, error) {
	in := scan.LocateFiles(name, files, opts.Config)
	f := filesPlanner{opts: opts, hub: h, in: in, before: files, unmade: true}
	var p Plan
	if err := f.every(ctx, &p); err != nil {
		return First{}, err
	}
	out := First{Files: maps.Clone(files), Leave: f.leave, Notes: p.Notes}
	maps.Copy(out.Files, f.files)
	maps.DeleteFunc(out.Files, func(_ string, content []byte) bool { return content == nil })
	for _, u := range f.keys {
		out.Units = append(out.Units, u.unit)
	}
	return out, nil
}
