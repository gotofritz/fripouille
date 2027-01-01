package scan

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// Located is the instance a command runs in.
type Located struct {
	Dir string
	// Name is the hub's name for it, else its folder's.
	Name       string
	GitHub     string // "owner/name", "" without a GitHub origin
	Components map[string]report.Component
	// Files are as in Result.Files.
	Files []string
}

// Locate finds the instance holding cwd and scans it.
func Locate(ctx context.Context, cwd string, cfg config.Config, git *gitx.Runner, h hub.Hub) (Located, error) {
	dir, ok := instance.Find(cwd)
	if !ok {
		return Located{}, NotInside(cwd)
	}
	res, err := Run(ctx, Options{Root: dir, Config: cfg, Git: git, Ignored: h.Ignored})
	if err != nil {
		return Located{}, err
	}
	if len(res.Report.ByProject) != 1 {
		return Located{}, fmt.Errorf("%s is not a repository frip can read", dir)
	}
	var out Located
	for name, p := range res.Report.ByProject {
		out = Located{Dir: dir, Name: h.NameOf(dir), GitHub: p.GitHub, Components: p.Components, Files: res.Files[name]}
	}
	return out, nil
}

// NotInside is the error for a command that needs an instance around cwd.
func NotInside(cwd string) error {
	return fmt.Errorf("%s is not inside an instance (a repository with %s): run frip discover to register it", cwd, instance.FileName)
}

// ErrNoInstance is LocateAt's error for a commit without an instance file.
var ErrNoInstance = errors.New("it has no " + instance.FileName)

// LocateAt is Locate for the instance at dir as it is in the commit rev,
// whatever its folder holds. With ErrNoInstance, the rest is as detected.
func LocateAt(ctx context.Context, dir, rev string, cfg config.Config, git *gitx.Runner, h hub.Hub) (Located, error) {
	ignored, err := ignoredMatcher(h.Ignored)
	if err != nil {
		return Located{}, err
	}
	all, err := git.FilesAt(ctx, dir, rev, ".")
	if err != nil {
		return Located{}, err
	}
	var inst instance.File
	registered := slices.Contains(all, instance.FileName)
	if registered {
		yml, err := git.FileAt(ctx, dir, rev, instance.FileName)
		if err != nil {
			return Located{}, err
		}
		inst, _ = instance.Parse(yml)
	}
	out := Located{Dir: dir, Name: h.NameOf(dir), GitHub: git.Facts(ctx, dir).GitHub, Files: keep(all, dir, ignored)}
	out.Components, _ = components(stack.Find(ownFiles(out.Files), stack.Options{MaxDepth: cfg.MaxDepth}), inst, out.Name)
	if !registered {
		return out, ErrNoInstance
	}
	return out, nil
}

// LocateFiles is Locate for a repository called name that is not there yet, and
// will have files.
func LocateFiles(name string, files map[string][]byte, cfg config.Config) Located {
	inst, _ := instance.Parse(files[instance.FileName])
	out := Located{Name: name, Files: slices.Sorted(maps.Keys(files))}
	out.Components, _ = components(stack.Find(ownFiles(out.Files), stack.Options{MaxDepth: cfg.MaxDepth}), inst, name)
	return out
}

// Component is the named component, else the nearest one holding cwd, else
// ".".
func (l Located) Component(named, cwd string) (string, error) {
	if named != "" {
		clean := path.Clean(filepath.ToSlash(named))
		if _, ok := l.Components[clean]; !ok && clean != "." {
			return "", fmt.Errorf("%s is not a component of %s", named, l.Dir)
		}
		return clean, nil
	}
	rel, err := filepath.Rel(l.Dir, cwd)
	if err != nil {
		return ".", nil //nolint:nilerr // cwd is inside Dir, found by walking up from it
	}
	for p := filepath.ToSlash(rel); p != "."; p = path.Dir(p) {
		if _, ok := l.Components[p]; ok {
			return p, nil
		}
	}
	return ".", nil
}

// Owned lists comp's files, relative to it.
func (l Located) Owned(comp string) []string {
	var out []string
	for _, f := range l.Files {
		if Owner(f, l.Components) == comp {
			out = append(out, strings.TrimPrefix(f, comp+"/"))
		}
	}
	return out
}

// Repository is l as a computed block sees it. synced are the units recorded for
// the whole repository, and units those of the hub.
func (l Located) Repository(read func(file string) string, synced map[string]instance.Synced, units map[string]hub.Unit) strand.Repository {
	r := strand.Repository{Files: l.Files, Read: read}
	for comp := range l.Components {
		r.Components = append(r.Components, comp)
	}
	from := func(key string, here bool) bool {
		_, recorded := synced[key]
		return recorded && (units[key].Versions[1].From == l.Name) == here
	}
	r.Received = func(key string) bool { return from(key, false) }
	r.Started = func(key string) bool { return from(key, true) }
	return r
}

// Owner is the nearest component folder above f, "." when none.
func Owner(f string, comps map[string]report.Component) string {
	for d := path.Dir(f); d != "."; d = path.Dir(d) {
		if _, ok := comps[d]; ok {
			return d
		}
	}
	return "."
}
