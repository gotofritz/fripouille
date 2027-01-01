// Package update brings repositories to the store's latest unit versions and
// gives them the units they lack: it merges each behind, managed unit into the
// repository's committed files, puts what is missing on top, and commits the
// result on a new branch, leaving the checkout as it is. The branch is a local
// one, or one on GitHub with a pull request.
package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/add"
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
	// Scope is the part of the units to update and add.
	add.Scope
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

	// Added is what the plan adds, whose files are among Files.
	Added add.Plan
	// Without are the units and documents to record as not needed.
	Without []add.Item
	// Unprovisioned is true when the instance lacks github/settings, which is
	// for frip provision.
	Unprovisioned bool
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

// Make plans the update for every instance in scope. It writes nothing.
func Make(ctx context.Context, opts Options) (Plan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	if err := checkScope(opts, h); err != nil {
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
	if p.All && opts.Component != "" {
		return Plan{}, errors.New("--component is for one repository: run it there, without --all")
	}
	for _, t := range targets {
		ip, err := planInstance(ctx, opts, h, t.name, t.dir)
		var no refusal
		switch {
		case errors.As(err, &no) && !p.All:
			return Plan{}, err
		case errors.As(err, &no): // the others may be fine
		case err != nil && opts.Pulls != nil:
			ip = InstancePlan{Name: t.name, Dir: t.dir, Err: err}
		case err != nil:
			ip = InstancePlan{Name: t.name, Dir: t.dir, Warnings: []string{err.Error()}}
		}
		p.Instances = append(p.Instances, ip)
	}
	return p, nil
}

// refusal is an error about one instance that the user has to settle, which is
// no reason to stop when it is one among several.
type refusal struct{ error }

// checkScope says what is wrong with the unit that opts names, whatever the
// instance.
func checkScope(opts Options, h hub.Hub) error {
	if opts.Unit == "" {
		return nil
	}
	s := opts.Strand
	uz, ok := s.(strand.Unitizer)
	if !ok {
		return fmt.Errorf("the %s strand has no units", s.Name())
	}
	if !slices.Contains(uz.UnitNames(stack.Languages()), opts.Unit) {
		return errors.New(uz.NotUnit(opts.Unit, stack.Languages()))
	}
	if opts.Component != "" && filepath.Clean(opts.Component) != "." && strand.OfRepository(s, opts.Unit) {
		return fmt.Errorf("%s belongs to the whole repository: leave --component out", strand.UnitKey(s, opts.Unit))
	}
	if key := strand.UnitKey(s, opts.Unit); !strand.Computed(s, opts.Unit) && h.Units[key].Latest() == 0 {
		return fmt.Errorf("the store has no %s: run frip adopt %s %s in a repository that has it", key, s.Name(), opts.Unit)
	}
	return nil
}

func planInstance(ctx context.Context, opts Options, h hub.Hub, name, dir string) (InstancePlan, error) {
	ip := InstancePlan{Name: name, Dir: dir}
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
	return ip, planFrom(ctx, opts, h, &ip)
}

// planFrom plans what follows from ip's commit, without what ip.Without lists.
func planFrom(ctx context.Context, opts Options, h hub.Hub, ip *InstancePlan) error {
	ip.Files, ip.Old = map[string][]byte{}, map[string][]byte{}
	in, err := scan.LocateAt(ctx, ip.Dir, ip.Head, opts.Config, opts.Git, h)
	if errors.Is(err, scan.ErrNoInstance) {
		where, push := "the last commit", ""
		if opts.Pulls != nil {
			where, push = ip.Base+" of "+ip.Repo+" on GitHub", " and push"
		}
		ip.Warnings = append(ip.Warnings, fmt.Sprintf("skipping %s: %s has no %s: commit%s it first", ip.Name, where, instance.FileName, push))
		return nil
	} else if err != nil {
		return err
	}
	in.Name = ip.Name
	if opts.Component != "" {
		if _, err := in.Component(opts.Component, in.Dir); err != nil {
			return refusal{err}
		}
	}
	yml, err := opts.Git.FileAt(ctx, ip.Dir, ip.Head, instance.FileName)
	if err != nil {
		return err
	}
	file, _ := instance.Parse(yml)
	_, provisioned := file.Synced["."][add.SettingsKey]
	ip.Unprovisioned = !provisioned && opts.Covers(".", add.SettingsKey) && h.Units[add.SettingsKey].Latest() > 0 && !slices.Contains(file.NotNeeded["."], add.SettingsKey)
	if ip.Unprovisioned && opts.Strand != nil && strand.UnitKey(opts.Strand, opts.Unit) == add.SettingsKey {
		return refusal{fmt.Errorf("%s needs more than files: run frip provision in %s", add.SettingsKey, ip.Dir)}
	}
	gone, err := planMerges(ctx, opts, h, ip, yml, file)
	if err != nil {
		return err
	}
	if ip.Added, err = add.Make(ctx, add.Options{Scope: opts.Scope, Git: opts.Git, Store: opts.Store, Hub: h, In: in, Rev: ip.Head, Before: ip.Files, Without: ip.Without}); err != nil {
		return err
	}
	for _, g := range gone {
		if !slices.ContainsFunc(ip.Added.Units, func(u add.Item) bool { return u.Component == g.comp && u.Key == g.key }) {
			ip.Warnings = append(ip.Warnings, g.warning)
		}
	}
	if opts.Unit != "" && len(ip.Units)+len(ip.Added.Units)+len(ip.Without) == 0 {
		if err := declared(opts, file); err != nil {
			return refusal{err}
		}
	}
	maps.Copy(ip.Files, ip.Added.Files)
	for _, b := range ip.Added.Again {
		ip.Units = append(ip.Units, UnitPlan{Component: ".", Key: b.Key, Computed: true})
	}
	for _, p := range sortedKeys(ip.Files) {
		if old, err := opts.Git.FileAt(ctx, ip.Dir, ip.Head, p); err == nil {
			ip.Old[p] = old
		}
		if opts.Pulls != nil {
			continue
		}
		if clean, err := opts.Git.PathClean(ctx, ip.Dir, p); err == nil && !clean {
			ip.Uncommitted = append(ip.Uncommitted, p)
		}
	}
	return nil
}

// declared is why the unit that opts names is not there: a component does
// without it on purpose, and none has it recorded.
func declared(opts Options, file instance.File) error {
	key := strand.UnitKey(opts.Strand, opts.Unit)
	for _, units := range file.Synced {
		if _, ok := units[key]; ok {
			return nil
		}
	}
	for _, comp := range sortedKeys(file.NotNeeded) {
		if opts.Covers(comp, key) && slices.Contains(file.NotNeeded[comp], key) {
			return fmt.Errorf("%s is under not_needed of %s in %s: take it out first", key, comp, instance.FileName)
		}
	}
	return nil
}

// missingUnit is one that is recorded and whose files are gone.
type missingUnit struct{ comp, key, warning string }

// planMerges puts in ip the recorded units that are behind, merged, and returns
// those whose files are gone. yml is the instance file, and file the same.
func planMerges(ctx context.Context, opts Options, h hub.Hub, ip *InstancePlan, yml []byte, file instance.File) ([]missingUnit, error) {
	w := gitx.NewWriter(opts.Git)
	var gone []missingUnit
	newYML := yml
	for _, comp := range sortedKeys(file.Synced) {
		for _, key := range sortedKeys(file.Synced[comp]) {
			s := file.Synced[comp][key]
			latest := h.Units[key].Latest()
			if s.Mode != instance.Managed || s.Version >= latest || !opts.Covers(comp, key) {
				continue
			}
			up := UnitPlan{Component: comp, Key: key, From: s.Version, To: latest}
			writes, conflicts, err := planUnit(ctx, opts, w, h, ip.Dir, ip.Head, comp, key, s)
			if err != nil {
				warning := fmt.Sprintf("skipping %s for %s/%s: %v", key, ip.Name, comp, err)
				if errors.Is(err, errGone) {
					gone = append(gone, missingUnit{comp, key, warning})
				} else {
					ip.Warnings = append(ip.Warnings, warning)
				}
				continue
			}
			up.Conflicts = conflicts
			ip.Units = append(ip.Units, up)
			if len(conflicts) > 0 {
				continue
			}
			maps.Copy(ip.Files, writes)
			if opts.Pulls != nil && len(writes) > 0 && ip.Workflow == "" {
				ip.Workflow = settingsWorkflow(key)
			}
			newYML, err = instance.WithSynced(newYML, comp, key, instance.Synced{Version: latest, Path: s.Path, Mode: s.Mode})
			if err != nil {
				return nil, err
			}
		}
	}
	if !bytes.Equal(newYML, yml) {
		ip.Files[instance.FileName] = newYML
	}
	return gone, nil
}

// errGone is why a unit cannot be merged when its files are not there.
var errGone = errors.New("is gone")

// planUnit merges one unit into the files at rev. It returns the writes by repository path, or
// the conflicts, or why to skip the unit.
func planUnit(ctx context.Context, opts Options, w *gitx.Writer, h hub.Hub, dir, rev, comp, key string, s instance.Synced) (map[string][]byte, []Conflict, error) {
	strandName, unitName, _ := strings.Cut(key, "/")
	st, uz := unitizer(strandName)
	if uz == nil {
		return nil, nil, errors.New("no strand has this unit")
	}
	latest := h.Units[key].Latest()
	base, err := opts.Store.Verified(h, key, s.Version)
	if err != nil {
		return nil, nil, err
	}
	theirs, err := opts.Store.Verified(h, key, latest)
	if err != nil {
		return nil, nil, err
	}
	files, err := opts.Git.FilesAt(ctx, dir, rev, comp)
	if err != nil {
		return nil, nil, err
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
		return nil, nil, fmt.Errorf("the block in %s %w", b.File, errGone)
	}
	if unit == nil {
		return nil, nil, fmt.Errorf("%s %w", path.Join(comp, uz.Main(unitName)), errGone)
	}
	ours := map[string][]byte{}
	for _, f := range unit.Files {
		content, err := opts.Git.FileAt(ctx, dir, rev, path.Join(comp, f))
		if err != nil {
			return nil, nil, err
		}
		if ours[unit.Rel(f)], err = unit.Of(content); err != nil {
			return nil, nil, err
		}
	}
	folder := path.Join(comp, unit.Base)
	writes, conflicts, err := mergeUnit(ctx, w, base, theirs, ours)
	if err != nil {
		return nil, nil, err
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
	return out, conflicts, nil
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

// Apply commits ip's files on a new local branch. A plan with no files makes
// nothing.
func Apply(ctx context.Context, opts Options, ip InstancePlan) (pulls.Local, error) {
	if len(ip.Files) == 0 {
		return pulls.Local{}, nil
	}
	return pulls.CommitLocal(ctx, opts.Git, opts.Now(), opts.Config.RootSubpath, change(ip))
}

// Without plans ip again with the units and documents of without recorded as
// not needed, from the same commit.
func Without(ctx context.Context, opts Options, ip InstancePlan, without []add.Item) (InstancePlan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return ip, err
	}
	again := InstancePlan{Name: ip.Name, Dir: ip.Dir, Head: ip.Head, Repo: ip.Repo, Base: ip.Base, Without: without}
	return again, planFrom(ctx, opts, h, &again)
}

// subject is the commit's first line, and the pull request's title.
func subject(ip InstancePlan) string {
	var updated, added []string
	for _, u := range ip.Units {
		if len(u.Conflicts) > 0 {
			continue
		}
		part := fmt.Sprintf("%s to v%d", u.Key, u.To)
		if u.Computed {
			part = u.Key
		}
		updated = append(updated, part+inComponent(u.Component))
	}
	for _, u := range ip.Added.Units {
		part := u.Key
		if u.Version > 0 {
			part += fmt.Sprintf(" v%d", u.Version)
		}
		added = append(added, part+inComponent(u.Component))
	}
	adds, addsCount := "add "+strings.Join(added, ", "), "add "+pulls.Count(len(added), "unit")
	if len(added) == 0 {
		first := ip.Added.First
		adds, addsCount = "add a first "+add.And(first), "add "+pulls.Count(len(first), "first file")
	}
	const start = "chore: frip update"
	switch {
	case len(added)+len(ip.Added.First) == 0 && len(updated) == 0:
		without := make([]string, 0, len(ip.Without))
		for _, w := range ip.Without {
			without = append(without, w.Key+inComponent(w.Component))
		}
		return pulls.Subject(start+": do without "+strings.Join(without, ", "), start+": do without "+pulls.Count(len(without), "unit"))
	case len(added)+len(ip.Added.First) == 0:
		return pulls.Subject(start+" "+strings.Join(updated, ", "), start+" "+pulls.Count(len(updated), "unit"))
	case len(updated) == 0:
		return pulls.Subject(start+": "+adds, start+": "+addsCount)
	}
	return pulls.Subject(start+": "+adds+", update "+strings.Join(updated, ", "), fmt.Sprintf("%s: %s, update %d", start, addsCount, len(updated)))
}

func inComponent(comp string) string {
	if comp == "." {
		return ""
	}
	return " in " + comp
}
