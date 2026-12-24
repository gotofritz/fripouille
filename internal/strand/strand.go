// Package strand defines the kinds of engineering config frip understands.
// A strand says which of a project's files belong to it and, optionally,
// how to split a file into items and which items a component must have.
// Strands never open files: callers hand them paths and content.
package strand

import (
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
}

// Itemizer is a strand whose files are made of independent items.
type Itemizer interface {
	Items(content string) []Item
}

// Requirer is a strand with items every matching component must have.
type Requirer interface {
	// Required lists, sorted, the items a component with these languages
	// and function must have.
	Required(languages []string, function string) []string
}

// Required is one row of a strand's table of required items. A nil list
// means any.
type Required struct {
	Target    string
	Languages []string
	Functions []string
}

// Matches reports whether the row applies to a component.
func (r Required) Matches(languages []string, function string) bool {
	return (r.Languages == nil || overlaps(r.Languages, languages)) &&
		(r.Functions == nil || contains(r.Functions, function))
}

// All returns every strand, sorted by name, as a new slice on each call.
func All() []Strand {
	all := []Strand{makeStrand{}}
	sort.Slice(all, func(i, j int) bool { return all[i].Name() < all[j].Name() })
	return all
}

func required(rows []Required, languages []string, function string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		if r.Matches(languages, function) && !seen[r.Target] {
			seen[r.Target] = true
			out = append(out, r.Target)
		}
	}
	sort.Strings(out)
	return out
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
// sorted languages joined by "+" ("none" when there are none), then
// "/", then their function ("unknown" when empty).
func Group(languages []string, function string) string {
	langs := append([]string(nil), languages...)
	sort.Strings(langs)
	l := strings.Join(langs, "+")
	if l == "" {
		l = "none"
	}
	if function == "" {
		function = "unknown" // stack.Unknown; strand does not import stack
	}
	return l + "/" + function
}

// UnitKey returns the unit key of item in a component with languages and
// function: "<strand>/<group>/<item>". Only required items are units, so
// it reports false for a local item or a strand without required items.
func UnitKey(s Strand, languages []string, function, item string) (string, bool) {
	req, ok := s.(Requirer)
	if !ok || !contains(req.Required(languages, function), item) {
		return "", false
	}
	return s.Name() + "/" + Group(languages, function) + "/" + item, true
}
