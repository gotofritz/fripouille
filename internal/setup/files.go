package setup

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

const mergesItself = "it merges by itself when its required checks pass"

// filesPlanner plans the branch with the units that components lack and the
// first version of the files that are their own.
type filesPlanner struct {
	opts Options
	uz   strand.Unitizer
	hub  hub.Hub
	in   scan.Located
	inst instance.File
	// comps are the components to set up, the outer folders first.
	comps []string
	// names are the units to set up, and notStored those asked for that the
	// store lacks.
	names, notStored []string
	// from is where the pull request starts from; nil for a local branch.
	from *pulls.Start
	// before is what the strands planned before this one put on the branch, by
	// file; nil deletes. In a repository that is not made yet, unmade, it is all
	// there is.
	before map[string][]byte
	unmade bool

	files map[string][]byte // what the branch changes; nil deletes
	first []string          // starters among them
	// blocks are the files among them that are the repository's own and that
	// get a block of shared lines.
	blocks []string
	// reworked are the blocks there already that frip works out again, by file.
	reworked map[string]string
	// yml is the instance file on the branch, and without the one that declares
	// the units as not needed instead.
	yml, without []byte
	// keys are the units added, and versions the same with their versions.
	keys, versions []placed
	leave          []Manual
}

// placed is a unit in the component that gets it.
type placed struct{ comp, unit string }

func (u placed) String() string {
	if u.comp == "." {
		return u.unit
	}
	return u.unit + " in " + u.comp
}

// inWords lists units by component: "a and b, and c in server".
func inWords(units []placed) string {
	var parts []string
	for i := 0; i < len(units); {
		comp := units[i].comp
		var names []string
		for ; i < len(units) && units[i].comp == comp; i++ {
			names = append(names, units[i].unit)
		}
		parts = append(parts, placed{comp: comp, unit: and(names)}.String())
	}
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	last := len(parts) - 1
	return strings.Join(parts[:last], ", ") + ", and " + parts[last]
}

// plan adds to p the step that makes the branch, when there is something to
// put on it, and what is left to the user.
func (f *filesPlanner) plan(ctx context.Context, p *Plan) error {
	branch := "frip/setup"
	if f.opts.Strand != nil {
		branch += "-" + f.opts.Strand.Name()
	}
	if named := path.Clean(filepath.ToSlash(f.opts.Component)); named != "." {
		branch += "-" + strings.ReplaceAll(named, "/", "-")
	}
	branchExists := false
	if f.from == nil { // the name of a pull request's branch has a number
		_, err := f.opts.Git.Run(ctx, f.in.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+branch)
		branchExists = err == nil
	}

	if branchExists && len(f.files) > 0 {
		p.Notes = append(p.Notes, fmt.Sprintf("the branch %s has the files already: merge it, or delete it to start again", branch))
		return nil
	}
	p.Leave = append(p.Leave, f.leave...)
	if len(f.files) == 0 {
		return nil
	}
	step, err := f.step(ctx, branch)
	p.Steps = append(p.Steps, step)
	if err == nil && f.from != nil {
		p.Brief = f.brief(step)
		if len(f.keys) > 0 {
			p.without = f.withoutStep(branch)
			p.withoutBrief = fmt.Sprintf("records %s as not needed", inWords(f.keys))
		}
	}
	return err
}

// fill works out what the strand puts on the branch. settings are the
// repository's on GitHub, for the strand that needs them.
func (f *filesPlanner) fill(ctx context.Context, p *Plan, settings *strand.Settings) error {
	f.files = map[string][]byte{}
	committed, err := f.allCommitted(ctx)
	if err != nil {
		return err
	}
	if f.yml, err = f.fileAt(ctx, instance.FileName); err != nil {
		return err
	}
	f.without = f.yml
	var computed []string
	for _, comp := range f.comps {
		last, err := f.component(ctx, p, comp, committed, settings)
		if err != nil {
			return err
		}
		computed = append(computed, last...)
	}
	if err := f.addAllComputed(ctx, computed); err != nil {
		return err
	}
	return f.rework(ctx)
}

// component puts on the branch what comp lacks. committed are the files in the
// commit the branch starts from. It returns the units that frip works out,
// which come after every component.
func (f *filesPlanner) component(ctx context.Context, p *Plan, comp string, committed []string, settings *strand.Settings) (computed []string, err error) {
	wide := strand.RepositoryWide(f.opts.Strand)
	owned := f.in.Files
	if !wide {
		owned = f.owned(ctx, comp)
	}
	names, unrecorded := f.missing(ctx, p, comp, owned)
	units := map[string]string{} // the component's, main file's text by name
	for _, u := range f.uz.Units(owned, stack.Languages()) {
		units[u.Name] = f.read(ctx, path.Join(comp, u.Main))
	}
	names = slices.DeleteFunc(names, func(n string) bool {
		if !strand.Computed(f.opts.Strand, n) {
			return false
		}
		computed = append(computed, n)
		return true
	})
	names, blocks, err := f.addBlocks(ctx, names)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(names); i++ {
		name := names[i]
		key := strand.UnitKey(f.opts.Strand, name)
		n := f.hub.Units[key].Latest()
		version, err := f.opts.Store.Verified(f.hub, key, n)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if f.yml, err = instance.WithSynced(f.yml, comp, key, instance.Synced{Version: n, Path: path.Join(comp, f.uz.Main(name))}); err != nil {
			return nil, err
		}
		if units[name] = ""; !blocks[name] {
			units[name] = f.add(comp, name, version, committed)
		}
		if err := f.added(placed{comp, key}, fmt.Sprintf(" version %d", n)); err != nil {
			return nil, err
		}
		if wide && i == len(names)-1 { // a workflow among them can call for another unit
			names = append(names, f.calledFor(ctx, comp, names)...)
		}
	}
	if len(names) > 0 {
		f.files[instance.FileName] = f.yml
	}
	settingsUnit := func(n string) bool { return needsOutside(f.opts.Strand, n) }
	wirer, isWirer := f.opts.Strand.(strand.Wirer)
	docs, isDocumenter := f.opts.Strand.(strand.Documenter)
	var leave []Manual
	switch {
	case f.includes():
		leave = f.makefileStarter(ctx, comp, owned, units, len(names) > 0)
	case isWirer:
		used := strand.Used(f.opts.Strand, f.places(ctx, comp)[comp], sortedKeys(units))
		starting := used
		if !wide {
			starting = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return slices.Contains(unrecorded, n) })
		}
		leave = f.wiringStarters(ctx, comp, wirer, used, starting)
	case isDocumenter:
		leave = f.documents(ctx, docs, unrecorded)
	case settings != nil && !slices.ContainsFunc(unrecorded, settingsUnit):
		leave = f.settingsStarter(ctx, *settings, slices.ContainsFunc(names, settingsUnit))
	}
	f.leave = append(f.leave, leave...)
	return computed, nil
}

// added records that the branch has the unit u. version is " version 1", or ""
// for one without versions.
func (f *filesPlanner) added(u placed, version string) error {
	return f.record(u, placed{u.comp, u.unit + version})
}

// record is added for a unit with its version, as in versions.
func (f *filesPlanner) record(u, versioned placed) (err error) {
	at := 0 // after the others of its component
	for i, k := range f.keys {
		if k.comp == u.comp {
			at = i + 1
		}
	}
	if u.comp != "." && at == 0 {
		at = len(f.keys)
	}
	f.keys = slices.Insert(f.keys, at, u)
	f.versions = slices.Insert(f.versions, at, versioned)
	f.without, err = instance.WithNotNeeded(f.without, u.comp, u.unit)
	return err
}

// addAllComputed adds the units called names, which frip works out for the
// rest of the branch.
func (f *filesPlanner) addAllComputed(ctx context.Context, names []string) error {
	for _, name := range names {
		if !f.addComputed(ctx, name) {
			continue
		}
		if err := f.added(placed{".", strand.UnitKey(f.opts.Strand, name)}, ""); err != nil {
			return err
		}
	}
	return nil
}

// rework works out again, once the rest is on the branch, the blocks that are
// there, of any strand. The branch is never for them alone.
func (f *filesPlanner) rework(ctx context.Context) error {
	if len(f.files) == 0 {
		return nil
	}
	blocks, err := scan.Rework(f.planned(ctx), func() (strand.Repository, error) { return f.repository(ctx), nil })
	f.reworked = map[string]string{}
	for _, b := range blocks {
		if b.Err == nil { // status reports broken markers
			f.files[b.File], f.reworked[b.File] = b.Content, b.Key
		}
	}
	return err
}

// again names the blocks that are worked out again.
func (f *filesPlanner) again() string {
	var keys []string
	for _, file := range sortedKeys(f.reworked) {
		keys = append(keys, f.reworked[file])
	}
	return and(keys)
}

// brief says what step does in a few words.
func (f *filesPlanner) brief(step Step) string {
	text := "adds a first " + and(f.first)
	if len(f.keys) > 0 {
		text = "adds " + inWords(f.keys)
	}
	switch len(step.changed) {
	case 0:
	case 1:
		text += ", replacing " + step.changed[0]
	default:
		text += fmt.Sprintf(", replacing %d files", len(step.changed))
	}
	if len(f.reworked) > 0 {
		text += ", and works out " + f.again() + " again"
	}
	return text
}

// subject is a commit's: what verb is done to, or count when that is too long.
func (f *filesPlanner) subject(verb, what, count string) string {
	start := fmt.Sprintf("chore: %s: %s ", command(f.opts.Strand), verb)
	return pulls.Subject(start+what, start+count)
}

// withoutStep opens a pull request that only declares, in the instance file,
// the units as not needed.
func (f *filesPlanner) withoutStep(branch string) *Step {
	keys := inWords(f.keys)
	c := pulls.Change{
		Start: *f.from, Name: f.from.Repo, Dir: f.in.Dir, Files: map[string][]byte{instance.FileName: f.without}, Branch: branch + "-",
		Title: f.subject("do without", keys, pulls.Count(len(f.keys), "unit")),
		Body: fmt.Sprintf("From `%s`:\n\n- records %s as not needed, in `%s`\n\nfrip then stops offering it here. Delete the entry to change your mind.\n",
			command(f.opts.Strand), keys, instance.FileName),
	}
	return &Step{
		Text:    fmt.Sprintf("record %s as not needed in a pull request", keys),
		Details: []string{mergesItself},
		open:    func(ctx context.Context) (pulls.Pull, error) { return pulls.Open(ctx, *f.opts.Pulls, c) },
	}
}

// includes reports whether the units are ones that a Makefile includes. What
// is there and not recorded may then hold targets of the component's own.
func (f *filesPlanner) includes() bool {
	_, ok := f.opts.Strand.(strand.Includer)
	return ok
}

// places are the components as they are on the branch, as far as missing units
// of comp go.
func (f *filesPlanner) places(ctx context.Context, comp string) map[string]strand.Place {
	if strand.RepositoryWide(f.opts.Strand) {
		return map[string]strand.Place{".": {Languages: report.Languages(f.in.Components), Files: f.in.Files, MacOSJob: strand.HasMacOSJob(f.workflows(ctx, f.onBranch().Files)), Tags: report.Tags(f.in.Components)}}
	}
	places := map[string]strand.Place{".": {Files: f.owned(ctx, ".")}}
	for c, found := range f.in.Components {
		places[c] = strand.Place{Languages: found.Languages, Tags: found.Tags, Files: f.owned(ctx, c)}
	}
	place := places[comp]
	if f.includes() && strand.MakefileAmong(place.Files) == "" && f.startsMakefile(place) {
		place.Files = append(slices.Clone(place.Files), "Makefile") // it is about to have one
	}
	places[comp] = place
	return places
}

// startsMakefile reports whether a component without a Makefile gets one: the
// user named it, or the store has an include for its code.
func (f *filesPlanner) startsMakefile(p strand.Place) bool {
	return f.opts.Component != "" || slices.ContainsFunc(p.Languages, func(l string) bool { return stored(f.opts.Strand, l, f.hub) })
}

// lacks lists the units comp should have and does not.
func (f *filesPlanner) lacks(ctx context.Context, comp string) []string {
	return strand.Missing(f.opts.Strand, f.places(ctx, comp), stack.Languages(), func(string) bool { return true })[comp]
}

// calledFor lists the units that comp lacks now that the branch has names.
func (f *filesPlanner) calledFor(ctx context.Context, comp string, names []string) []string {
	return slices.DeleteFunc(f.lacks(ctx, comp), func(n string) bool {
		return slices.Contains(names, n) || !slices.Contains(f.names, n) || f.notNeeded(comp, n) || strand.Computed(f.opts.Strand, n)
	})
}

// notNeeded reports whether comp does without the unit called name on purpose.
func (f *filesPlanner) notNeeded(comp, name string) bool {
	return slices.Contains(f.inst.NotNeeded[comp], strand.UnitKey(f.opts.Strand, name))
}

// missing lists the units to add to comp, and those among them that are there
// but not recorded, and notes the ones left alone.
func (f *filesPlanner) missing(ctx context.Context, p *Plan, comp string, owned []string) (names, unrecorded []string) {
	note := func(format string, args ...any) {
		if n := fmt.Sprintf(format, args...); !slices.Contains(p.Notes, n) {
			p.Notes = append(p.Notes, n)
		}
	}
	lacks := f.lacks(ctx, comp)
	for _, name := range f.names {
		if f.notNeeded(comp, name) && (strand.RepositoryWide(f.opts.Strand) || slices.Contains(lacks, name)) {
			in := ""
			if comp != "." {
				in = " in " + comp
			}
			note("%s is declared as not needed%s: left out", strand.UnitKey(f.opts.Strand, name), in)
		}
	}
	for _, name := range lacks {
		switch {
		case f.notNeeded(comp, name):
		case strand.Computed(f.opts.Strand, name) && !f.needsComputed(ctx, name):
		case slices.Contains(f.names, name):
			names = append(names, name)
		case slices.Contains(f.notStored, name) && (comp == "." || f.opts.Component != ""):
			note("%s", notStored(f.opts.Strand, name))
		}
	}
	for _, u := range f.uz.Units(owned, stack.Languages()) {
		key := strand.UnitKey(f.opts.Strand, u.Name)
		_, recorded := f.inst.Synced[comp][key]
		wanted := slices.Contains(f.names, u.Name) && !f.notNeeded(comp, u.Name)
		switch {
		case u.Block != "" && f.broken(ctx, u) != nil:
			if wanted {
				note("%v: left alone", f.broken(ctx, u))
			}
		case strand.Computed(f.opts.Strand, u.Name): // frip update keeps it right
		case !recorded && strand.KeepsOwn(f.opts.Strand, u.Name):
			if f.opts.Unit == u.Name {
				note("%s is the repository's own: left alone, frip never replaces a licence", u.Main)
			}
		case recorded || !wanted && !slices.Contains(f.notStored, u.Name):
		case wanted && !f.includes():
			names, unrecorded = append(names, u.Name), append(unrecorded, u.Name)
		default:
			note("%s is there but not recorded: left alone; %s records it", key, adoptCommand(f.opts.Strand, u.Name, comp))
		}
	}
	sort.Strings(names)
	return names, unrecorded
}

// add puts a unit's files on the branch in comp, in place of any at its paths,
// and returns the text of its main file.
func (f *filesPlanner) add(comp, name string, version map[string][]byte, committed []string) string {
	// With all its files there, the unit knows its base folder and scope.
	unit := f.uz.Units([]string{f.uz.Main(name)}, stack.Languages())[0]
	folder := path.Join(comp, unit.Base)
	for p, content := range version {
		f.files[path.Join(folder, p)] = content
	}
	for _, old := range committed {
		rel, inside := old, true
		if comp != "." {
			rel, inside = strings.CutPrefix(old, comp+"/")
		}
		if _, kept := f.files[old]; !kept && inside && unit.Holds(rel) {
			f.files[old] = nil // it would make the unit differ from its version
		}
	}
	return string(version[unit.Rel(unit.Main)])
}

// owned are comp's files as they are on the branch, without those that lack the
// block of a unit.
func (f *filesPlanner) owned(ctx context.Context, comp string) []string {
	return strand.Held(f.opts.Strand, comp, f.onBranch().Owned(comp), func(p string) string { return f.committed(ctx, path.Join(comp, p)) })
}

// broken is what is wrong with the markers of the block u.
func (f *filesPlanner) broken(ctx context.Context, u strand.Unit) error {
	_, err := u.Of([]byte(f.committed(ctx, u.Main)))
	return err
}

// addBlocks puts the blocks among names on the branch, each in the file as it
// is in the commit the branch starts from. It returns names without those that
// have no place in their file, and which ones are blocks.
func (f *filesPlanner) addBlocks(ctx context.Context, names []string) (added []string, blocks map[string]bool, err error) {
	blocks = map[string]bool{}
	for _, name := range names {
		b, ok := strand.BlockOf(f.opts.Strand, name)
		if !ok {
			added = append(added, name)
			continue
		}
		key := strand.UnitKey(f.opts.Strand, name)
		version, err := f.opts.Store.Verified(f.hub, key, f.hub.Units[key].Latest())
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key, err)
		}
		text, old := string(version[b.File]), f.committed(ctx, b.File)
		content, placed := b.Put(old, text)
		if unit := f.uz.Units([]string{b.File}, stack.Languages())[0]; len(strand.Held(f.opts.Strand, ".", unit.Files, func(string) string { return old })) > 0 {
			content, placed = string(unit.In([]byte(old), []byte(text))), true
		}
		if !placed {
			f.leave = append(f.leave, f.noPlace(b, text))
			continue
		}
		added, blocks[name] = append(added, name), true
		if f.write(b.File, old, content); old == "" {
			continue
		}
		if both := b.Repeats(content); len(both) > 0 {
			f.leave = append(f.leave, Manual{Title: b.File + " has these outside the block too. Take them out:", Text: strings.Join(both, "\n") + "\n"})
		}
	}
	return added, blocks, nil
}

// write puts content in the file of a block, whose text was old.
func (f *filesPlanner) write(file, old, content string) {
	if old == "" {
		f.start(file, content)
		return
	}
	f.files[file] = []byte(content)
	f.blocks = append(f.blocks, file)
}

// onBranch is the instance with the files that the branch adds.
func (f *filesPlanner) onBranch() scan.Located {
	in := f.in
	in.Files = slices.Clone(in.Files)
	for _, p := range sortedKeys(f.files) {
		switch there := slices.Index(in.Files, p); {
		case f.files[p] == nil && there >= 0:
			in.Files = slices.Delete(in.Files, there, there+1)
		case f.files[p] != nil && there < 0:
			in.Files = append(in.Files, p)
		}
	}
	return in
}

// repository is the repository as it is on the branch.
func (f *filesPlanner) repository(ctx context.Context) strand.Repository {
	inst, _ := instance.Parse(f.yml)
	return f.onBranch().Repository(f.planned(ctx), inst.Synced["."], f.hub.Units)
}

// planned reads a file as it is on the branch, "" when it is not there.
func (f *filesPlanner) planned(ctx context.Context) func(p string) string {
	return func(p string) string {
		if data, there := f.files[p]; there {
			return string(data)
		}
		return f.committed(ctx, p)
	}
}

// needsComputed reports whether the block called name would hold anything.
func (f *filesPlanner) needsComputed(ctx context.Context, name string) bool {
	b, _ := strand.BlockOf(f.opts.Strand, name)
	return b.Text(f.repository(ctx)) != ""
}

// addComputed puts on the branch the block that frip works out for the rest of
// it. It is false when nothing was added.
func (f *filesPlanner) addComputed(ctx context.Context, name string) bool {
	b, _ := strand.BlockOf(f.opts.Strand, name)
	r := f.repository(ctx)
	text, old := b.Text(r), f.committed(ctx, b.File)
	if text == "" {
		return false
	}
	content, placed := b.Put(old, text)
	if !placed {
		f.leave = append(f.leave, f.noPlace(b, text))
		return false
	}
	f.write(b.File, old, content)
	if own := strand.OwnUpdates(r); len(own) > 0 {
		f.leave = append(f.leave, Manual{
			Title: b.File + " has entries of its own that frip would write in the block. Delete those that you do not need different, then run frip update:",
			Text:  strings.Join(own, "\n") + "\n",
		})
	}
	return true
}

// noPlace leaves the block b with text to the user.
func (f *filesPlanner) noPlace(b strand.Block, text string) Manual {
	return Manual{
		Title: fmt.Sprintf("There is no place for the block in %s, so frip leaves it alone. Put this in it, then run frip setup %s %s again:", b.File, f.opts.Strand.Name(), b.Name),
		Text:  b.Lines("  ", text),
	}
}

// makefileStarter adds a Makefile to comp when there is none, else returns the
// lines the user's own lacks. units are the includes comp has. When adding some,
// it also uses those of the folders above.
func (f *filesPlanner) makefileStarter(ctx context.Context, comp string, owned []string, units map[string]string, adding bool) []Manual {
	if len(units) == 0 {
		return nil
	}
	includes := make([]strand.Include, 0, len(units))
	for name, text := range units {
		includes = append(includes, strand.Include{Name: name, Text: text})
	}
	if adding {
		includes = append(includes, f.includesAbove(ctx, comp, units)...)
	}
	name := strand.MakefileAmong(owned)
	if name == "" {
		f.start(path.Join(comp, "Makefile"), strand.Makefile(includes))
		return nil
	}
	file := path.Join(comp, name)
	lines := strand.MissingIncludes(f.read(ctx, file), includes)
	if len(lines) == 0 {
		return nil
	}
	return []Manual{{
		Title: fmt.Sprintf("%s is yours, so frip leaves it alone. Add these lines to it, and take out the targets the includes now have:", file),
		Text:  strings.Join(lines, "\n") + "\n",
	}}
}

// includesAbove are the includes comp should have, besides units, that a folder
// above it holds.
func (f *filesPlanner) includesAbove(ctx context.Context, comp string, units map[string]string) []strand.Include {
	var out []strand.Include
	places := f.places(ctx, comp)
	for _, name := range f.uz.Expected(places[comp]) {
		above, held := strand.Holder(f.opts.Strand, places, comp, name, stack.Languages())
		if _, own := units[name]; own || !held || f.notNeeded(comp, name) {
			continue
		}
		up := strings.Repeat("../", strings.Count(strings.TrimPrefix(comp, above+"/"), "/")+1)
		file := path.Join(above, f.uz.Main(name))
		text, there := f.files[file]
		if !there {
			text = []byte(f.read(ctx, file))
		}
		out = append(out, strand.Include{Name: name, Folder: path.Clean(up), Text: string(text)})
	}
	return out
}

// wiringStarters adds to comp the files that name the units called starting, those that
// are not there, and returns what is left to add for all of units to be used.
func (f *filesPlanner) wiringStarters(ctx context.Context, comp string, w strand.Wirer, units, starting []string) []Manual {
	read := func(p string) string { return f.read(ctx, path.Join(comp, p)) }
	starters := w.Starters(starting, read)
	for _, p := range sortedKeys(starters) {
		if file := path.Join(comp, p); !slices.Contains(f.in.Files, file) {
			f.start(file, starters[p])
		}
	}
	var out []Manual
	for _, g := range w.Gaps(units, read) {
		file := path.Join(comp, g.File)
		if slices.Contains(f.first, file) {
			continue
		}
		title := fmt.Sprintf("%s is yours, so frip leaves it alone. Add this to it, and take out what the shared files now say or do:", file)
		switch {
		case g.Ask != "":
			title = g.Ask
		case slices.Contains(f.in.Files, file):
		case g.Hides != "":
			title = fmt.Sprintf("Move %s to a new %s, which would hide them where they are. Add this to it, and take out what the shared files now say:", g.Hides, file)
		default:
			title = fmt.Sprintf("There is no %s. Add it, with this in it:", file)
		}
		out = append(out, Manual{Title: title, Text: g.Text})
	}
	return out
}

// documents adds a first version of the documents that are not there. It
// returns the links that a README lacks, and where the text goes that only
// this repository needs, from the shared files called replaced.
func (f *filesPlanner) documents(ctx context.Context, d strand.Documenter, replaced []string) []Manual {
	place := f.places(ctx, ".")["."]
	place.NotNeeded = f.inst.NotNeeded["."]
	place.Files = slices.Clone(place.Files)
	for _, p := range sortedKeys(f.files) {
		if !slices.Contains(place.Files, p) {
			place.Files = append(place.Files, p)
		}
	}
	first := d.FirstDocuments(f.in.Name, place)
	for _, p := range sortedKeys(first) {
		f.start(p, first[p])
		place.Files = append(place.Files, p)
	}
	var out []Manual
	for _, name := range replaced {
		file := f.uz.Main(name)
		if old := f.committed(ctx, file); fingerprint.Of([]byte(old)) != fingerprint.Of(f.files[file]) {
			out = append(out, Manual{
				Title: file + " is now the same in every repository. Move what only this one needs, such as how to set it up, to docs/developer-guide.md. On this branch, this shows the old text:",
				Text:  "git show HEAD~1:" + file + "\n",
			})
		}
	}
	read := func(p string) string {
		if data, there := f.files[p]; there {
			return string(data)
		}
		return f.read(ctx, p)
	}
	if links := d.Documents(place, read).Links; links != "" {
		out = append(out, Manual{Title: "README.md is yours, so frip leaves it alone. Add these links to it:", Text: links})
	}
	return out
}

// settingsStarter adds the repository's own Terraform files when nothing
// has its settings yet, else returns them for the user to merge.
func (f *filesPlanner) settingsStarter(ctx context.Context, s strand.Settings, adding bool) []Manual {
	var there []string
	own := false // the unit's module is in use, or about to be
	for _, p := range f.in.Files {
		_, unit := f.files[p]
		switch {
		case p == strand.SettingsMain || p == strand.SettingsImports:
			own = true
			there = append(there, p)
		case !unit && !f.inUnit(p) && strings.HasSuffix(p, ".tf") && strand.ManagesRepository(f.read(ctx, p)):
			there = append(there, p)
		}
	}
	// One that cannot be read gives no checks; status warns about it.
	s.Workflows, _ = strand.ReadWorkflows(f.workflows(ctx, f.in.Files))
	s.NotRequired = f.inst.NotRequired
	starters := strand.SettingsFiles(s)
	if len(there) == 0 {
		for _, p := range sortedKeys(starters) {
			f.start(p, starters[p])
		}
		return nil
	}
	if own && !adding {
		return nil
	}
	var out []Manual
	for _, p := range sortedKeys(starters) {
		out = append(out, Manual{
			Title: fmt.Sprintf("%s: frip would start it like this, but the settings are already in %s. Merge the two:", p, strings.Join(there, " and ")),
			Text:  starters[p],
		})
	}
	return out
}

// workflows are the texts of the workflows among files, by path.
func (f *filesPlanner) workflows(ctx context.Context, files []string) map[string]string {
	texts := map[string]string{}
	for _, p := range files {
		if data, added := f.files[p]; strand.IsWorkflow(p) && added {
			texts[p] = string(data)
		} else if strand.IsWorkflow(p) {
			texts[p] = f.read(ctx, p)
		}
	}
	return texts
}

// inUnit reports whether the file at p belongs to a unit that is there.
func (f *filesPlanner) inUnit(p string) bool {
	for _, u := range f.uz.Units(f.in.Files, stack.Languages()) {
		if slices.Contains(u.Files, p) {
			return true
		}
	}
	return false
}

func (f *filesPlanner) start(p, content string) {
	f.files[p] = []byte(content)
	f.first = append(f.first, p)
}

// rev is the commit the branch starts from.
func (f *filesPlanner) rev() string {
	if f.from != nil {
		return f.from.Head
	}
	return "HEAD"
}

// read is a file as it is in the working folder, or for a pull request in the
// commit it starts from, "" when it cannot be read.
func (f *filesPlanner) read(ctx context.Context, p string) string {
	if _, planned := f.before[p]; planned || f.from != nil || f.unmade {
		return f.committed(ctx, p)
	}
	data, err := os.ReadFile(filepath.Join(f.in.Dir, filepath.FromSlash(p)))
	if err != nil {
		return ""
	}
	return string(data)
}

// committed is a file as it is in the commit the branch starts from, with what
// the strands before this one change; "" when it is not there.
func (f *filesPlanner) committed(ctx context.Context, p string) string {
	data, err := f.fileAt(ctx, p)
	if err != nil {
		return ""
	}
	return string(data)
}

func (f *filesPlanner) fileAt(ctx context.Context, p string) ([]byte, error) {
	data, planned := f.before[p]
	switch {
	case data != nil:
		return data, nil
	case planned || f.unmade:
		return nil, fmt.Errorf("%s: %w", p, os.ErrNotExist)
	default:
		return f.opts.Git.FileAt(ctx, f.in.Dir, f.rev(), p)
	}
}

// allCommitted lists the files that fileAt has.
func (f *filesPlanner) allCommitted(ctx context.Context) (files []string, err error) {
	if !f.unmade {
		if files, err = f.opts.Git.FilesAt(ctx, f.in.Dir, f.rev(), "."); err != nil {
			return nil, err
		}
	}
	files = slices.DeleteFunc(files, func(p string) bool { _, planned := f.before[p]; return planned })
	for _, p := range sortedKeys(f.before) {
		if f.before[p] != nil {
			files = append(files, p)
		}
	}
	return files, nil
}

// step is the commit of f.files on branch.
func (f *filesPlanner) step(ctx context.Context, branch string) (Step, error) {
	var replaced, removed, untracked []string
	for _, p := range sortedKeys(f.files) {
		old, err := f.opts.Git.FileAt(ctx, f.in.Dir, f.rev(), p)
		switch {
		case err != nil:
			if f.from == nil && slices.Contains(f.in.Files, p) {
				untracked = append(untracked, p)
			}
		case p == instance.FileName || slices.Contains(f.blocks, p) || f.reworked[p] != "":
		case f.files[p] == nil:
			removed = append(removed, p)
		case !bytes.Equal(old, f.files[p]):
			replaced = append(replaced, p)
		}
	}
	what, count := inWords(f.versions), pulls.Count(len(f.versions), "unit")
	if len(f.versions) == 0 {
		what, count = "a first "+and(f.first), pulls.Count(len(f.first), "file")
	}
	msg := f.subject("add", what, count)
	s := Step{Text: fmt.Sprintf("add %s on the new branch %s", what, branch)}
	if f.from != nil {
		s.Text = fmt.Sprintf("add %s in a pull request", what)
	}
	if len(f.versions) > 0 && len(f.first) > 0 {
		s.Details = append(s.Details, "with a first "+and(f.first))
	}
	if len(f.blocks) > 0 {
		s.Details = append(s.Details, "putting a block in "+and(f.blocks))
	}
	if len(f.reworked) > 0 {
		s.Details = append(s.Details, "working out "+f.again()+" again")
	}
	if len(replaced) > 0 {
		s.Details = append(s.Details, "replacing "+and(replaced))
	}
	if len(removed) > 0 {
		s.Details = append(s.Details, "removing "+and(removed))
	}
	s.changed = slices.Concat(replaced, removed)
	for _, p := range untracked {
		s.Details = append(s.Details, p+" is in your working folder but not committed: move it before you switch to the branch")
	}

	if f.from != nil {
		c := f.change(branch+"-", msg, description{adds: f.versions, first: f.first, blocks: f.blocks, again: f.again(), replaced: replaced, removed: removed, leave: f.leave, applies: f.applies()})
		if c.LeaveOpen == "" {
			s.Details = append(s.Details, mergesItself)
		} else {
			s.Details = append(s.Details, "it stays open for you: "+c.LeaveOpen)
		}
		s.open = func(ctx context.Context) (pulls.Pull, error) { return pulls.Open(ctx, *f.opts.Pulls, c) }
		return s, nil
	}

	worktree := ""
	if sub := f.opts.Config.RootSubpath; sub != "" && filepath.Base(f.in.Dir) == sub {
		worktree = filepath.Join(filepath.Dir(f.in.Dir), strings.ReplaceAll(branch, "/", "-"))
		if _, err := os.Stat(worktree); err == nil {
			return s, fmt.Errorf("%s is in the way of the new branch's worktree: move it first", worktree)
		}
	}
	s.do = func(ctx context.Context, _ func(string)) (string, error) {
		head, err := f.opts.Git.Run(ctx, f.in.Dir, "rev-parse", "--verify", "HEAD")
		if err != nil {
			return "", err
		}
		if err := gitx.NewWriter(f.opts.Git).CommitBranch(ctx, f.in.Dir, strings.TrimSpace(head), f.files, msg, branch, worktree); err != nil {
			return "", err
		}
		made := "created branch " + branch
		if worktree != "" {
			made += ", checked out at " + worktree
		}
		return made + ": look at it, then push it and open a pull request", nil
	}
	return s, nil
}

// and joins names as in "a, b and c".
func and(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
