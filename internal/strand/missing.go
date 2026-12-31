package strand

import (
	"path"
	"slices"
)

// Place is a component as far as the units it should have go.
type Place struct {
	Languages []string
	// Functions are those of its components, for a whole repository.
	Functions []string
	// Files are slash separated and relative to the component.
	Files []string
	// MacOSJob is whether one of its workflows has a job on macOS.
	MacOSJob bool
	// NotNeeded are the keys of the units it does without on purpose.
	NotNeeded []string
	// Repository is whether it is component ".", which has the units of the
	// whole repository. Missing sets it.
	Repository bool
}

// Missing lists, by component path, the units of s that a component should
// have, that are versioned, that neither it nor a folder above it holds, and
// that it does not do without on purpose. languages are all the languages
// frip detects.
func Missing(s Strand, places map[string]Place, languages []string, versioned func(key string) bool) map[string][]string {
	out := map[string][]string{}
	uz, ok := s.(Unitizer)
	if !ok {
		return out
	}
	for comp, p := range places {
		p.Repository = comp == "."
		for _, name := range uz.Expected(p) {
			key := UnitKey(s, name)
			if versioned(key) && !contains(p.NotNeeded, key) {
				if _, held := Holder(s, places, comp, name, languages); !held {
					out[comp] = append(out[comp], name)
				}
			}
		}
	}
	return out
}

// Holder is the component that has s's unit called name for comp: comp itself,
// or the nearest one in a folder above it.
func Holder(s Strand, places map[string]Place, comp, name string, languages []string) (string, bool) {
	uz, ok := s.(Unitizer)
	if !ok {
		return "", false
	}
	for d := comp; ; d = path.Dir(d) {
		if slices.ContainsFunc(uz.Units(places[d].Files, languages), func(u Unit) bool { return u.Name == name }) {
			return d, true
		}
		if d == "." {
			return "", false
		}
	}
}

// Used are the units among names that a component should have: a repository can
// also hold one only to share it.
func Used(s Strand, p Place, names []string) []string {
	uz, ok := s.(Unitizer)
	if !ok {
		return nil
	}
	expected := uz.Expected(p)
	return slices.DeleteFunc(slices.Clone(names), func(n string) bool { return !contains(expected, n) })
}
