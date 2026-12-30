package strand

import (
	"path"
	"slices"
	"strings"
)

// toolingStrand is the tooling strand: the settings of development tools, in
// files that the tools read from a component's folder.
type toolingStrand struct{}

const (
	ruffShared = "ruff.shared.toml"
	ruffFile   = ".ruff.toml"
	pyproject  = "pyproject.toml"
	extendLine = `extend = "` + ruffShared + `"`
)

// ruffFiles are the files ruff looks for, in its order. It also reads
// pyproject.toml, when there is none of them.
func ruffFiles() []string { return []string{ruffFile, "ruff.toml"} }

// toolingUnit is a unit of the tooling strand: one file, for components in one
// language.
type toolingUnit struct {
	name, file, language string
}

// toolingUnits are the units, sorted by name.
func toolingUnits() []toolingUnit {
	return []toolingUnit{
		{name: "golangci-lint", file: ".golangci.yml", language: "go"},
		{name: "ruff", file: ruffShared, language: "python"},
	}
}

func (toolingStrand) Name() string { return "tooling" }

func (toolingStrand) Includes(rel string) bool {
	base := path.Base(rel)
	return !inAgentFolder(rel) && (contains(ruffFiles(), base) ||
		slices.ContainsFunc(toolingUnits(), func(u toolingUnit) bool { return u.file == base }))
}

func (toolingStrand) UnitNames([]string) []string {
	return toolingNames(func(toolingUnit) bool { return true })
}

func toolingNames(keep func(toolingUnit) bool) []string {
	var names []string
	for _, u := range toolingUnits() {
		if keep(u) {
			names = append(names, u.name)
		}
	}
	return names
}

func (toolingStrand) Units(files, _ []string) []Unit {
	var out []Unit
	for _, u := range toolingUnits() {
		if contains(files, u.file) {
			out = append(out, Unit{Name: u.name, Main: u.file, Files: []string{u.file}, Scope: []string{u.file}})
		}
	}
	return out
}

func (toolingStrand) Expected(p Place) []string {
	return toolingNames(func(u toolingUnit) bool { return contains(p.Languages, u.language) })
}

func (toolingStrand) Main(name string) string {
	for _, u := range toolingUnits() {
		if u.name == name {
			return u.file
		}
	}
	return ""
}

func (s toolingStrand) NotUnit(name string, languages []string) string {
	return notUnit(s.Name(), name, s.UnitNames(languages))
}

// Gaps looks for the text of the line and of the table, and does not interpret
// the files.
func (toolingStrand) Gaps(units []string, read func(file string) string) []Gap {
	if !contains(units, "ruff") {
		return nil
	}
	gap := Gap{File: ruffFile, Missing: []string{extendLine}, Text: "# Above the first table:\n" + extendLine + "\n"}
	for _, f := range ruffFiles() {
		if content := read(f); content != "" {
			if extendsShared(content) {
				return nil
			}
			gap.File = f
			return []Gap{gap}
		}
	}
	if hasRuffTable(read(pyproject)) {
		gap.Hides = "the [tool.ruff] settings in " + pyproject
	}
	return []Gap{gap}
}

// extendsShared reports whether the settings start from the shared file. Inside
// a table the line means something else.
func extendsShared(content string) bool {
	for _, line := range normalise(content) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			return false
		}
		line, _, _ = strings.Cut(line, "#")
		if strings.NewReplacer(" ", "", "\t", "", "'", `"`).Replace(line) == `extend="`+ruffShared+`"` {
			return true
		}
	}
	return false
}

func hasRuffTable(content string) bool {
	return slices.ContainsFunc(normalise(content), func(line string) bool {
		line = strings.TrimSpace(line)
		return strings.HasPrefix(line, "[tool.ruff]") || strings.HasPrefix(line, "[tool.ruff.")
	})
}

func (s toolingStrand) Starters(units []string, read func(file string) string) map[string]string {
	for _, f := range ruffFiles() {
		if read(f) != "" {
			return nil
		}
	}
	for _, g := range s.Gaps(units, read) {
		if g.Hides == "" {
			return map[string]string{g.File: "# The shared rules. frip manages that file: what this repository does\n" +
				"# differently goes below. To add rules, use extend-select: select would\n# replace the shared list.\n" + extendLine + "\n"}
		}
	}
	return nil
}
