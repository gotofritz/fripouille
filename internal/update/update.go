// Package update brings repositories to the store's latest unit versions:
// it merges each behind, managed unit into the repository's committed
// files and commits the result on a new branch, leaving the checkout as
// it is. The branch is a local one, or one on GitHub with a pull request.
package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// Options configures Make and Apply.
type Options struct {
	// Cwd is the working folder; inside an instance, the scope is that
	// instance unless All is set.
	Cwd string
	// Here and All force the scope.
	Here, All bool
	// Root is the folder whose instances All covers.
	Root   string
	Config config.Config
	Git    *gitx.Runner
	Store  *store.Store
	// Now dates the branch names.
	Now func() time.Time
	// Pulls plans from each repository's default branch on GitHub, for Open,
	// instead of from its head commit, for Apply. Nil without pull requests.
	Pulls *pulls.Options
}

// Plan is what update would do, per instance in scope.
type Plan struct {
	// All is true when the scope is every instance under the root.
	All       bool
	Instances []InstancePlan
}

// InstancePlan is one instance's planned change.
type InstancePlan struct {
	Name, Dir string
	// Head is the commit the merges start from and the branch's parent.
	Head string
	// Units lists the units considered: merged or conflicting.
	Units []UnitPlan
	// Files are the writes, by slash-separated path relative to Dir; nil
	// content deletes. Empty when there is nothing to update.
	Files map[string][]byte
	// Old is each changed path's content at Head (nil when new).
	Old map[string][]byte
	// Uncommitted lists changed paths whose working copy differs from
	// Head: those edits are not in the plan.
	Uncommitted []string
	Warnings    []string

	// The rest is only set with Options.Pulls. Repo is the repository on
	// GitHub ("owner/name") and Base its default branch.
	Repo, Base string
	// OpenPull is the address of a pull request that is open already, in which
	// case nothing is planned.
	OpenPull string
	// Workflow is the workflow that plans the settings this update changes;
	// empty when it changes none.
	Workflow string
	// Err is why there is no plan.
	Err error
}

// UnitPlan is one unit of one component.
type UnitPlan struct {
	Component, Key string
	From, To       int
	// Computed is true for a block that frip works out: it has no versions.
	Computed bool
	// Conflicts, when any, mean none of the unit's files are in the plan.
	Conflicts []Conflict
}

// Conflict is a file that could not be merged.
type Conflict struct {
	Path   string
	Reason string
	// Lines locate a line conflict, in the file with our side kept.
	Lines []gitx.LineRange
}

// Result says what Apply made.
type Result struct {
	Branch, Worktree string
}

// Make plans the update for every instance in scope. It writes nothing.
func Make(ctx context.Context, opts Options) (Plan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	dir, inside := instance.Find(opts.Cwd)
	if opts.Here && !inside {
		return Plan{}, fmt.Errorf("%s is not inside an instance (a repository with %s)", opts.Cwd, instance.FileName)
	}
	var p Plan
	type target struct{ name, dir string }
	var targets []target
	if inside && !opts.All {
		targets = []target{{h.NameOf(dir), dir}}
	} else {
		p.All = true
		for _, name := range h.Under(opts.Root) {
			targets = append(targets, target{name, filepath.Clean(h.Instances[name].Path)})
		}
	}
	if opts.Pulls != nil {
		if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
			return Plan{}, err
		}
	}
	w := gitx.NewWriter(opts.Git)
	for _, t := range targets {
		ip, err := planInstance(ctx, opts, w, h, t.name, t.dir)
		switch {
		case err != nil && opts.Pulls != nil:
			ip = InstancePlan{Name: t.name, Dir: t.dir, Err: err}
		case err != nil:
			ip = InstancePlan{Name: t.name, Dir: t.dir, Warnings: []string{err.Error()}}
		}
		p.Instances = append(p.Instances, ip)
	}
	return p, nil
}

func planInstance(ctx context.Context, opts Options, w *gitx.Writer, h hub.Hub, name, dir string) (InstancePlan, error) {
	ip := InstancePlan{Name: name, Dir: dir, Files: map[string][]byte{}, Old: map[string][]byte{}}
	if opts.Pulls != nil {
		if err := startOnGitHub(ctx, opts, &ip); err != nil || ip.Head == "" {
			return ip, err
		}
	} else {
		head, err := opts.Git.Run(ctx, dir, "rev-parse", "--verify", "HEAD")
		if err != nil {
			return ip, fmt.Errorf("%s has no commit to update from: %w", name, err)
		}
		ip.Head = strings.TrimSpace(head)
	}
	yml, err := opts.Git.FileAt(ctx, dir, ip.Head, instance.FileName)
	if err != nil {
		return ip, nil //nolint:nilerr // no committed instance file: nothing synced, nothing to do
	}
	file, _ := instance.Parse(yml)
	newYML := yml
	for _, comp := range sortedKeys(file.Synced) {
		for _, key := range sortedKeys(file.Synced[comp]) {
			s := file.Synced[comp][key]
			latest := h.Units[key].Latest()
			if s.Mode != instance.Managed || s.Version >= latest {
				continue
			}
			up := UnitPlan{Component: comp, Key: key, From: s.Version, To: latest}
			writes, conflicts, warning := planUnit(ctx, opts, w, h, dir, ip.Head, comp, key, s)
			if warning != "" {
				ip.Warnings = append(ip.Warnings, fmt.Sprintf("skipping %s for %s/%s: %s", key, name, comp, warning))
				continue
			}
			up.Conflicts = conflicts
			ip.Units = append(ip.Units, up)
			if len(conflicts) > 0 {
				continue
			}
			for p, c := range writes {
				ip.Files[p] = c
			}
			if opts.Pulls != nil && len(writes) > 0 && ip.Workflow == "" {
				ip.Workflow = settingsWorkflow(key)
			}
			newYML, err = instance.WithSynced(newYML, comp, key, instance.Synced{Version: latest, Path: s.Path, Mode: s.Mode})
			if err != nil {
				return ip, err
			}
		}
	}
	if !bytes.Equal(newYML, yml) {
		ip.Files[instance.FileName] = newYML
	}
	if err := planComputed(ctx, opts, h, &ip, newYML); err != nil {
		return ip, err
	}
	for _, p := range sortedKeys(ip.Files) {
		if old, err := opts.Git.FileAt(ctx, dir, ip.Head, p); err == nil {
			ip.Old[p] = old
		}
		if opts.Pulls != nil {
			continue
		}
		if clean, err := opts.Git.PathClean(ctx, dir, p); err == nil && !clean {
			ip.Uncommitted = append(ip.Uncommitted, p)
		}
	}
	return ip, nil
}

// planComputed adds to ip the blocks that frip works out and that are not what
// they should be, once the rest of ip is there. yml is the instance file then.
func planComputed(ctx context.Context, opts Options, h hub.Hub, ip *InstancePlan, yml []byte) error {
	read := func(f string) string {
		if data, planned := ip.Files[f]; planned {
			return string(data)
		}
		data, err := opts.Git.FileAt(ctx, ip.Dir, ip.Head, f)
		if err != nil {
			return ""
		}
		return string(data)
	}
	for _, s := range strand.All() {
		for _, b := range strand.Blocks(s) {
			if !b.Computed() || len(strand.Held(s, ".", []string{b.File}, read)) == 0 {
				continue
			}
			key := strand.UnitKey(s, b.Name)
			unit := s.(strand.Unitizer).Units([]string{b.File}, stack.Languages())[0]
			old := []byte(read(b.File))
			ours, err := unit.Of(old)
			if err != nil {
				ip.Warnings = append(ip.Warnings, fmt.Sprintf("skipping %s for %s/.: %v", key, ip.Name, err))
				continue
			}
			in, err := scan.LocateAt(ctx, ip.Dir, ip.Head, opts.Config, opts.Git, h)
			if err != nil {
				return err
			}
			in.Files = withFiles(in.Files, ip.Files)
			file, _ := instance.Parse(yml)
			text := []byte(b.Text(in.Repository(read, file.Synced["."], h.Units)))
			if bytes.Equal(ours, text) {
				continue
			}
			ip.Files[b.File] = unit.In(old, text)
			ip.Units = append(ip.Units, UnitPlan{Component: ".", Key: key, Computed: true})
		}
	}
	return nil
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

// planUnit merges one unit into the files at rev. It returns the writes by repository path, or
// the conflicts, or a reason to skip the unit.
func planUnit(ctx context.Context, opts Options, w *gitx.Writer, h hub.Hub, dir, rev, comp, key string, s instance.Synced) (map[string][]byte, []Conflict, string) {
	strandName, unitName, _ := strings.Cut(key, "/")
	st, uz := unitizer(strandName)
	if uz == nil {
		return nil, nil, "no strand has this unit"
	}
	latest := h.Units[key].Latest()
	base, err := opts.Store.Verified(h, key, s.Version)
	if err != nil {
		return nil, nil, err.Error()
	}
	theirs, err := opts.Store.Verified(h, key, latest)
	if err != nil {
		return nil, nil, err.Error()
	}
	files, err := opts.Git.FilesAt(ctx, dir, rev, comp)
	if err != nil {
		return nil, nil, err.Error()
	}
	rel := make([]string, 0, len(files))
	for _, f := range files {
		rel = append(rel, strings.TrimPrefix(f, comp+"/"))
	}
	var unit *strand.Unit
	read := func(f string) string {
		data, err := opts.Git.FileAt(ctx, dir, rev, path.Join(comp, f))
		if err != nil {
			return ""
		}
		return string(data)
	}
	for _, u := range uz.Units(strand.Held(st, comp, rel, read), stack.Languages()) {
		if u.Name == unitName {
			unit = &u
		}
	}
	if b, ok := strand.BlockOf(st, unitName); ok && unit == nil {
		return nil, nil, fmt.Sprintf("the block in %s is gone", b.File)
	}
	if unit == nil {
		return nil, nil, fmt.Sprintf("%s is gone", path.Join(comp, uz.Main(unitName)))
	}
	ours := map[string][]byte{}
	for _, f := range unit.Files {
		content, err := opts.Git.FileAt(ctx, dir, rev, path.Join(comp, f))
		if err != nil {
			return nil, nil, err.Error()
		}
		if ours[unit.Rel(f)], err = unit.Of(content); err != nil {
			return nil, nil, err.Error()
		}
	}
	folder := path.Join(comp, unit.Base)
	writes, conflicts, err := mergeUnit(ctx, w, base, theirs, ours)
	if err != nil {
		return nil, nil, err.Error()
	}
	out := map[string][]byte{}
	for p, c := range writes {
		if unit.Block != "" {
			c = unit.In([]byte(read(p)), c)
		}
		out[path.Join(folder, p)] = c
	}
	for i := range conflicts {
		for j := range conflicts[i].Lines {
			above := unit.Line([]byte(read(unit.Main)))
			conflicts[i].Lines[j].Start += above
			conflicts[i].Lines[j].End += above
		}
		conflicts[i].Path = path.Join(folder, conflicts[i].Path)
	}
	return out, conflicts, ""
}

func unitizer(name string) (strand.Strand, strand.Unitizer) {
	for _, s := range strand.All() {
		if u, ok := s.(strand.Unitizer); ok && s.Name() == name {
			return s, u
		}
	}
	return nil, nil
}

// mergeUnit merges each file of a unit, by its path in the unit. Writes
// hold only changed files; nil deletes.
func mergeUnit(ctx context.Context, w *gitx.Writer, base, theirs, ours map[string][]byte) (map[string][]byte, []Conflict, error) {
	paths := map[string]bool{}
	for _, m := range []map[string][]byte{base, theirs, ours} {
		for p := range m {
			paths[p] = true
		}
	}
	writes := map[string][]byte{}
	var conflicts []Conflict
	for _, p := range sortedKeys(paths) {
		b, inB := base[p]
		t, inT := theirs[p]
		o, inO := ours[p]
		switch {
		case inB && inT && inO:
			switch {
			case bytes.Equal(b, t) || bytes.Equal(o, t):
			case bytes.Equal(o, b):
				writes[p] = t
			case isLink(b) || isLink(o) || isLink(t): // no lines to merge
				conflicts = append(conflicts, Conflict{Path: p, Reason: "a link, changed on both sides"})
			default:
				merged, lines, err := w.MergeFile(ctx, b, o, t)
				if err != nil {
					return nil, nil, err
				}
				if lines != nil {
					conflicts = append(conflicts, Conflict{Path: p, Reason: "changed on both sides", Lines: lines})
				} else if !bytes.Equal(merged, o) {
					writes[p] = merged
				}
			}
		case inB && inT: // deleted here
			if !bytes.Equal(b, t) {
				conflicts = append(conflicts, Conflict{Path: p, Reason: "deleted here, changed in the new version"})
			}
		case inB && inO: // removed by the new version
			if bytes.Equal(b, o) {
				writes[p] = nil
			} else {
				conflicts = append(conflicts, Conflict{Path: p, Reason: "changed here, removed in the new version"})
			}
		case inT && inO: // added on both sides
			if !bytes.Equal(t, o) {
				conflicts = append(conflicts, Conflict{Path: p, Reason: "added here and in the new version, with different content"})
			}
		case inT:
			writes[p] = t
		}
	}
	return writes, conflicts, nil
}

func isLink(data []byte) bool {
	_, ok := gitx.LinkTarget(data)
	return ok
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Apply commits ip's files on a new branch, and adds a worktree for it
// when the instance sits in a root_subpath folder. A plan with no files
// makes nothing.
func Apply(ctx context.Context, opts Options, ip InstancePlan) (Result, error) {
	if len(ip.Files) == 0 {
		return Result{}, nil
	}
	now := opts.Now()
	worktrees := opts.Config.RootSubpath != "" && filepath.Base(ip.Dir) == opts.Config.RootSubpath
	var res Result
	for n := 1; ; n++ {
		if n > 1000 {
			return Result{}, errors.New("no free frip/update branch name")
		}
		res.Branch = pulls.BranchName(pulls.UpdatePrefix, now, n)
		if worktrees {
			res.Worktree = filepath.Join(filepath.Dir(ip.Dir), strings.ReplaceAll(res.Branch, "/", "-"))
			if _, err := os.Stat(res.Worktree); err == nil {
				continue
			}
		}
		if _, err := opts.Git.Run(ctx, ip.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+res.Branch); err != nil {
			break // no such branch
		}
	}
	if err := gitx.NewWriter(opts.Git).CommitBranch(ctx, ip.Dir, ip.Head, ip.Files, commitMessage(ip), res.Branch, res.Worktree); err != nil {
		return Result{}, err
	}
	return res, nil
}

func commitMessage(ip InstancePlan) string {
	var parts []string
	for _, u := range ip.Units {
		if len(u.Conflicts) > 0 {
			continue
		}
		part := fmt.Sprintf("%s to v%d", u.Key, u.To)
		if u.Computed {
			part = u.Key
		}
		if u.Component != "." {
			part += " in " + u.Component
		}
		parts = append(parts, part)
	}
	const start = "chore: frip update "
	return pulls.Subject(start+strings.Join(parts, ", "), start+pulls.Count(len(parts), "unit"))
}
