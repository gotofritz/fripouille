package strand

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

// Makefile is a first Makefile for a component with the given shared
// includes, the text of each by its name. A setting an include cannot do
// without gets a commented line, with the include's own message, rather than
// a guess.
func Makefile(includes map[string]string) string {
	names := make([]string, 0, len(includes))
	for n := range includes {
		names = append(names, n)
	}
	sortIncludes(names)
	var settings, lines strings.Builder
	for _, n := range names {
		for _, m := range neededSetting.FindAllStringSubmatch(includes[n], -1) {
			fmt.Fprintf(&settings, "# %s\n# %s :=\n\n", m[2], m[1])
		}
		lines.WriteString(includeLine(n) + "\n")
	}
	return settings.String() + lines.String()
}

// neededSetting matches a setting that stops make when it has no value:
// "BIN ?= $(error BIN is not set)".
var neededSetting = regexp.MustCompile(`(?m)^([A-Za-z_][A-Za-z0-9_]*)[ \t]*\?=[ \t]*\$\(error[ \t]+(.*)\)[ \t]*\r?$`)

func includeLine(name string) string { return "include " + makeStrand{}.Main(name) }

// sortIncludes puts the one for every repository first.
func sortIncludes(names []string) {
	sort.Slice(names, func(i, j int) bool {
		if (names[i] == commonInclude) != (names[j] == commonInclude) {
			return names[i] == commonInclude
		}
		return names[i] < names[j]
	})
}

// MissingIncludes are the lines a Makefile lacks to include the shared
// includes of these names.
func MissingIncludes(makefile string, names []string) []string {
	var patterns []string
	for _, line := range normalise(makefile) {
		line, _, _ = strings.Cut(line, "#")
		m := includeDirective.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, f := range strings.Fields(strings.ReplaceAll(m[1], "$(wildcard ", "")) {
			patterns = append(patterns, path.Clean(strings.TrimSuffix(f, ")")))
		}
	}
	names = append([]string(nil), names...)
	sortIncludes(names)
	var out []string
	for _, n := range names {
		included := false
		for _, p := range patterns {
			if ok, err := path.Match(p, makeStrand{}.Main(n)); ok && err == nil {
				included = true
			}
		}
		if !included {
			out = append(out, includeLine(n))
		}
	}
	return out
}

var includeDirective = regexp.MustCompile(`^ *[-s]?include[ \t]+(.*)$`)

// MakefileAmong is the name of the Makefile among a component's files, ""
// when it has none.
func MakefileAmong(files []string) string {
	for _, name := range makefileNames() {
		if contains(files, name) {
			return name
		}
	}
	return ""
}
