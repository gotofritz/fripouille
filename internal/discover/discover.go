// Package discover finds project roots under a root.
package discover

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/ignore"
)

// Options says where and how to look.
type Options struct {
	// Root is the root, as an absolute path.
	Root string
	// RootSubpath, when set, makes a folder with this name a project root
	// instead of a folder holding .git.
	RootSubpath string
	// MaxDepth is how many levels below each child of Root to search.
	MaxDepth int
	// Ignore holds patterns written as absolute paths, matched against each
	// folder's absolute path. Nil ignores nothing.
	Ignore *ignore.Matcher
}

// Project is one project root.
type Project struct {
	Name   string
	Path   string
	HasGit bool
}

// Skipped is a child of the root with no project in it.
type Skipped struct {
	Path   string
	Reason string
}

// Result lists projects and skipped folders, each sorted.
type Result struct {
	Projects []Project
	Skipped  []Skipped
}

type node struct {
	path  string
	rel   string
	depth int
}

// Find looks for project roots. It never follows symbolic links and never
// enters hidden or ignored folders.
func Find(opts Options) (Result, error) {
	info, err := os.Stat(opts.Root)
	if err != nil {
		return Result{}, fmt.Errorf("root %s: %w", opts.Root, err)
	}
	if !info.IsDir() {
		return Result{}, fmt.Errorf("root %s: not a directory", opts.Root)
	}

	if hasGit(opts.Root) || (opts.RootSubpath != "" && filepath.Base(opts.Root) == opts.RootSubpath) {
		name := filepath.Base(opts.Root)
		if opts.RootSubpath != "" && name == opts.RootSubpath {
			name = filepath.Base(filepath.Dir(opts.Root))
		}
		return Result{Projects: []Project{{Name: name, Path: opts.Root, HasGit: hasGit(opts.Root)}}}, nil
	}

	var res Result
	for _, child := range subdirs(opts, opts.Root, "") {
		found := search(opts, child)
		if len(found) == 0 {
			res.Skipped = append(res.Skipped, Skipped{Path: child.rel, Reason: skipReason(opts)})
		}
		res.Projects = append(res.Projects, found...)
	}
	sort.Slice(res.Projects, func(i, j int) bool { return res.Projects[i].Name < res.Projects[j].Name })
	return res, nil
}

// search walks breadth-first from start, recording matches without
// descending into them.
func search(opts Options, start node) []Project {
	var found []Project
	queue := []node{start}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if isProjectRoot(opts, n.path) {
			found = append(found, Project{Name: projectName(opts, n.rel), Path: n.path, HasGit: hasGit(n.path)})
			continue
		}
		if n.depth < opts.MaxDepth {
			for _, c := range subdirs(opts, n.path, n.rel) {
				c.depth = n.depth + 1
				queue = append(queue, c)
			}
		}
	}
	return found
}

// subdirs lists dir's real (not symlinked), visible, non-ignored folders,
// sorted by name. An unreadable folder has none.
func subdirs(opts Options, dir, rel string) []node {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []node
	for _, e := range entries {
		if !e.IsDir() || e.Type()&os.ModeSymlink != 0 || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		childRel := e.Name()
		if rel != "" {
			childRel = rel + "/" + e.Name()
		}
		child := filepath.Join(dir, e.Name())
		if opts.Ignore.MatchAbs(child, true) {
			continue
		}
		out = append(out, node{path: child, rel: childRel})
	}
	return out
}

func isProjectRoot(opts Options, dir string) bool {
	if opts.RootSubpath != "" {
		return filepath.Base(dir) == opts.RootSubpath
	}
	return hasGit(dir)
}

func hasGit(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

func projectName(opts Options, rel string) string {
	if opts.RootSubpath != "" {
		if parent, last, ok := cutLast(rel); ok && last == opts.RootSubpath {
			return parent
		}
	}
	return rel
}

func cutLast(rel string) (parent, last string, ok bool) {
	i := strings.LastIndex(rel, "/")
	if i < 0 {
		return "", rel, false
	}
	return rel[:i], rel[i+1:], true
}

func skipReason(opts Options) string {
	if opts.RootSubpath != "" {
		return fmt.Sprintf("no %q folder within %d levels", opts.RootSubpath, opts.MaxDepth)
	}
	return fmt.Sprintf("no git repository within %d levels", opts.MaxDepth)
}
