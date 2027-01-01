// Package strand defines the kinds of engineering config frip understands.
// A strand says which of a project's files belong to it and, optionally,
// how to split a file into items and which items a component must have.
// Strands never open files: callers hand them paths and content.
package strand

import (
	"fmt"
	"sort"
	"strings"
)

// Strand classifies a project's files.
type Strand interface {
	// Name is the strand's name, also its CLI flag.
	Name() string
	// Includes reports whether a slash-separated path, relative to the
	// project root, belongs to the strand.
	Includes(rel string) bool
}

// Item is one independent part of a strand file, such as a Makefile target.
type Item struct {
	Name string
	// Text is the item's normalised text, the input to its fingerprint.
	Text []byte
	// Addition is true when the item only adds to a definition elsewhere,
	// such as a make rule line with prerequisites and no recipe.
	Addition bool
}

// Itemizer is a strand whose files are made of independent items.
type Itemizer interface {
	Items(content string) []Item
}

// Requirer is a strand with items every matching component must have.
type Requirer interface {
	// Required lists, sorted, the items a component with these languages
	// must have.
	Required(languages []string) []string
	// CanRequire reports whether some component must have the item.
	CanRequire(item string) bool
}

// Includer is a strand whose files can include others.
type Includer interface {
	// Included reports whether content includes file. Both this path and
	// those in content start from the component's folder.
	Included(content, file string) bool
}

// Required is one row of a strand's table of required items. A nil list
// means any.
type Required struct {
	Target    string
	Languages []string
}

// Matches reports whether the row applies to a component.
func (r Required) Matches(languages []string) bool {
	return r.Languages == nil || overlaps(r.Languages, languages)
}

// All returns every strand, sorted by name, as a new slice on each call.
func All() []Strand {
	all := []Strand{agentsStrand{}, docsStrand{}, githubStrand{}, makeStrand{}, toolingStrand{}}
	sort.Slice(all, func(i, j int) bool { return all[i].Name() < all[j].Name() })
	return all
}

func required(rows []Required, languages []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		if r.Matches(languages) && !seen[r.Target] {
			seen[r.Target] = true
			out = append(out, r.Target)
		}
	}
	sort.Strings(out)
	return out
}

// notUnit says that name is not one of the units of a strand.
func notUnit(strandName, name string, names []string) string {
	last := len(names) - 1
	return fmt.Sprintf("%s is not a unit of the %s strand: its units are %s and %s", name, strandName, strings.Join(names[:last], ", "), names[last])
}

func overlaps(a, b []string) bool {
	for _, x := range a {
		if contains(b, x) {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// normalise turns CRLF into LF and drops trailing whitespace on each line.
func normalise(content string) []string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	return lines
}

// Group names the components that are compared with each other: their
// sorted languages joined by "+", "none" when there are none.
func Group(languages []string) string {
	langs := append([]string(nil), languages...)
	sort.Strings(langs)
	l := strings.Join(langs, "+")
	if l == "" {
		l = "none"
	}
	return l
}

// Unit is one piece of a strand that is versioned as a whole. Its paths
// are slash separated and relative to the component.
type Unit struct {
	Name string
	// Main is the file that makes the unit exist: "mk/go.mk".
	Main string
	// Base is the folder the paths in the unit's versions start from:
	// "mk" for make, "" for the component's own folder.
	Base string
	// Files are Main and the unit's other files, sorted.
	Files []string
	// Scope lists the files and folders that hold every file the unit can
	// have, including deleted and new ones. See Holds.
	Scope []string
	// Block is the unit's key when it is only the lines between two markers in
	// Main, "" when its files are its own. See Of and In.
	Block string
}

// Rel is file's path in the unit's versions: relative to Base.
func (u Unit) Rel(file string) string {
	return strings.TrimPrefix(file, u.Base+"/")
}

// Holds reports whether file is, or would be, one of the unit's. An entry of
// Scope that ends in * stands for every path that starts like it.
func (u Unit) Holds(file string) bool {
	for _, s := range u.Scope {
		start, family := strings.CutSuffix(s, "*")
		if file == s || strings.HasPrefix(file, s+"/") || family && strings.HasPrefix(file, start) {
			return true
		}
	}
	return false
}

// Unitizer is a strand that has units. languages are all the languages
// frip detects; strand does not import stack.
type Unitizer interface {
	// UnitNames lists, sorted, the names a unit can have.
	UnitNames(languages []string) []string
	// Units finds, sorted by name, the units among a component's files.
	Units(files, languages []string) []Unit
	// Expected lists, sorted, the units that the component p should have,
	// also those it does without on purpose.
	Expected(p Place) []string
	// Main is the path of the file that makes the unit called name exist.
	Main(name string) string
	// NotUnit says that name is not a unit, and which names are.
	NotUnit(name string, languages []string) string
}

// RepositoryWide reports whether s's units belong to a whole repository:
// their files are looked for in all of it, whatever its components, and
// they are recorded under component ".".
func RepositoryWide(s Strand) bool {
	r, ok := s.(interface{ RepositoryWide() bool })
	return ok && r.RepositoryWide()
}

// UnitKey returns the key of a strand's unit: "<strand>/<name>".
func UnitKey(s Strand, name string) string {
	return s.Name() + "/" + name
}

// IsUnitKey reports whether key names a unit some strand can have.
func IsUnitKey(key string, languages []string) bool {
	name, unit, _ := strings.Cut(key, "/")
	for _, s := range All() {
		if u, ok := s.(Unitizer); ok && s.Name() == name {
			return contains(u.UnitNames(languages), unit)
		}
	}
	return false
}

// IsRequiredKey reports whether key, "<strand>/<item>", names an item that
// some component must have.
func IsRequiredKey(key string) bool {
	name, item, _ := strings.Cut(key, "/")
	for _, s := range All() {
		if r, ok := s.(Requirer); ok && s.Name() == name {
			return r.CanRequire(item)
		}
	}
	return false
}

// Gap is what a file of the repository's own lacks for shared files to be
// used.
type Gap struct {
	File string
	// Missing names what it lacks, such as an import, and Text is what to add.
	Missing []string
	Text    string
	// Hides says what would stop counting if File were made now, "" for nothing.
	Hides string
	// Ask introduces Text when it is not simply to be added to File.
	Ask string
}

// Wirer is a strand with units that only work when files of the repository's
// own name them. units are the names of those a component has, and paths are
// relative to it. read returns "" for a file that is not there.
type Wirer interface {
	// Gaps lists what those files lack.
	Gaps(units []string, read func(file string) string) []Gap
	// Starters are a first version of each of those files, by path. One that
	// would hide settings the component has is left out.
	Starters(units []string, read func(file string) string) map[string]string
}

// Filler is a Wirer that can put some of its gaps right.
type Filler interface {
	// Fill is content, the text of g.File, with what g says it lacks and no
	// other change. It is false when that is for the user to do.
	Fill(g Gap, content string) (string, bool)
}

// Documents says what is wrong with the documents that a repository writes
// itself.
type Documents struct {
	// Missing are the required ones that are not there, by the names in their
	// keys, and Unwritten the files that are still as frip started them.
	Missing, Unwritten []string
	// NeedLess are those that p does without on purpose and has.
	NeedLess []string
	// Unlinked are the files that the README there is does not link to, and
	// Links the lines to add to it, with one for the changelog.
	Unlinked []string
	Links    string
}

// Documenter is a strand with documents that a repository writes itself, and
// does without by their keys, like required targets. read returns "" for a file
// that is not there.
type Documenter interface {
	Requirer
	// Documents looks at those of p, a whole repository.
	Documents(p Place, read func(file string) string) Documents
	// FirstDocuments are a first version of each file that p should have and
	// lacks, by path. title is the repository's name.
	FirstDocuments(title string, p Place) map[string]string
	// DocumentIn is the name of the document that is in file.
	DocumentIn(file string) string
}

// KeepsOwn reports whether a repository's own file, one that is not recorded,
// is never replaced by the unit of s called name.
func KeepsOwn(s Strand, name string) bool {
	k, ok := s.(interface{ KeepsOwn(name string) bool })
	return ok && k.KeepsOwn(name)
}

// Needs is what a unit needs on GitHub to work, besides its files.
type Needs struct {
	// Variables and Secrets are names of Actions variables and secrets of
	// the repository.
	Variables, Secrets []string
	// Workflow is the file name of the workflow that a push starts to put
	// the unit into effect.
	Workflow string
}

// Needer is a strand with units that need something on GitHub.
type Needer interface {
	// Needs is what the unit called name needs; false when nothing.
	Needs(name string) (Needs, bool)
}
