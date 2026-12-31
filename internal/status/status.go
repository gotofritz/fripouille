// Package status builds the status report: for each instance under the
// root, the files of each strand by component, and how they compare across
// components with the same languages and function, and whether the units
// that need something on GitHub have it. It also says which copies are behind
// GitHub. It only reads.
package status

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/ghx"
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
	// Instances are the hub's instances, to list those whose folder is
	// gone.
	Instances map[string]hub.Instance
	// Strands are the strands to report; every strand when empty.
	Strands []strand.Strand
	// Now gives the report time; time.Now when nil.
	Now func() time.Time
	// GitHub answers whether the copies are up to date and the units' setup
	// there works; nil leaves both checks out.
	GitHub GitHub
}

// Result is the report plus warnings for standard error.
type Result struct {
	Report   Report
	Warnings []string
}

// Report is the status report.
type Report struct {
	Root       string              `yaml:"root" json:"root"`
	StatusAt   string              `yaml:"status_at" json:"status_at"`
	Strands    []string            `yaml:"strands" json:"strands"`
	ByInstance map[string]Instance `yaml:"by_instance" json:"by_instance"`
	// New maps projects under the root with no instance file to their
	// path; Missing, the hub's instances whose folder is gone.
	New      map[string]string       `yaml:"new" json:"new"`
	Missing  map[string]string       `yaml:"missing" json:"missing"`
	ByStrand map[string]StrandReport `yaml:"by_strand" json:"by_strand"`
}

// Instance is one instance's entry. A strand with nothing to report is nil.
type Instance struct {
	Path   string `yaml:"path" json:"path"`
	GitHub string `yaml:"github" json:"github"`
	// Copy is nil for an instance that is not on GitHub.
	Copy       *Copy                      `yaml:"copy,omitempty" json:"copy,omitempty"`
	Components map[string]ComponentInfo   `yaml:"components" json:"components"`
	Strands    map[string]*InstanceStrand `yaml:"strands" json:"strands"`
}

// ComponentInfo is what groups a component: its languages and function.
type ComponentInfo struct {
	Languages []string `yaml:"languages,flow" json:"languages"`
	Function  string   `yaml:"function" json:"function"`
}

// InstanceStrand is one strand's files in an instance, by component.
type InstanceStrand struct {
	// LastCommit is the newest last_commit of the strand's files.
	LastCommit string `yaml:"last_commit" json:"last_commit"`
	// MissingUnits lists, by component, the units the hub has
	// versions of and the component should have. It is not part of
	// Component because a component without strand files has no entry.
	MissingUnits map[string][]string `yaml:"missing_units,omitempty" json:"missing_units,omitempty"`
	// NotNeeded lists, by component, the units and required targets the
	// instance declares it does without, and does not have.
	NotNeeded map[string][]string `yaml:"not_needed,omitempty" json:"not_needed,omitempty"`
	// Lacks lists, by file, what the repository's own files lack for the
	// units it has to be used, such as an import.
	Lacks map[string][]string `yaml:"lacks,omitempty" json:"lacks,omitempty"`
	// Broken says, by file, what is wrong with the markers of a block.
	Broken map[string]string `yaml:"broken,omitempty" json:"broken,omitempty"`
	// MissingDocuments are the documents that the repository should have and
	// lacks, and Unwritten the files that are still as frip started them.
	MissingDocuments []string             `yaml:"missing_documents,omitempty" json:"missing_documents,omitempty"`
	Unwritten        []string             `yaml:"unwritten,omitempty" json:"unwritten,omitempty"`
	Components       map[string]Component `yaml:"components" json:"components"`
}

// Component is one component's files for a strand, keyed by path relative
// to the component. Targets and Missing are set for strands made of items,
// Units for strands with units.
type Component struct {
	Files   map[string]File   `yaml:"files" json:"files"`
	Units   map[string]Unit   `yaml:"units,omitempty" json:"units,omitempty"`
	Targets map[string]Target `yaml:"targets,omitempty" json:"targets,omitempty"`
	// Overrides maps a target the component defines itself to the shared
	// include that also defines it.
	Overrides map[string]string `yaml:"overrides,omitempty" json:"overrides,omitempty"`
	Missing   []string          `yaml:"missing,omitempty" json:"missing,omitempty"`
}

// File is a strand file. LastCommit is "" when git has no commit for it.
type File struct {
	LastCommit  string `yaml:"last_commit" json:"last_commit"`
	Fingerprint string `yaml:"fingerprint" json:"fingerprint"`
}

// Unit is a unit, such as a shared include, with its version state. The
// fingerprint covers all its files.
type Unit struct {
	Key         string  `yaml:"unit" json:"unit"`
	Fingerprint string  `yaml:"fingerprint" json:"fingerprint"`
	Version     Version `yaml:"version" json:"version"`
	// Setup is set for a unit that needs something on GitHub to work.
	Setup *Setup `yaml:"setup,omitempty" json:"setup,omitempty"`
}

// Target is an item of a strand file: kind is shared, required or local.
type Target struct {
	File        string `yaml:"file" json:"file"`
	Kind        string `yaml:"kind" json:"kind"`
	Fingerprint string `yaml:"fingerprint" json:"fingerprint"`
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
	// StateOwn is a file that frip never replaces and that is not recorded.
	StateOwn = "own"
)

// versionState compares an include's fingerprint with its unit's versions
// and the component's synced entry.
func versionState(unit hub.Unit, synced instance.Synced, hasSynced bool, fp string) Version {
	latest := unit.Latest()
	switch {
	case latest == 0:
		return Version{State: StateUntracked}
	case !hasSynced:
		return Version{State: StateUnsynced, Latest: latest}
	case unit.Versions[synced.Version].Fingerprint != fp:
		return Version{State: StateModified, Synced: synced.Version, Latest: latest}
	case synced.Version < latest:
		return Version{State: StateBehind, Synced: synced.Version, Latest: latest}
	default:
		return Version{State: StateCurrent, Synced: synced.Version, Latest: latest}
	}
}

// Target kinds.
const (
	KindShared   = "shared"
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

// Write renders a Report or a Summary to w in format ("yaml" or "json").
func Write(w io.Writer, v any, format string) error {
	if err := report.ValidateFormat(format); err != nil {
		return err
	}
	switch rep := v.(type) {
	case Report:
		rep.Strands = orEmpty(rep.Strands)
		rep.ByInstance = mapOrEmpty(rep.ByInstance)
		rep.New, rep.Missing = mapOrEmpty(rep.New), mapOrEmpty(rep.Missing)
		rep.ByStrand = mapOrEmpty(rep.ByStrand)
		v = rep
	case Summary:
		rep.Strands = orEmpty(rep.Strands)
		rep.ByInstance = mapOrEmpty(rep.ByInstance)
		rep.New, rep.Missing = mapOrEmpty(rep.New), mapOrEmpty(rep.Missing)
		rep.ByStrand = mapOrEmpty(rep.ByStrand)
		v = rep
	}
	return report.Encode(w, v, format)
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func mapOrEmpty[V any](m map[string]V) map[string]V {
	if m == nil {
		return map[string]V{}
	}
	return m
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
		New:        map[string]string{},
		Missing:    map[string]string{},
		ByStrand:   map[string]StrandReport{},
	}}
	if !insideInstance(sc, opts.Cwd) {
		for name, p := range sc.Report.ByProject {
			if p.Status != scan.StatusKnown {
				res.Report.New[name] = p.Path
			}
		}
		for name, in := range opts.Instances {
			if !within(in.Path, opts.Root) {
				continue
			}
			if _, err := os.Stat(in.Path); err != nil {
				res.Report.Missing[name] = in.Path
			}
		}
	}
	b := builder{ctx: ctx, git: opts.Git, units: opts.Units, hub: hub.Hub{Instances: opts.Instances}, groups: map[string]map[string]*groupAcc{}}
	workflows := map[string]ownWorkflows{}
	branches := map[string]string{}
	for _, name := range instances(sc, opts.Cwd) {
		p := sc.Report.ByProject[name]
		branches[name] = p.Branch
		inst, _ := instance.Load(p.Path) // scan already reported its warnings
		b.inst = inst
		in := scan.Located{Name: b.hub.NameOf(p.Path), Components: p.Components, Files: sc.Files[name]}
		b.repository = in.Repository(func(f string) string { return readIn(p.Path, ".", f) }, inst.Synced["."], opts.Units)
		entry := Instance{Path: p.Path, GitHub: p.GitHub, Components: componentInfo(p.Components), Strands: map[string]*InstanceStrand{}}
		for _, s := range strands {
			is := b.instanceStrand(name, p, sc.Files[name], sc.HasGit[name], s)
			entry.Strands[s.Name()] = is
			if opts.GitHub != nil && needsSetup(s, is) {
				own, warnings := readWorkflows(name, p.Path, sc.Files[name], inst.NotRequired)
				workflows[name] = own
				b.warnings = append(b.warnings, warnings...)
			}
		}
		res.Report.ByInstance[name] = entry
	}
	for _, s := range strands {
		res.Report.ByStrand[s.Name()] = b.strandReport(s, res.Report.ByInstance)
	}
	res.Warnings = append(res.Warnings, b.warnings...)
	if opts.GitHub != nil {
		gh := &rememberRepository{GitHub: opts.GitHub, asked: map[string]func() (ghx.Repository, error){}}
		copies := checkCopies(ctx, gh, opts.Git, res.Report.ByInstance, branches)
		setups := checkSetups(ctx, gh, strands, res.Report.ByInstance, workflows)
		res.Warnings = append(res.Warnings, uncheckedWarnings(copies, setups)...)
	}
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

// insideInstance reports whether cwd is inside a known project.
func insideInstance(sc scan.Result, cwd string) bool {
	for _, p := range sc.Report.ByProject {
		if cwd != "" && p.Status == scan.StatusKnown && within(cwd, p.Path) {
			return true
		}
	}
	return false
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
	ctx   context.Context
	git   *gitx.Runner
	units map[string]hub.Unit
	hub   hub.Hub       // only its instances
	inst  instance.File // the current instance's
	// repository is what the current instance's computed blocks depend on.
	repository strand.Repository
	warnings   []string
	// groups is keyed by strand name, then group key.
	groups map[string]map[string]*groupAcc
}

type groupAcc struct {
	files   map[string]map[string]*Variant
	targets map[string]map[string]*Variant
	missing map[string][]string
}

func (b *builder) instanceStrand(name string, p report.Project, files []string, hasGit bool, s strand.Strand) *InstanceStrand {
	byComp, owned := map[string][]string{}, map[string][]string{}
	var all []string
	for _, f := range files {
		comp := scan.Owner(f, p.Components)
		owned[comp] = append(owned[comp], relTo(comp, f))
		if !s.Includes(f) {
			continue
		}
		byComp[comp] = append(byComp[comp], f)
		all = append(all, f)
	}
	wide := strand.RepositoryWide(s)
	if uz, ok := s.(strand.Unitizer); ok && wide {
		owned = map[string][]string{".": files}
		if len(uz.Units(files, stack.Languages())) > 0 && byComp["."] == nil {
			byComp["."] = []string{} // every file is a component's, the unit is not
		}
	}
	readTop := func(f string) string { return readIn(p.Path, ".", f) }
	broken := strand.Broken(s, owned["."], readTop)
	for comp := range owned {
		owned[comp] = strand.Held(s, comp, owned[comp], readTop)
	}
	dates := map[string]string{}
	if hasGit && len(all) > 0 {
		d, err := b.git.LastCommits(b.ctx, p.Path, all)
		if err != nil {
			b.warnings = append(b.warnings, fmt.Sprintf("%s: commit dates: %v", name, err))
		} else {
			dates = d
		}
	}
	out := &InstanceStrand{Components: map[string]Component{}, Broken: broken}
	for comp, paths := range byComp {
		sort.Strings(paths)
		info, ok := p.Components[comp]
		if !ok {
			info = noComponent
		}
		c := b.component(name, p.Path, comp, info, paths, dates, s, owned)
		for _, f := range c.Files {
			out.LastCommit = max(out.LastCommit, f.LastCommit)
		}
		out.Components[comp] = c
	}
	out.NotNeeded = b.notNeeded(name, s, out.Components)
	places := map[string]strand.Place{".": {}}
	if wide {
		places["."] = strand.Place{
			Languages: report.Languages(p.Components), Functions: report.Functions(p.Components),
			MacOSJob: strand.HasMacOSJob(workflowTexts(p.Path, files)),
		}
	} else {
		for comp, info := range p.Components {
			places[comp] = strand.Place{Languages: info.Languages, Functions: []string{info.Function}}
		}
	}
	if w, ok := s.(strand.Wirer); ok {
		out.Lacks = map[string][]string{}
		for comp, place := range places {
			addLacks(out.Lacks, p.Path, comp, w, strand.Used(s, place, sortedKeys(out.Components[comp].Units)))
		}
	}
	// Includes are of use only to a component whose files can name them.
	if _, includes := s.(strand.Includer); !includes || len(all) > 0 {
		out.MissingUnits = b.missingUnits(s, places, owned)
	}
	if d, ok := s.(strand.Documenter); ok {
		b.addDocuments(out, name, d.Documents(places["."], readTop))
	}
	if len(all) == 0 && len(out.MissingUnits) == 0 && len(out.NotNeeded) == 0 && len(out.MissingDocuments) == 0 {
		return nil
	}
	return out
}

// addDocuments adds to out what is wrong with the documents of inst.
func (b *builder) addDocuments(out *InstanceStrand, inst string, docs strand.Documents) {
	out.MissingDocuments, out.Unwritten = docs.Missing, docs.Unwritten
	if len(docs.Unlinked) > 0 {
		links := make([]string, 0, len(docs.Unlinked))
		for _, f := range docs.Unlinked {
			links = append(links, "a link to "+f)
		}
		out.Lacks = map[string][]string{"README.md": links}
	}
	for _, name := range docs.NeedLess {
		b.warnings = append(b.warnings, fmt.Sprintf("%s/.: docs/%s is declared as not needed but is there", inst, name))
	}
	out.NotNeeded["."] = slices.DeleteFunc(out.NotNeeded["."], func(n string) bool { return slices.Contains(docs.NeedLess, n) })
	if len(out.NotNeeded["."]) == 0 {
		delete(out.NotNeeded, ".")
	}
}

// notNeeded lists, by component, the strand's units and required targets the
// instance declares as not needed. One the component has is a warning instead.
func (b *builder) notNeeded(inst string, s strand.Strand, have map[string]Component) map[string][]string {
	out := map[string][]string{}
	for _, comp := range sortedKeys(b.inst.NotNeeded) {
		keys := slices.Clone(b.inst.NotNeeded[comp])
		slices.Sort(keys)
		for _, key := range slices.Compact(keys) {
			name, ok := strings.CutPrefix(key, s.Name()+"/")
			if !ok || !strand.IsUnitKey(key, stack.Languages()) && !strand.IsRequiredKey(key) {
				continue
			}
			_, unit := have[comp].Units[name]
			_, target := have[comp].Targets[name]
			if unit || target && strand.IsRequiredKey(key) {
				b.warnings = append(b.warnings, fmt.Sprintf("%s/%s: %s is declared as not needed but is there", inst, comp, key))
				continue
			}
			out[comp] = append(out[comp], name)
		}
	}
	return out
}

// addLacks adds to out, by path in dir, what the files of the component comp
// lack for units to be used.
func addLacks(out map[string][]string, dir, comp string, w strand.Wirer, units []string) {
	for _, g := range w.Gaps(units, func(file string) string { return readIn(dir, comp, file) }) {
		out[path.Join(comp, g.File)] = g.Missing
	}
}

// readIn is the text of file, a path in the component comp of dir.
func readIn(dir, comp, file string) string {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(comp), filepath.FromSlash(file)))
	if err != nil {
		return "" // not there, or the warning about it is there already
	}
	return string(data)
}

// missingUnits lists, for each component in places, the units it should have
// and lacks.
func (b *builder) missingUnits(s strand.Strand, places map[string]strand.Place, owned map[string][]string) map[string][]string {
	for comp, p := range places {
		p.Files, p.NotNeeded = owned[comp], b.inst.NotNeeded[comp]
		places[comp] = p
	}
	return strand.Missing(s, places, stack.Languages(), func(key string) bool {
		if bl, ok := strand.BlockOf(s, strings.TrimPrefix(key, s.Name()+"/")); ok && bl.Computed() {
			return bl.Text(b.repository) != ""
		}
		return b.units[key].Latest() > 0
	})
}

// unitsOf reports the units among a component's files.
func (b *builder) unitsOf(dir, comp string, s strand.Strand, uz strand.Unitizer, files []string) map[string]Unit {
	out := map[string]Unit{}
	for _, u := range uz.Units(files, stack.Languages()) {
		content := map[string][]byte{}
		broken := false
		for _, f := range u.Files {
			data, err := gitx.ReadFile(filepath.Join(dir, filepath.FromSlash(comp), filepath.FromSlash(f)))
			if err != nil {
				continue // deleted: the fingerprint shows the unit without it
			}
			if data, err = u.Of(data); err != nil {
				broken = true
			}
			content[u.Rel(f)] = data
		}
		if broken {
			continue // reported by file
		}
		key, fp := strand.UnitKey(s, u.Name), fingerprint.OfFiles(content)
		sy, has := b.inst.Synced[comp][key]
		version := versionState(b.units[key], sy, has, fp)
		if !has && strand.KeepsOwn(s, u.Name) {
			version = Version{State: StateOwn}
		}
		if bl, ok := strand.BlockOf(s, u.Name); ok && bl.Computed() {
			version = Version{State: StateCurrent}
			if fingerprint.OfFiles(map[string][]byte{u.Rel(bl.File): []byte(bl.Text(b.repository))}) != fp {
				version.State = StateBehind
			}
		}
		out[u.Name] = Unit{Key: key, Fingerprint: fp, Version: version}
	}
	return out
}

// targets gathers a component's targets from its files. Shared includes
// have to be added first.
type targets struct {
	byName map[string]Target
	// from maps a target to the shared include that defines it, also when
	// it is overridden.
	from      map[string]string
	overrides map[string]string
}

// add records item it of file; include is the name of the shared include
// file is, or "". The first definition is kept, except that the component's
// own replaces a shared one. It returns a warning, or "".
func (t targets) add(it strand.Item, file, include string) string {
	from := t.from[it.Name]
	if include == "" && from != "" && it.Addition {
		return ""
	}
	prev, dup := t.byName[it.Name]
	overrides := include == "" && prev.Kind == KindShared
	if dup && !overrides {
		return fmt.Sprintf("target %s is defined in %s and %s; using %s", it.Name, prev.File, file, prev.File)
	}
	kind := KindLocal
	if include != "" {
		kind = KindShared
		t.from[it.Name] = include
	}
	if overrides {
		t.overrides[it.Name] = from
	}
	t.byName[it.Name] = Target{File: file, Kind: kind, Fingerprint: fingerprint.Of(it.Text)}
	return ""
}

func relTo(comp, f string) string {
	if comp == "." {
		return f
	}
	return strings.TrimPrefix(f, comp+"/")
}

func (b *builder) component(inst, dir, comp string, info report.Component, paths []string, dates map[string]string, s strand.Strand, owned map[string][]string) Component {
	acc := b.group(s.Name(), groupKey(info))
	member := inst + "/" + comp
	c := Component{Files: map[string]File{}}
	includeOf := map[string]string{} // main file -> include name
	if uz, ok := s.(strand.Unitizer); ok {
		c.Units = b.unitsOf(dir, comp, s, uz, owned[comp])
		for _, u := range uz.Units(owned[comp], stack.Languages()) {
			includeOf[u.Main] = u.Name
		}
	}
	itemizer, items := s.(strand.Itemizer)
	found := targets{byName: map[string]Target{}, from: map[string]string{}, overrides: map[string]string{}}
	content := map[string]string{}
	read := gitx.ReadFile
	if items {
		read = os.ReadFile // the items are in the file a link leads to
	}
	for _, f := range paths {
		data, err := read(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			b.warnings = append(b.warnings, fmt.Sprintf("%s: %s: %v", inst, f, err))
			continue
		}
		rel := relTo(comp, f)
		file := File{LastCommit: dates[f], Fingerprint: fingerprint.Of(data)}
		c.Files[rel] = file
		add(acc.files, rel, file.Fingerprint, file.LastCommit, member)
		content[rel] = string(data)
	}
	if !items {
		return c
	}
	addItems := func(content, file, include string) {
		for _, it := range itemizer.Items(content) {
			if w := found.add(it, file, include); w != "" {
				b.warnings = append(b.warnings, member+": "+w)
			}
		}
	}
	addOwn := func(shared bool) {
		for _, f := range paths {
			rel := relTo(comp, f)
			if (includeOf[rel] != "") == shared {
				addItems(content[rel], rel, includeOf[rel])
			}
		}
	}
	addOwn(true)
	for _, inc := range includesAbove(dir, comp, s, content, owned) {
		addItems(inc.content, inc.file, inc.name)
	}
	addOwn(false)
	c.Targets, c.Overrides = found.byName, found.overrides
	req, ok := s.(strand.Requirer)
	if !ok {
		return c
	}
	c.Missing = []string{}
	for _, name := range req.Required(info.Languages, info.Function) {
		t, ok := c.Targets[name]
		if !ok && slices.Contains(b.inst.NotNeeded[comp], strand.UnitKey(s, name)) {
			continue
		}
		if !ok {
			c.Missing = append(c.Missing, name)
			acc.missing[name] = append(acc.missing[name], member)
			continue
		}
		if t.Kind == KindLocal {
			t.Kind = KindRequired
			c.Targets[name] = t
		}
		add(acc.targets, name, t.Fingerprint, dates[path.Join(comp, t.File)], member)
	}
	return c
}

// include is a shared include of a folder above a component; file is its path
// from the component.
type include struct{ name, file, content string }

// includesAbove reads the shared includes of the folders above comp that
// content, the component's files, includes. The nearest folder comes first.
func includesAbove(dir, comp string, s strand.Strand, content map[string]string, owned map[string][]string) []include {
	uz, isUnitizer := s.(strand.Unitizer)
	includer, ok := s.(strand.Includer)
	if !ok || !isUnitizer {
		return nil
	}
	files := slices.Collect(maps.Values(content))
	var out []include
	up := ""
	for d := comp; d != "."; {
		d, up = path.Dir(d), up+"../"
		for _, u := range uz.Units(owned[d], stack.Languages()) {
			file := up + u.Main
			if !slices.ContainsFunc(files, func(c string) bool { return includer.Included(c, file) }) {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path.Join(comp, file))))
			if err != nil {
				continue // the component that holds it has the warning
			}
			out = append(out, include{name: u.Name, file: file, content: string(data)})
		}
	}
	return out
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
		if is := in.Strands[s.Name()]; is == nil || len(is.Components) == 0 {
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
