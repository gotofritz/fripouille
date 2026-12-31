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

// filesPlanner plans the branch with the units a component lacks and the
// first version of the files that are its own.
type filesPlanner struct {
	opts Options
	uz   strand.Unitizer
	hub  hub.Hub
	in   scan.Located
	inst instance.File
	comp string
	// names are the units to set up, and notStored those asked for that the
	// store lacks.
	names, notStored []string
	// from is where the pull request starts from; nil for a local branch.
	from *pulls.Start

	files map[string][]byte // what the branch changes; nil deletes
	first []string          // starters among them
	// blocks are the files among them that are the repository's own and that
	// get a block of shared lines.
	blocks []string
}

// plan adds to p the step that makes the branch, when there is something to
// put on it, and what is left to the user. settings are the repository's on
// GitHub, for the strand that needs them.
func (f *filesPlanner) plan(ctx context.Context, p *Plan, settings *strand.Settings) error {
	wide := strand.RepositoryWide(f.opts.Strand)
	owned := f.in.Files
	if !wide {
		owned = f.owned(ctx, f.comp)
	}
	names, unrecorded := f.missing(ctx, p, owned)
	branch := "frip/setup-" + f.opts.Strand.Name()
	if f.comp != "." {
		branch += "-" + strings.ReplaceAll(f.comp, "/", "-")
	}
	branchExists := false
	if f.from == nil { // the name of a pull request's branch has a number
		_, err := f.opts.Git.Run(ctx, f.in.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+branch)
		branchExists = err == nil
	}

	f.files = map[string][]byte{}
	committed, err := f.opts.Git.FilesAt(ctx, f.in.Dir, f.rev(), ".")
	if err != nil {
		return err
	}
	units := map[string]string{} // the component's, main file's text by name
	for _, u := range f.uz.Units(owned, stack.Languages()) {
		units[u.Name] = f.read(ctx, path.Join(f.comp, u.Main))
	}
	yml, err := f.opts.Git.FileAt(ctx, f.in.Dir, f.rev(), instance.FileName)
	if err != nil {
		return err
	}
	without, adds := yml, make([]string, 0, len(names))
	var computed []string
	names = slices.DeleteFunc(names, func(n string) bool {
		if !strand.Computed(f.opts.Strand, n) {
			return false
		}
		computed = append(computed, n)
		return true
	})
	names, blocks, leave, err := f.addBlocks(ctx, names)
	if err != nil {
		return err
	}
	for _, name := range names {
		key := strand.UnitKey(f.opts.Strand, name)
		n := f.hub.Units[key].Latest()
		version, err := f.opts.Store.Verified(f.hub, key, n)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if yml, err = instance.WithSynced(yml, f.comp, key, instance.Synced{Version: n, Path: path.Join(f.comp, f.uz.Main(name))}); err != nil {
			return err
		}
		if without, err = instance.WithNotNeeded(without, f.comp, key); err != nil {
			return err
		}
		if units[name] = ""; !blocks[name] {
			units[name] = f.add(name, version, committed)
		}
		adds = append(adds, fmt.Sprintf("%s version %d", key, n))
	}
	if len(names) > 0 {
		f.files[instance.FileName] = yml
	}
	settingsUnit := func(n string) bool { return needsOutside(f.opts.Strand, n) }
	wirer, isWirer := f.opts.Strand.(strand.Wirer)
	docs, isDocumenter := f.opts.Strand.(strand.Documenter)
	switch {
	case f.includes():
		leave = append(leave, f.makefileStarter(ctx, owned, units)...)
	case isWirer:
		used := strand.Used(f.opts.Strand, f.places(ctx)[f.comp], sortedKeys(units))
		starting := used
		if !wide {
			starting = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return slices.Contains(unrecorded, n) })
		}
		leave = append(leave, f.wiringStarters(ctx, wirer, used, starting)...)
	case isDocumenter:
		leave = append(leave, f.documents(ctx, docs, unrecorded)...)
	case settings != nil && !slices.ContainsFunc(unrecorded, settingsUnit):
		leave = append(leave, f.settingsStarter(ctx, *settings, slices.ContainsFunc(names, settingsUnit))...)
	}
	for _, name := range computed {
		added, left := f.addComputed(ctx, name, yml)
		leave = append(leave, left...)
		if !added {
			continue
		}
		key := strand.UnitKey(f.opts.Strand, name)
		if without, err = instance.WithNotNeeded(without, f.comp, key); err != nil {
			return err
		}
		names, adds = append(names, name), append(adds, key)
	}
	switch {
	case branchExists && len(f.files) > 0:
		p.Notes = append(p.Notes, fmt.Sprintf("the branch %s has the files already: merge it, or delete it to start again", branch))
		return nil
	case len(f.files) == 0:
		p.Leave = append(p.Leave, leave...)
		return nil
	}
	p.Leave = append(p.Leave, leave...)
	step, err := f.step(ctx, branch, adds, leave)
	p.Steps = append(p.Steps, step)
	if err == nil && f.from != nil {
		p.Brief = f.brief(names, step)
		if len(names) > 0 {
			p.without = f.withoutStep(branch, names, without)
			p.withoutBrief = fmt.Sprintf("records %s as not needed", and(f.keys(names)))
		}
	}
	return err
}

// brief says what step does in a few words.
func (f *filesPlanner) brief(names []string, step Step) string {
	text := "adds a first " + and(f.first)
	if len(names) > 0 {
		text = "adds " + and(f.keys(names))
	}
	switch len(step.changed) {
	case 0:
		return text
	case 1:
		return text + ", replacing " + step.changed[0]
	default:
		return fmt.Sprintf("%s, replacing %d files", text, len(step.changed))
	}
}

// subject is a commit's: what verb is done to, or count when that is too long.
func (f *filesPlanner) subject(verb, what, count string) string {
	start := fmt.Sprintf("chore: frip setup %s: %s ", f.opts.Strand.Name(), verb)
	return pulls.Subject(start+what, start+count)
}

// withoutStep opens a pull request whose only change is yml, the instance file
// that declares the units called names as not needed.
func (f *filesPlanner) withoutStep(branch string, names []string, yml []byte) *Step {
	keys := and(f.keys(names))
	c := pulls.Change{
		Start: *f.from, Name: f.from.Repo, Dir: f.in.Dir, Files: map[string][]byte{instance.FileName: yml}, Branch: branch + "-",
		Title: f.subject("do without", keys, pulls.Count(len(names), "unit")),
		Body: fmt.Sprintf("From `frip setup %s`:\n\n- records %s as not needed, in `%s`\n\nfrip then stops offering it here. Delete the entry to change your mind.\n",
			f.opts.Strand.Name(), keys, instance.FileName),
	}
	return &Step{
		Text:    fmt.Sprintf("record %s as not needed in a pull request", keys),
		Details: []string{mergesItself},
		open:    func(ctx context.Context) (pulls.Pull, error) { return pulls.Open(ctx, *f.opts.Pulls, c) },
	}
}

// keys are the unit keys of names.
func (f *filesPlanner) keys(names []string) []string {
	keys := make([]string, 0, len(names))
	for _, n := range names {
		keys = append(keys, strand.UnitKey(f.opts.Strand, n))
	}
	return keys
}

// includes reports whether the units are ones that a Makefile includes. What
// is there and not recorded may then hold targets of the component's own.
func (f *filesPlanner) includes() bool {
	_, ok := f.opts.Strand.(strand.Includer)
	return ok
}

// places are the components, as far as missing units go.
func (f *filesPlanner) places(ctx context.Context) map[string]strand.Place {
	places := map[string]strand.Place{".": {Languages: report.Languages(f.in.Components), Files: f.in.Files, MacOSJob: strand.HasMacOSJob(f.workflows(ctx)), Functions: report.Functions(f.in.Components)}}
	if !strand.RepositoryWide(f.opts.Strand) {
		places = map[string]strand.Place{".": {Files: f.owned(ctx, ".")}}
		for comp, c := range f.in.Components {
			places[comp] = strand.Place{Languages: c.Languages, Functions: []string{c.Function}, Files: f.owned(ctx, comp)}
		}
	}
	place := places[f.comp]
	if f.includes() && strand.MakefileAmong(place.Files) == "" {
		place.Files = append(slices.Clone(place.Files), "Makefile") // it is about to have one
	}
	places[f.comp] = place
	return places
}

// lacks lists the units the component should have and does not.
func (f *filesPlanner) lacks(ctx context.Context) []string {
	return strand.Missing(f.opts.Strand, f.places(ctx), stack.Languages(), func(string) bool { return true })[f.comp]
}

// expects reports whether the component lacks the unit called key.
func (f *filesPlanner) expects(ctx context.Context, key string) bool {
	return slices.ContainsFunc(f.lacks(ctx), func(n string) bool { return strand.UnitKey(f.opts.Strand, n) == key })
}

// missing lists the units to add, and those among them that are there but not
// recorded, and notes the ones left alone.
func (f *filesPlanner) missing(ctx context.Context, p *Plan, owned []string) (names, unrecorded []string) {
	for _, name := range f.lacks(ctx) {
		switch {
		case strand.Computed(f.opts.Strand, name) && !f.needsComputed(ctx, name):
		case slices.Contains(f.names, name):
			names = append(names, name)
		case slices.Contains(f.notStored, name):
			p.Notes = append(p.Notes, notStored(f.opts.Strand, name))
		}
	}
	for _, u := range f.uz.Units(owned, stack.Languages()) {
		key := strand.UnitKey(f.opts.Strand, u.Name)
		_, recorded := f.inst.Synced[f.comp][key]
		wanted := slices.Contains(f.names, u.Name)
		switch {
		case u.Block != "" && f.broken(ctx, u) != nil:
			if wanted {
				p.Notes = append(p.Notes, fmt.Sprintf("%v: left alone", f.broken(ctx, u)))
			}
		case strand.Computed(f.opts.Strand, u.Name): // frip update keeps it right
		case !recorded && strand.KeepsOwn(f.opts.Strand, u.Name):
			if f.opts.Unit == u.Name {
				p.Notes = append(p.Notes, fmt.Sprintf("%s is the repository's own: left alone, frip never replaces a licence", u.Main))
			}
		case recorded || !wanted && !slices.Contains(f.notStored, u.Name):
		case wanted && !f.includes():
			names, unrecorded = append(names, u.Name), append(unrecorded, u.Name)
		default:
			p.Notes = append(p.Notes, fmt.Sprintf("%s is there but not recorded: left alone; %s records it", key, adoptCommand(f.opts.Strand, u.Name, f.comp)))
		}
	}
	sort.Strings(names)
	return names, unrecorded
}

// add puts a unit's files on the branch, in place of any at its paths, and
// returns the text of its main file.
func (f *filesPlanner) add(name string, version map[string][]byte, committed []string) string {
	// With all its files there, the unit knows its base folder and scope.
	unit := f.uz.Units([]string{f.uz.Main(name)}, stack.Languages())[0]
	folder := path.Join(f.comp, unit.Base)
	for p, content := range version {
		f.files[path.Join(folder, p)] = content
	}
	for _, old := range committed {
		rel, inside := old, true
		if f.comp != "." {
			rel, inside = strings.CutPrefix(old, f.comp+"/")
		}
		if _, kept := f.files[old]; !kept && inside && unit.Holds(rel) {
			f.files[old] = nil // it would make the unit differ from its version
		}
	}
	return string(version[unit.Rel(unit.Main)])
}

// owned are comp's files, without those that lack the block of a unit.
func (f *filesPlanner) owned(ctx context.Context, comp string) []string {
	return strand.Held(f.opts.Strand, comp, f.in.Owned(comp), func(p string) string { return f.committed(ctx, path.Join(comp, p)) })
}

// broken is what is wrong with the markers of the block u.
func (f *filesPlanner) broken(ctx context.Context, u strand.Unit) error {
	_, err := u.Of([]byte(f.committed(ctx, u.Main)))
	return err
}

// addBlocks puts the blocks among names on the branch, each in the file as it
// is in the commit the branch starts from. It returns names without those that
// have no place in their file, which ones are blocks, and what is left to the
// user.
func (f *filesPlanner) addBlocks(ctx context.Context, names []string) (added []string, blocks map[string]bool, leave []Manual, err error) {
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
			return nil, nil, nil, fmt.Errorf("%s: %w", key, err)
		}
		text, old := string(version[b.File]), f.committed(ctx, b.File)
		content, placed := b.Put(old, text)
		if unit := f.uz.Units([]string{b.File}, stack.Languages())[0]; len(strand.Held(f.opts.Strand, ".", unit.Files, func(string) string { return old })) > 0 {
			content, placed = string(unit.In([]byte(old), []byte(text))), true
		}
		if !placed {
			leave = append(leave, f.noPlace(b, text))
			continue
		}
		added, blocks[name] = append(added, name), true
		if f.write(b.File, old, content); old == "" {
			continue
		}
		if both := b.Repeats(content); len(both) > 0 {
			leave = append(leave, Manual{Title: b.File + " has these outside the block too. Take them out:", Text: strings.Join(both, "\n") + "\n"})
		}
	}
	return added, blocks, leave, nil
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

// repository is the repository as it is on the branch, with yml as its instance
// file.
func (f *filesPlanner) repository(ctx context.Context, yml []byte) strand.Repository {
	in := f.in
	in.Files = slices.Clone(in.Files)
	for _, p := range sortedKeys(f.files) {
		if f.files[p] != nil && !slices.Contains(in.Files, p) {
			in.Files = append(in.Files, p)
		}
	}
	inst, _ := instance.Parse(yml)
	return in.Repository(func(p string) string {
		if data, there := f.files[p]; there {
			return string(data)
		}
		return f.committed(ctx, p)
	}, inst.Synced["."], f.hub.Units)
}

// needsComputed reports whether the block called name would hold anything.
func (f *filesPlanner) needsComputed(ctx context.Context, name string) bool {
	b, _ := strand.BlockOf(f.opts.Strand, name)
	return b.Text(f.repository(ctx, []byte(f.committed(ctx, instance.FileName)))) != ""
}

// addComputed puts on the branch the block that frip works out for the rest of
// it, with yml as the instance file. It is false when nothing was added.
func (f *filesPlanner) addComputed(ctx context.Context, name string, yml []byte) (bool, []Manual) {
	b, _ := strand.BlockOf(f.opts.Strand, name)
	r := f.repository(ctx, yml)
	text, old := b.Text(r), f.committed(ctx, b.File)
	if text == "" {
		return false, nil
	}
	content, placed := b.Put(old, text)
	if !placed {
		return false, []Manual{f.noPlace(b, text)}
	}
	f.write(b.File, old, content)
	own := strand.OwnUpdates(r)
	if len(own) == 0 {
		return true, nil
	}
	return true, []Manual{{
		Title: b.File + " has entries of its own that frip would write in the block. Delete those that you do not need different, then run frip update:",
		Text:  strings.Join(own, "\n") + "\n",
	}}
}

// noPlace leaves the block b with text to the user.
func (f *filesPlanner) noPlace(b strand.Block, text string) Manual {
	return Manual{
		Title: fmt.Sprintf("There is no place for the block in %s, so frip leaves it alone. Put this in it, then run frip setup %s %s again:", b.File, f.opts.Strand.Name(), b.Name),
		Text:  b.Lines("  ", text),
	}
}

// makefileStarter adds a Makefile when there is none, else returns the lines
// the user's own lacks.
func (f *filesPlanner) makefileStarter(ctx context.Context, owned []string, units map[string]string) []Manual {
	if len(units) == 0 {
		return nil
	}
	name := strand.MakefileAmong(owned)
	if name == "" {
		f.start(path.Join(f.comp, "Makefile"), strand.Makefile(units))
		return nil
	}
	file := path.Join(f.comp, name)
	lines := strand.MissingIncludes(f.read(ctx, file), sortedKeys(units))
	if len(lines) == 0 {
		return nil
	}
	return []Manual{{
		Title: fmt.Sprintf("%s is yours, so frip leaves it alone. Add these lines to it, and take out the targets the includes now have:", file),
		Text:  strings.Join(lines, "\n") + "\n",
	}}
}

// wiringStarters adds the files that name the units called starting, those that
// are not there, and returns what is left to add for all of units to be used.
func (f *filesPlanner) wiringStarters(ctx context.Context, w strand.Wirer, units, starting []string) []Manual {
	read := func(p string) string { return f.read(ctx, path.Join(f.comp, p)) }
	starters := w.Starters(starting, read)
	for _, p := range sortedKeys(starters) {
		if file := path.Join(f.comp, p); !slices.Contains(f.in.Files, file) {
			f.start(file, starters[p])
		}
	}
	var out []Manual
	for _, g := range w.Gaps(units, read) {
		file := path.Join(f.comp, g.File)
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
	place := f.places(ctx)["."]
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
	s.Workflows, _ = strand.ReadWorkflows(f.workflows(ctx))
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

// workflows are the texts of the repository's workflows, by path.
func (f *filesPlanner) workflows(ctx context.Context) map[string]string {
	texts := map[string]string{}
	for _, p := range f.in.Files {
		if strand.IsWorkflow(p) {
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
	if f.from != nil {
		return f.committed(ctx, p)
	}
	data, err := os.ReadFile(filepath.Join(f.in.Dir, filepath.FromSlash(p)))
	if err != nil {
		return ""
	}
	return string(data)
}

// committed is a file as it is in the commit the branch starts from, "" when it
// is not there.
func (f *filesPlanner) committed(ctx context.Context, p string) string {
	data, err := f.opts.Git.FileAt(ctx, f.in.Dir, f.rev(), p)
	if err != nil {
		return ""
	}
	return string(data)
}

// step is the commit of f.files on branch. adds are the units among them, and
// leave is what the user has to add to it.
func (f *filesPlanner) step(ctx context.Context, branch string, adds []string, leave []Manual) (Step, error) {
	var replaced, removed, untracked []string
	for _, p := range sortedKeys(f.files) {
		old, err := f.opts.Git.FileAt(ctx, f.in.Dir, f.rev(), p)
		switch {
		case err != nil:
			if f.from == nil && slices.Contains(f.in.Files, p) {
				untracked = append(untracked, p)
			}
		case p == instance.FileName || slices.Contains(f.blocks, p):
		case f.files[p] == nil:
			removed = append(removed, p)
		case !bytes.Equal(old, f.files[p]):
			replaced = append(replaced, p)
		}
	}
	what := and(adds)
	if len(adds) == 0 {
		what = "a first " + and(f.first)
	}
	if f.comp != "." {
		what += " to " + f.comp
	}
	count := pulls.Count(len(adds), "unit")
	if len(adds) == 0 {
		count = pulls.Count(len(f.first), "file")
	}
	msg := f.subject("add", what, count)
	s := Step{Text: fmt.Sprintf("add %s on the new branch %s", what, branch)}
	if f.from != nil {
		s.Text = fmt.Sprintf("add %s in a pull request", what)
	}
	if len(adds) > 0 && len(f.first) > 0 {
		s.Details = append(s.Details, "with a first "+and(f.first))
	}
	if len(f.blocks) > 0 {
		s.Details = append(s.Details, "putting a block in "+and(f.blocks))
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
		c := f.change(branch+"-", msg, description{adds: adds, first: f.first, blocks: f.blocks, replaced: replaced, removed: removed, leave: leave, applies: f.applies()})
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
