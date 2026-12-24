// Package status builds the status report: for each instance under the
// root, the files of each strand by component, and how they compare across
// components with the same languages and function. It only reads.
package status

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// Options configures Run.
type Options struct {
	// Root is the root to look under.
	Root string
	// Cwd is the working directory: inside an instance, only that
	// instance is reported. Empty means no restriction.
	Cwd    string
	Config config.Config
	Git    *gitx.Runner
	// Ignored is the hub's ignored list.
	Ignored []string
	// Units are the hub's unit versions, for version states.
	Units map[string]hub.Unit
	// Strands are the strands to report; every strand when empty.
	Strands []strand.Strand
	// Now gives the report time; time.Now when nil.
	Now func() time.Time
}

// Result is the report plus warnings for standard error.
type Result struct {
	Report   Report
	Warnings []string
}

// Report is the status report.
type Report struct {
	Root       string                  `yaml:"root" json:"root"`
	StatusAt   string                  `yaml:"status_at" json:"status_at"`
	Strands    []string                `yaml:"strands" json:"strands"`
	ByInstance map[string]Instance     `yaml:"by_instance" json:"by_instance"`
	ByStrand   map[string]StrandReport `yaml:"by_strand" json:"by_strand"`
}

// Instance is one instance's entry. A strand with no files is nil.
type Instance struct {
	Path       string                     `yaml:"path" json:"path"`
	GitHub     string                     `yaml:"github" json:"github"`
	Components map[string]ComponentInfo   `yaml:"components" json:"components"`
	Strands    map[string]*InstanceStrand `yaml:"strands" json:"strands"`
}

// ComponentInfo is what groups a component: its languages and function.
type ComponentInfo struct {
	Languages []string `yaml:"languages" json:"languages"`
	Function  string   `yaml:"function" json:"function"`
}

// InstanceStrand is one strand's files in an instance, by component.
type InstanceStrand struct {
	// LastCommit is the newest last_commit of the strand's files.
	LastCommit string               `yaml:"last_commit" json:"last_commit"`
	Components map[string]Component `yaml:"components" json:"components"`
}

// Component is one component's files for a strand, keyed by path relative
// to the component. Targets and Missing are set for strands made of items.
type Component struct {
	Files   map[string]File   `yaml:"files" json:"files"`
	Targets map[string]Target `yaml:"targets,omitempty" json:"targets,omitempty"`
	Missing []string          `yaml:"missing,omitempty" json:"missing,omitempty"`
}

// File is a strand file. LastCommit is "" when git has no commit for it.
type File struct {
	LastCommit  string `yaml:"last_commit" json:"last_commit"`
	Fingerprint string `yaml:"fingerprint" json:"fingerprint"`
}

// Target is an item of a strand file: kind is required or local. A
// required target is a unit, with a version state.
type Target struct {
	File        string   `yaml:"file" json:"file"`
	Kind        string   `yaml:"kind" json:"kind"`
	Fingerprint string   `yaml:"fingerprint" json:"fingerprint"`
	Unit        string   `yaml:"unit,omitempty" json:"unit,omitempty"`
	Version     *Version `yaml:"version,omitempty" json:"version,omitempty"`
}

// Version is a unit's state in a component, with the synced and latest
// version numbers that apply (0 when they do not).
type Version struct {
	State  string `yaml:"state" json:"state"`
	Synced int    `yaml:"synced,omitempty" json:"synced,omitempty"`
	Latest int    `yaml:"latest,omitempty" json:"latest,omitempty"`
}

// Version states.
const (
	StateCurrent   = "current"
	StateBehind    = "behind"
	StateModified  = "modified"
	StateUnsynced  = "unsynced"
	StateUntracked = "untracked"
)

// versionState compares a target's fingerprint with its unit's versions
// and the component's synced entry.
func versionState(unit hub.Unit, synced instance.Synced, hasSynced bool, fp string) *Version {
	latest := unit.Latest()
	switch {
	case latest == 0:
		return &Version{State: StateUntracked}
	case !hasSynced:
		return &Version{State: StateUnsynced, Latest: latest}
	case unit.Versions[synced.Version].Fingerprint != fp:
		return &Version{State: StateModified, Synced: synced.Version, Latest: latest}
	case synced.Version < latest:
		return &Version{State: StateBehind, Synced: synced.Version, Latest: latest}
	default:
		return &Version{State: StateCurrent, Synced: synced.Version, Latest: latest}
	}
}

// Target kinds.
const (
	KindRequired = "required"
	KindLocal    = "local"
)

// StrandReport compares one strand across instances.
type StrandReport struct {
	// Without lists the instances with no file of the strand.
	Without []string `yaml:"without" json:"without"`
	// Groups are keyed by "<languages>/<function>".
	Groups map[string]Group `yaml:"groups" json:"groups"`
}

// Group compares the components of one languages/function pair.
type Group struct {
	Files   map[string][]Variant `yaml:"files" json:"files"`
	Targets map[string][]Variant `yaml:"targets,omitempty" json:"targets,omitempty"`
	// Missing lists, by required target, the components without it.
	Missing map[string][]string `yaml:"missing,omitempty" json:"missing,omitempty"`
}

// Variant is one content of a path or target, with the components
// ("instance/component") that have it.
type Variant struct {
	Fingerprint string   `yaml:"fingerprint" json:"fingerprint"`
	LastCommit  string   `yaml:"last_commit,omitempty" json:"last_commit,omitempty"`
	In          []string `yaml:"in" json:"in"`
}

// Write renders rep to w in format ("yaml" or "json").
func Write(w io.Writer, rep Report, format string) error {
	if err := report.ValidateFormat(format); err != nil {
		return err
	}
	if rep.Strands == nil {
		rep.Strands = []string{}
	}
	if rep.ByInstance == nil {
		rep.ByInstance = map[string]Instance{}
	}
	if rep.ByStrand == nil {
		rep.ByStrand = map[string]StrandReport{}
	}
	return report.Encode(w, rep, format)
}

// noComponent is the group of files under "." when the root is not a
// component.
var noComponent = report.Component{Languages: []string{}, Function: stack.Unknown}

// Run builds the status report for the instances under opts.Root.
func Run(ctx context.Context, opts Options) (Result, error) {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	strands := opts.Strands
	if len(strands) == 0 {
		strands = strand.All()
	}
	sc, err := scan.Run(ctx, scan.Options{Root: opts.Root, Config: opts.Config, Git: opts.Git, Ignored: opts.Ignored, Now: now})
	if err != nil {
		return Result{}, err
	}
	res := Result{Warnings: sc.Warnings, Report: Report{
		Root:       sc.Report.Root,
		StatusAt:   now().UTC().Format(time.RFC3339),
		Strands:    names(strands),
		ByInstance: map[string]Instance{},
		ByStrand:   map[string]StrandReport{},
	}}
	b := builder{ctx: ctx, git: opts.Git, units: opts.Units, groups: map[string]map[string]*groupAcc{}}
	for _, name := range instances(sc, opts.Cwd) {
		p := sc.Report.ByProject[name]
		inst, _ := instance.Load(p.Path) // scan already reported its warnings
		b.synced = inst.Synced
		entry := Instance{Path: p.Path, GitHub: p.GitHub, Components: componentInfo(p.Components), Strands: map[string]*InstanceStrand{}}
		for _, s := range strands {
			entry.Strands[s.Name()] = b.instanceStrand(name, p, sc.Files[name], sc.HasGit[name], s)
		}
		res.Report.ByInstance[name] = entry
	}
	for _, s := range strands {
		res.Report.ByStrand[s.Name()] = b.strandReport(s, res.Report.ByInstance)
	}
	res.Warnings = append(res.Warnings, b.warnings...)
	return res, nil
}

func componentInfo(comps map[string]report.Component) map[string]ComponentInfo {
	out := make(map[string]ComponentInfo, len(comps))
	for path, c := range comps {
		langs := append([]string{}, c.Languages...)
		sort.Strings(langs)
		fn := c.Function
		if fn == "" {
			fn = stack.Unknown
		}
		out[path] = ComponentInfo{Languages: langs, Function: fn}
	}
	return out
}

func names(strands []strand.Strand) []string {
	out := make([]string, 0, len(strands))
	for _, s := range strands {
		out = append(out, s.Name())
	}
	sort.Strings(out)
	return out
}

// instances returns the known projects in name order, or only the one
// holding cwd when there is one.
func instances(sc scan.Result, cwd string) []string {
	var all []string
	inside, depth := "", -1
	for name, p := range sc.Report.ByProject {
		if p.Status != scan.StatusKnown {
			continue
		}
		all = append(all, name)
		if cwd != "" && within(cwd, p.Path) && len(p.Path) > depth {
			inside, depth = name, len(p.Path)
		}
	}
	if inside != "" {
		return []string{inside}
	}
	sort.Strings(all)
	return all
}

func within(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// builder gathers per-group variants while instances are read.
type builder struct {
	ctx      context.Context
	git      *gitx.Runner
	units    map[string]hub.Unit
	synced   map[string]map[string]instance.Synced
	warnings []string
	// groups is keyed by strand name, then group key.
	groups map[string]map[string]*groupAcc
}

type groupAcc struct {
	files   map[string]map[string]*Variant
	targets map[string]map[string]*Variant
	missing map[string][]string
}

func (b *builder) instanceStrand(name string, p report.Project, files []string, hasGit bool, s strand.Strand) *InstanceStrand {
	byComp := map[string][]string{}
	var all []string
	for _, f := range files {
		if !s.Includes(f) {
			continue
		}
		comp := owner(f, p.Components)
		byComp[comp] = append(byComp[comp], f)
		all = append(all, f)
	}
	if len(all) == 0 {
		return nil
	}
	dates := map[string]string{}
	if hasGit {
		d, err := b.git.LastCommits(b.ctx, p.Path, all)
		if err != nil {
			b.warnings = append(b.warnings, fmt.Sprintf("%s: commit dates: %v", name, err))
		} else {
			dates = d
		}
	}
	out := &InstanceStrand{Components: map[string]Component{}}
	for comp, paths := range byComp {
		sort.Strings(paths)
		info, ok := p.Components[comp]
		if !ok {
			info = noComponent
		}
		c := b.component(name, p.Path, comp, info, paths, dates, s)
		for _, f := range c.Files {
			out.LastCommit = max(out.LastCommit, f.LastCommit)
		}
		out.Components[comp] = c
	}
	return out
}

// owner returns the nearest component folder above f, "." when none.
func owner(f string, comps map[string]report.Component) string {
	for dir := path.Dir(f); dir != "."; dir = path.Dir(dir) {
		if _, ok := comps[dir]; ok {
			return dir
		}
	}
	return "."
}

func relTo(comp, f string) string {
	if comp == "." {
		return f
	}
	return strings.TrimPrefix(f, comp+"/")
}

func (b *builder) component(inst, dir, comp string, info report.Component, paths []string, dates map[string]string, s strand.Strand) Component {
	key := groupKey(info)
	acc := b.group(s.Name(), key)
	member := inst + "/" + comp
	c := Component{Files: map[string]File{}}
	itemizer, items := s.(strand.Itemizer)
	if items {
		c.Targets = map[string]Target{}
	}
	for _, f := range paths {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			b.warnings = append(b.warnings, fmt.Sprintf("%s: %s: %v", inst, f, err))
			continue
		}
		rel := relTo(comp, f)
		file := File{LastCommit: dates[f], Fingerprint: fingerprint.Of(data)}
		c.Files[rel] = file
		add(acc.files, rel, file.Fingerprint, file.LastCommit, member)
		if !items {
			continue
		}
		for _, it := range itemizer.Items(string(data)) {
			if prev, dup := c.Targets[it.Name]; dup {
				b.warnings = append(b.warnings, fmt.Sprintf("%s: target %s is defined in %s and %s; using %s", member, it.Name, prev.File, rel, prev.File))
				continue
			}
			c.Targets[it.Name] = Target{File: rel, Kind: KindLocal, Fingerprint: fingerprint.Of(it.Text)}
		}
	}
	req, ok := s.(strand.Requirer)
	if !items || !ok {
		return c
	}
	c.Missing = []string{}
	for _, name := range req.Required(info.Languages, info.Function) {
		t, found := c.Targets[name]
		if !found {
			c.Missing = append(c.Missing, name)
			acc.missing[name] = append(acc.missing[name], member)
			continue
		}
		t.Kind = KindRequired
		if key, ok := strand.UnitKey(s, info.Languages, info.Function, name); ok {
			sy, has := b.synced[comp][key]
			t.Unit, t.Version = key, versionState(b.units[key], sy, has, t.Fingerprint)
		}
		c.Targets[name] = t
		add(acc.targets, name, t.Fingerprint, c.Files[t.File].LastCommit, member)
	}
	return c
}

func groupKey(c report.Component) string {
	return strand.Group(c.Languages, c.Function)
}

func (b *builder) group(strandName, key string) *groupAcc {
	if b.groups[strandName] == nil {
		b.groups[strandName] = map[string]*groupAcc{}
	}
	acc := b.groups[strandName][key]
	if acc == nil {
		acc = &groupAcc{files: map[string]map[string]*Variant{}, targets: map[string]map[string]*Variant{}, missing: map[string][]string{}}
		b.groups[strandName][key] = acc
	}
	return acc
}

func add(m map[string]map[string]*Variant, key, fp, date, member string) {
	if m[key] == nil {
		m[key] = map[string]*Variant{}
	}
	v := m[key][fp]
	if v == nil {
		v = &Variant{Fingerprint: fp}
		m[key][fp] = v
	}
	v.LastCommit = max(v.LastCommit, date)
	v.In = append(v.In, member)
}

func (b *builder) strandReport(s strand.Strand, byInstance map[string]Instance) StrandReport {
	out := StrandReport{Without: []string{}, Groups: map[string]Group{}}
	for name, in := range byInstance {
		if in.Strands[s.Name()] == nil {
			out.Without = append(out.Without, name)
		}
	}
	sort.Strings(out.Without)
	_, items := s.(strand.Itemizer)
	for key, acc := range b.groups[s.Name()] {
		g := Group{Files: variants(acc.files)}
		if items {
			g.Targets = variants(acc.targets)
			g.Missing = acc.missing
			for _, in := range g.Missing {
				sort.Strings(in)
			}
		}
		out.Groups[key] = g
	}
	return out
}

// variants orders each key's variants: most shared first, then newest
// commit, then fingerprint.
func variants(m map[string]map[string]*Variant) map[string][]Variant {
	out := make(map[string][]Variant, len(m))
	for key, byFP := range m {
		list := make([]Variant, 0, len(byFP))
		for _, v := range byFP {
			sort.Strings(v.In)
			list = append(list, *v)
		}
		sort.Slice(list, func(i, j int) bool {
			a, b := list[i], list[j]
			if len(a.In) != len(b.In) {
				return len(a.In) > len(b.In)
			}
			if a.LastCommit != b.LastCommit {
				return a.LastCommit > b.LastCommit
			}
			return a.Fingerprint < b.Fingerprint
		})
		out[key] = list
	}
	return out
}
