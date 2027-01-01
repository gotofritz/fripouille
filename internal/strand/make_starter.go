package strand

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Include is a shared include that a component's Makefile uses.
type Include struct {
	// Name is the unit's.
	Name string
	// Folder is where it is, from the component's folder: "" there, or "..".
	Folder string
	// Text is what it says. Only Makefile reads it.
	Text string
}

func (i Include) path() string { return path.Join(i.Folder, makeStrand{}.Main(i.Name)) }

func (i Include) line() string { return "include " + i.path() }

// Makefile is a first Makefile for a component with the given shared
// includes. A setting an include cannot do without gets a commented line, with
// the include's own message, rather than a guess.
func Makefile(includes []Include) string {
	var settings, lines strings.Builder
	for _, i := range sorted(includes) {
		for _, m := range neededSetting.FindAllStringSubmatch(i.Text, -1) {
			fmt.Fprintf(&settings, "# %s\n# %s :=\n\n", m[2], m[1])
		}
		lines.WriteString(i.line() + "\n")
	}
	return settings.String() + lines.String()
}

// neededSetting matches a setting that stops make when it has no value:
// "BIN ?= $(error BIN is not set)".
var neededSetting = regexp.MustCompile(`(?m)^([A-Za-z_][A-Za-z0-9_]*)[ \t]*\?=[ \t]*\$\(error[ \t]+(.*)\)[ \t]*\r?$`)

// sorted puts the one for every repository first.
func sorted(includes []Include) []Include {
	out := slices.Clone(includes)
	slices.SortFunc(out, func(a, b Include) int {
		if (a.Name == commonInclude) != (b.Name == commonInclude) {
			if a.Name == commonInclude {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

// MissingIncludes are the lines a Makefile lacks to use includes.
func MissingIncludes(makefile string, includes []Include) []string {
	var out []string
	for _, i := range sorted(includes) {
		if !(makeStrand{}).Included(makefile, i.path()) {
			out = append(out, i.line())
		}
	}
	return out
}

func (makeStrand) Included(content, file string) bool {
	for _, line := range normalise(content) {
		line, _, _ = strings.Cut(line, "#")
		m := includeDirective.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, f := range strings.Fields(strings.ReplaceAll(m[1], "$(wildcard ", "")) {
			if ok, err := path.Match(path.Clean(strings.TrimSuffix(f, ")")), file); ok && err == nil {
				return true
			}
		}
	}
	return false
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

var unsetSetting = regexp.MustCompile(`(?m)^# ([A-Za-z_][A-Za-z0-9_]*) :=$`)

// UnsetSettings are the settings that Makefile left for the user to give.
func UnsetSettings(makefile string) []string {
	var out []string
	for _, m := range unsetSetting.FindAllStringSubmatch(makefile, -1) {
		out = append(out, m[1])
	}
	return out
}
