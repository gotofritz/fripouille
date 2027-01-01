package add

import (
	"context"
	"fmt"
	"os"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// planner plans one strand: the units that components lack and the first
// version of the files that are their own.
type planner struct {
	o  Options
	s  strand.Strand
	uz strand.Unitizer
	// in is the instance with what the strands before this one put in it, yml
	// its instance file and inst the same, parsed.
	in   scan.Located
	yml  []byte
	inst instance.File
	// comps are the components to add to, the outer folders first.
	comps []string
	// names are the units to add, and notStored those that the store lacks.
	names, notStored []string
	// before are the changes to the commit so far, and files those of this
	// strand; nil deletes.
	before, files map[string][]byte
	first         []string // starters among them
}

// choose sets the components and the units to look at.
func (f *planner) choose() {
	f.comps = []string{"."}
	if !strand.RepositoryWide(f.s) {
		// A folder comes before those in it.
		for _, comp := range sortedKeys(f.in.Components) {
			if comp != "." {
				f.comps = append(f.comps, comp)
			}
		}
	}
	f.comps = slices.DeleteFunc(f.comps, func(comp string) bool { return !f.o.in(comp) })
	for _, name := range f.uz.UnitNames(stack.Languages()) {
		switch {
		case f.o.Unit != "" && f.o.Unit != name || needsOutside(f.s, name) != (f.o.Settings != nil):
		case stored(f.s, name, f.o.Hub.Units[strand.UnitKey(f.s, name)].Latest()):
			f.names = append(f.names, name)
		default:
			f.notStored = append(f.notStored, name)
		}
	}
}

// stored reports whether the store has a version of s's unit called name, or
// frip works the unit out without one.
func stored(s strand.Strand, name string, latest int) bool {
	return strand.Computed(s, name) || latest > 0
}

// needsOutside reports whether s's unit called name needs something outside
// the repository.
func needsOutside(s strand.Strand, name string) bool {
	n, ok := s.(strand.Needer)
	if !ok {
		return false
	}
	_, needs := n.Needs(name)
	return needs
}

// fill works out what the strand adds.
func (f *planner) fill(ctx context.Context, p *Plan) error {
	committed, err := f.allCommitted(ctx)
	if err != nil {
		return err
	}
	var computed []string
	for _, comp := range f.comps {
		last, err := f.component(ctx, p, comp, committed)
		if err != nil {
			return err
		}
		computed = append(computed, last...)
	}
	for _, name := range computed {
		if f.addComputed(ctx, p, name) {
			p.add(Item{Component: ".", Key: strand.UnitKey(f.s, name)})
		}
	}
	p.First = append(p.First, f.first...)
	return nil
}

// component adds what comp lacks. committed are the files in the commit the
// plan starts from. It returns the units that frip works out, which come after
// every component.
func (f *planner) component(ctx context.Context, p *Plan, comp string, committed []string) (computed []string, err error) {
	wide := strand.RepositoryWide(f.s)
	owned := f.in.Files
	if !wide {
		owned = f.owned(ctx, comp)
	}
	names, unrecorded := f.missing(ctx, p, comp, owned)
	units := map[string]string{} // the component's, main file's text by name
	for _, u := range f.uz.Units(owned, stack.Languages()) {
		units[u.Name] = f.committed(ctx, path.Join(comp, u.Main))
	}
	names = slices.DeleteFunc(names, func(n string) bool {
		if !strand.Computed(f.s, n) {
			return false
		}
		computed = append(computed, n)
		return true
	})
	names, blocks, err := f.addBlocks(ctx, p, names)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(names); i++ {
		name := names[i]
		key := strand.UnitKey(f.s, name)
		n := f.o.Hub.Units[key].Latest()
		version, err := f.o.Store.Verified(f.o.Hub, key, n)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if f.yml, err = instance.WithSynced(f.yml, comp, key, instance.Synced{Version: n, Path: path.Join(comp, f.uz.Main(name))}); err != nil {
			return nil, err
		}
		if units[name] = ""; !blocks[name] {
			units[name] = f.add(comp, name, version, committed)
		}
		p.add(Item{Component: comp, Key: key, Version: n})
		if wide && i == len(names)-1 { // a workflow among them can call for another unit
			names = append(names, f.calledFor(ctx, comp, names)...)
		}
	}
	if len(names) > 0 {
		f.files[instance.FileName] = f.yml
	}
	wirer, isWirer := f.s.(strand.Wirer)
	docs, isDocumenter := f.s.(strand.Documenter)
	switch {
	case isDocumenter:
		f.documents(ctx, p, docs, unrecorded, len(names) > 0)
	case f.o.Settings != nil && len(unrecorded) > 0: // the module's own files are there in some form
	case f.o.Settings != nil:
		f.settingsStarter(ctx, p, *f.o.Settings, len(names) > 0)
	case len(names) == 0: // what is there already may be as the user wants it
	case f.includes():
		f.makefileStarter(ctx, p, comp, owned, units, names)
	case isWirer:
		used := strand.Used(f.s, f.places(ctx, comp)[comp], sortedKeys(units))
		starting := used
		if !wide {
			starting = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return slices.Contains(unrecorded, n) })
		}
		f.wiringStarters(ctx, p, comp, wirer, used, names, starting)
	}
	return computed, nil
}

// add records that the plan has the unit u, after the others of its component.
func (p *Plan) add(u Item) {
	at := 0
	for i, other := range p.Units {
		if other.Component == u.Component {
			at = i + 1
		}
	}
	if u.Component != "." && at == 0 {
		at = len(p.Units)
	}
	p.Units = slices.Insert(p.Units, at, u)
}

func (p *Plan) leave(title, text string) {
	p.Leave = append(p.Leave, Manual{Title: title, Text: text})
}

func (p *Plan) note(format string, args ...any) {
	if n := fmt.Sprintf(format, args...); !slices.Contains(p.Notes, n) {
		p.Notes = append(p.Notes, n)
	}
}

// rework works out again the blocks that are there, of any strand, once the rest
// is planned. It is not for them alone unless they are in the scope.
func (f *planner) rework(ctx context.Context, p *Plan, yml []byte) error {
	f.files, f.yml, f.in = p.Files, yml, f.o.In
	blocks, err := scan.Rework(f.planned(ctx), func() (strand.Repository, error) { return f.repository(ctx), nil })
	for _, b := range blocks {
		switch {
		case len(p.Files)+len(f.o.Before) == 0 && !f.o.Covers(".", b.Key):
		case b.Err != nil:
			p.note("%v: left alone", b.Err)
		default:
			p.Files[b.File] = b.Content
			if !slices.ContainsFunc(p.Units, func(u Item) bool { return u.Key == b.Key }) {
				p.Again = append(p.Again, b)
			}
		}
	}
	return err
}

// includes reports whether the units are ones that a Makefile includes. What
// is there and not recorded may then hold targets of the component's own.
func (f *planner) includes() bool {
	_, ok := f.s.(strand.Includer)
	return ok
}

// places are the components as they are on the branch, as far as missing units
// of comp go.
func (f *planner) places(ctx context.Context, comp string) map[string]strand.Place {
	if strand.RepositoryWide(f.s) {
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
func (f *planner) startsMakefile(p strand.Place) bool {
	return f.o.Component != "" || slices.ContainsFunc(p.Languages, func(l string) bool { return f.o.Hub.Units[strand.UnitKey(f.s, l)].Latest() > 0 })
}

// lacks lists the units comp should have and does not.
func (f *planner) lacks(ctx context.Context, comp string) []string {
	return strand.Missing(f.s, f.places(ctx, comp), stack.Languages(), func(string) bool { return true })[comp]
}

// calledFor lists the units that comp lacks now that the branch has names.
func (f *planner) calledFor(ctx context.Context, comp string, names []string) []string {
	return slices.DeleteFunc(f.lacks(ctx, comp), func(n string) bool {
		return slices.Contains(names, n) || !slices.Contains(f.names, n) || f.notNeeded(comp, n) || strand.Computed(f.s, n)
	})
}

// notNeeded reports whether comp does without the unit called name on purpose.
func (f *planner) notNeeded(comp, name string) bool {
	return slices.Contains(f.inst.NotNeeded[comp], strand.UnitKey(f.s, name))
}

// missing lists the units to add to comp, and those among them that are there
// but not recorded, and notes the ones left alone.
func (f *planner) missing(ctx context.Context, p *Plan, comp string, owned []string) (names, unrecorded []string) {
	for _, name := range f.lacks(ctx, comp) {
		recorded, ok := f.inst.Synced[comp][strand.UnitKey(f.s, name)]
		switch {
		case f.notNeeded(comp, name):
		case ok && recorded.Mode != instance.Managed: // its files are the user's business
		case strand.Computed(f.s, name) && !f.needsComputed(ctx, name):
		case slices.Contains(f.names, name):
			names = append(names, name)
		case slices.Contains(f.notStored, name):
			p.NotStored = append(p.NotStored, strand.UnitKey(f.s, name))
		}
	}
	for _, u := range f.uz.Units(owned, stack.Languages()) {
		key := strand.UnitKey(f.s, u.Name)
		_, recorded := f.inst.Synced[comp][key]
		wanted := slices.Contains(f.names, u.Name) && !f.notNeeded(comp, u.Name)
		switch {
		case recorded || !wanted:
		case u.Block != "" && f.broken(ctx, u) != nil:
			p.note("%v: left alone", f.broken(ctx, u))
		case strand.Computed(f.s, u.Name): // rework keeps it right
		case strand.KeepsOwn(f.s, u.Name):
			if f.o.Unit == u.Name {
				p.note("%s is the repository's own: left alone, frip never replaces a licence", u.Main)
			}
		case f.includes():
			p.note("%s is there but not recorded: left alone; %s records it", key, adoptCommand(f.s, u.Name, comp))
		default:
			names, unrecorded = append(names, u.Name), append(unrecorded, u.Name)
		}
	}
	sort.Strings(names)
	return names, unrecorded
}

func adoptCommand(s strand.Strand, unit, comp string) string {
	cmd := "frip adopt " + s.Name() + " " + unit
	if comp != "." {
		cmd += " --component " + comp
	}
	return cmd
}

// add puts a unit's files on the branch in comp, in place of any at its paths,
// and returns the text of its main file.
func (f *planner) add(comp, name string, version map[string][]byte, committed []string) string {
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
func (f *planner) owned(ctx context.Context, comp string) []string {
	return strand.Held(f.s, comp, f.onBranch().Owned(comp), func(p string) string { return f.committed(ctx, path.Join(comp, p)) })
}

// broken is what is wrong with the markers of the block u.
func (f *planner) broken(ctx context.Context, u strand.Unit) error {
	_, err := u.Of([]byte(f.committed(ctx, u.Main)))
	return err
}

// addBlocks puts the blocks among names on the branch, each in the file as it
// is in the commit the branch starts from. It returns names without those that
// have no place in their file, and which ones are blocks.
func (f *planner) addBlocks(ctx context.Context, p *Plan, names []string) (added []string, blocks map[string]bool, err error) {
	blocks = map[string]bool{}
	for _, name := range names {
		b, ok := strand.BlockOf(f.s, name)
		if !ok {
			added = append(added, name)
			continue
		}
		key := strand.UnitKey(f.s, name)
		version, err := f.o.Store.Verified(f.o.Hub, key, f.o.Hub.Units[key].Latest())
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", key, err)
		}
		text, old := string(version[b.File]), f.committed(ctx, b.File)
		content, placed := b.Put(old, text)
		if unit := f.uz.Units([]string{b.File}, stack.Languages())[0]; len(strand.Held(f.s, ".", unit.Files, func(string) string { return old })) > 0 {
			content, placed = string(unit.In([]byte(old), []byte(text))), true
		}
		if !placed {
			f.noPlace(p, b, text)
			continue
		}
		added, blocks[name] = append(added, name), true
		if f.write(p, b.File, old, content); old == "" {
			continue
		}
		if both := b.Repeats(content); len(both) > 0 {
			p.leave(b.File+" has these outside the block too. Take them out:", strings.Join(both, "\n")+"\n")
		}
	}
	return added, blocks, nil
}

// write puts content in the file of a block, whose text was old.
func (f *planner) write(p *Plan, file, old, content string) {
	if old == "" {
		f.start(file, content)
		return
	}
	f.files[file] = []byte(content)
	p.Blocks = append(p.Blocks, file)
}

// onBranch is the instance with the files that the branch adds.
func (f *planner) onBranch() scan.Located {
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
func (f *planner) repository(ctx context.Context) strand.Repository {
	inst, _ := instance.Parse(f.yml)
	return f.onBranch().Repository(f.planned(ctx), inst.Synced["."], f.o.Hub.Units)
}

// planned reads a file as it is on the branch, "" when it is not there.
func (f *planner) planned(ctx context.Context) func(p string) string {
	return func(p string) string {
		if data, there := f.files[p]; there {
			return string(data)
		}
		return f.committed(ctx, p)
	}
}

// needsComputed reports whether the block called name would hold anything.
func (f *planner) needsComputed(ctx context.Context, name string) bool {
	b, _ := strand.BlockOf(f.s, name)
	return b.Text(f.repository(ctx)) != ""
}

// addComputed puts on the branch the block that frip works out for the rest of
// it. It is false when nothing was added.
func (f *planner) addComputed(ctx context.Context, p *Plan, name string) bool {
	b, _ := strand.BlockOf(f.s, name)
	r := f.repository(ctx)
	text, old := b.Text(r), f.committed(ctx, b.File)
	if text == "" {
		return false
	}
	content, placed := b.Put(old, text)
	if !placed {
		f.noPlace(p, b, text)
		return false
	}
	f.write(p, b.File, old, content)
	if own := strand.OwnUpdates(r); len(own) > 0 {
		p.leave(b.File+" has entries of its own that frip would write in the block. Delete those that you do not need different, then run frip update:",
			strings.Join(own, "\n")+"\n")
	}
	return true
}

// noPlace leaves the block b with text to the user.
func (f *planner) noPlace(p *Plan, b strand.Block, text string) {
	p.leave(fmt.Sprintf("There is no place for the block in %s, so frip leaves it alone. Put this in it, then run frip update %s %s again:", b.File, f.s.Name(), b.Name),
		b.Lines("  ", text))
}

// makefileStarter adds a Makefile to comp when there is none, for units, the
// includes comp has, and for those of the folders above. Otherwise it leaves to
// the user the lines that their own lacks for the ones called names.
func (f *planner) makefileStarter(ctx context.Context, p *Plan, comp string, owned []string, units map[string]string, names []string) {
	above := f.includesAbove(ctx, comp, units)
	includes := func(names []string) []strand.Include {
		out := slices.Clone(above)
		for _, name := range names {
			out = append(out, strand.Include{Name: name, Text: units[name]})
		}
		return out
	}
	name := strand.MakefileAmong(owned)
	if name == "" {
		f.start(path.Join(comp, "Makefile"), strand.Makefile(includes(sortedKeys(units))))
		return
	}
	file := path.Join(comp, name)
	if lines := strand.MissingIncludes(f.committed(ctx, file), includes(names)); len(lines) > 0 {
		p.leave(fmt.Sprintf("%s is yours, so frip leaves it alone. Add these lines to it, and take out the targets the includes now have:", file),
			strings.Join(lines, "\n")+"\n")
	}
}

// includesAbove are the includes comp should have, besides units, that a folder
// above it holds.
func (f *planner) includesAbove(ctx context.Context, comp string, units map[string]string) []strand.Include {
	var out []strand.Include
	places := f.places(ctx, comp)
	for _, name := range f.uz.Expected(places[comp]) {
		above, held := strand.Holder(f.s, places, comp, name, stack.Languages())
		if _, own := units[name]; own || !held || f.notNeeded(comp, name) {
			continue
		}
		up := strings.Repeat("../", strings.Count(strings.TrimPrefix(comp, above+"/"), "/")+1)
		file := path.Join(above, f.uz.Main(name))
		text, there := f.files[file]
		if !there {
			text = []byte(f.committed(ctx, file))
		}
		out = append(out, strand.Include{Name: name, Folder: path.Clean(up), Text: string(text)})
	}
	return out
}

// wiringStarters adds to comp the files that name the units called starting,
// those that are not there, and adds to the others what they lack for the units
// called names to be used, or leaves that to the user. used are all the units that comp should have
// and has.
func (f *planner) wiringStarters(ctx context.Context, plan *Plan, comp string, w strand.Wirer, used, names, starting []string) {
	read := func(p string) string { return f.committed(ctx, path.Join(comp, p)) }
	starters := w.Starters(starting, read)
	for _, p := range sortedKeys(starters) {
		if file := path.Join(comp, p); !slices.Contains(f.in.Files, file) {
			f.start(file, starters[p])
		}
	}
	added := slices.DeleteFunc(slices.Clone(used), func(n string) bool { return !slices.Contains(names, n) })
	for _, g := range w.Gaps(added, read) {
		file := path.Join(comp, g.File)
		if slices.Contains(f.first, file) {
			continue
		}
		if filler, ok := w.(strand.Filler); ok {
			if text, filled := filler.Fill(g, read(g.File)); filled {
				f.files[file] = []byte(text)
				plan.Filled = append(plan.Filled, Filled{File: file, Lines: g.Missing})
				continue
			}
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
		plan.leave(title, g.Text)
	}
}

// documents adds a first version of the documents that are not there. It leaves
// to the user the links that a README lacks for what is added, and where the
// text goes that only this repository needs, from the shared files called
// replaced. adding is true when units are added.
func (f *planner) documents(ctx context.Context, plan *Plan, d strand.Documenter, replaced []string, adding bool) {
	place := f.places(ctx, ".")["."]
	place.NotNeeded = f.inst.NotNeeded["."]
	place.Files = slices.Clone(place.Files)
	for _, p := range sortedKeys(f.files) {
		if !slices.Contains(place.Files, p) {
			place.Files = append(place.Files, p)
		}
	}
	if f.o.Unit == "" {
		first := d.FirstDocuments(f.in.Name, place)
		for _, p := range sortedKeys(first) {
			f.start(p, first[p])
			place.Files = append(place.Files, p)
			plan.Documents = append(plan.Documents, Item{Component: ".", Key: strand.UnitKey(f.s, d.DocumentIn(p))})
		}
	}
	if !adding && len(f.first) == 0 {
		return
	}
	for _, name := range replaced {
		file := f.uz.Main(name)
		if old := f.committed(ctx, file); fingerprint.Of([]byte(old)) != fingerprint.Of(f.files[file]) {
			plan.leave(file+" is now the same in every repository. Move what only this one needs, such as how to set it up, to docs/developer-guide.md. On this branch, this shows the old text:",
				"git show HEAD~1:"+file+"\n")
		}
	}
	if links := d.Documents(place, f.planned(ctx)).Links; links != "" {
		plan.leave("README.md is yours, so frip leaves it alone. Add these links to it:", links)
	}
}

// settingsStarter adds the repository's own Terraform files when nothing
// has its settings yet, else leaves them for the user to merge.
func (f *planner) settingsStarter(ctx context.Context, plan *Plan, s strand.Settings, adding bool) {
	var there []string
	own := false // the unit's module is in use, or about to be
	for _, p := range f.in.Files {
		_, unit := f.files[p]
		switch {
		case p == strand.SettingsMain || p == strand.SettingsImports:
			own = true
			there = append(there, p)
		case !unit && !f.inUnit(p) && strings.HasSuffix(p, ".tf") && strand.ManagesRepository(f.committed(ctx, p)):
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
		return
	}
	if own && !adding {
		return
	}
	for _, p := range sortedKeys(starters) {
		plan.leave(fmt.Sprintf("%s: frip would start it like this, but the settings are already in %s. Merge the two:", p, strings.Join(there, " and ")), starters[p])
	}
}

// workflows are the texts of the workflows among files, by path.
func (f *planner) workflows(ctx context.Context, files []string) map[string]string {
	texts := map[string]string{}
	for _, p := range files {
		if data, added := f.files[p]; strand.IsWorkflow(p) && added {
			texts[p] = string(data)
		} else if strand.IsWorkflow(p) {
			texts[p] = f.committed(ctx, p)
		}
	}
	return texts
}

// inUnit reports whether the file at p belongs to a unit that is there.
func (f *planner) inUnit(p string) bool {
	for _, u := range f.uz.Units(f.in.Files, stack.Languages()) {
		if slices.Contains(u.Files, p) {
			return true
		}
	}
	return false
}

func (f *planner) start(p, content string) {
	f.files[p] = []byte(content)
	f.first = append(f.first, p)
}

// committed is a file as it is in the commit the branch starts from, with what
// is planned before this strand; "" when it is not there.
func (f *planner) committed(ctx context.Context, p string) string {
	data, err := f.fileAt(ctx, p)
	if err != nil {
		return ""
	}
	return string(data)
}

func (f *planner) fileAt(ctx context.Context, p string) ([]byte, error) {
	data, planned := f.before[p]
	switch {
	case data != nil:
		return data, nil
	case planned || f.o.Rev == "":
		return nil, fmt.Errorf("%s: %w", p, os.ErrNotExist)
	default:
		return f.o.Git.FileAt(ctx, f.in.Dir, f.o.Rev, p)
	}
}

// allCommitted lists the files that fileAt has.
func (f *planner) allCommitted(ctx context.Context) (files []string, err error) {
	if f.o.Rev != "" {
		if files, err = f.o.Git.FilesAt(ctx, f.in.Dir, f.o.Rev, "."); err != nil {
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

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
