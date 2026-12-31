package strand

import (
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

// toolingUnit is a unit of the tooling strand, for components in a language or
// with a function.
type toolingUnit struct {
	name string
	// files are the unit's. The first makes it exist.
	files []string
	// languages and functions are those it is for; nil when any will do.
	languages, functions []string
	// block is set for a unit that is a block in its file.
	block *Block
	// packages are those its files need, by the names in package.json.
	packages []string
}

// toolingUnits are the units, sorted by name.
func toolingUnits() []toolingUnit {
	typescript := []string{"typescript"}
	return []toolingUnit{
		{
			name: "browser-extension",
			files: []string{
				eslintExtension, vitestExtension, "vitest.extension.d.ts", "svelte.config.js", ".prettierrc.json",
				"tests/setup/fake-browser.setup.ts", "tests/setup/testing-library.setup.ts",
			},
			functions: []string{"browser-extension"},
			packages: []string{
				"@sveltejs/vite-plugin-svelte", "@testing-library/jest-dom", "@testing-library/svelte", "@vitest/coverage-v8",
				"eslint-plugin-svelte", "globals", "jsdom", "prettier-plugin-svelte", "svelte", "typescript-eslint", "vitest", "wxt",
			},
		},
		{name: "dependabot", block: &Block{File: dependabotFile, empty: "version: 2\nupdates:\n", place: below("updates"), compute: dependabotText}},
		{
			name: "eslint", files: []string{eslintShared}, languages: typescript,
			packages: []string{"@eslint/js", "eslint", "eslint-config-prettier", "typescript-eslint"},
		},
		{name: "gitignore", block: &Block{File: ".gitignore", place: atTop, entry: ignorePattern}},
		{name: "golangci-lint", files: []string{".golangci.yml"}, languages: []string{"go"}},
		{name: "pre-commit", block: &Block{File: preCommitFile, empty: "repos:\n", place: below("repos"), entry: hookID}},
		{name: "ruff", files: []string{ruffShared}, languages: []string{"python"}},
		{name: "swift-format", files: []string{".swift-format"}, languages: []string{"swift"}},
		{name: "swiftlint", files: []string{swiftlintShared, "Tests/.swiftlint.yml"}, languages: []string{"swift"}},
		{name: "typescript", files: []string{tsconfigShared}, languages: typescript},
	}
}

func (toolingStrand) Name() string { return "tooling" }

func (s toolingStrand) Blocks() []Block {
	var out []Block
	for _, u := range toolingUnits() {
		if u.block != nil {
			b := *u.block
			b.Name, b.key = u.name, UnitKey(s, u.name)
			out = append(out, b)
		}
	}
	return out
}

func (toolingStrand) Includes(rel string) bool {
	if inAgentFolder(rel) {
		return false
	}
	if rel == dependabotFile || rel == otherDependabotFile {
		return true
	}
	files := ruffFiles()
	for _, o := range ownFiles() {
		files = append(files, o.names...)
	}
	for _, u := range toolingUnits() {
		if u.block != nil && rel == u.block.File {
			return true
		}
		files = append(files, u.files...)
	}
	return slices.ContainsFunc(files, func(f string) bool { return rel == f || strings.HasSuffix(rel, "/"+f) })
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

// Units takes files that Held has been through.
func (s toolingStrand) Units(files, _ []string) []Unit {
	var out []Unit
	for _, u := range toolingUnits() {
		if u.block != nil {
			if f := u.block.File; contains(files, f) {
				out = append(out, Unit{Name: u.name, Main: f, Files: []string{f}, Scope: []string{f}, Block: UnitKey(s, u.name)})
			}
			continue
		}
		if !contains(files, u.files[0]) {
			continue
		}
		there := slices.DeleteFunc(slices.Clone(u.files), func(f string) bool { return !contains(files, f) })
		slices.Sort(there)
		out = append(out, Unit{Name: u.name, Main: u.files[0], Files: there, Scope: u.files})
	}
	return out
}

func (toolingStrand) Expected(p Place) []string {
	return toolingNames(func(u toolingUnit) bool {
		if u.block != nil {
			return p.Repository
		}
		return (u.languages == nil || overlaps(u.languages, p.Languages)) && (u.functions == nil || overlaps(u.functions, p.Functions))
	})
}

func (toolingStrand) Main(name string) string {
	for _, u := range toolingUnits() {
		if u.name == name && u.block != nil {
			return u.block.File
		}
		if u.name == name {
			return u.files[0]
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
	return append(ruffGaps(units, read), ownGaps(units, read)...)
}

func ruffGaps(units []string, read func(file string) string) []Gap {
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

func (toolingStrand) Starters(units []string, read func(file string) string) map[string]string {
	out := ownStarters(units, read)
	if !contains(units, "ruff") {
		return out
	}
	for _, p := range pythonStarters() {
		if !p.thereAlready(read) {
			out[p.file] = p.first
		}
	}
	for _, f := range ruffFiles() {
		if read(f) != "" {
			return out
		}
	}
	for _, g := range ruffGaps(units, read) {
		if g.Hides == "" {
			out[g.File] = "# The shared rules. frip manages that file: what this repository does\n" +
				"# differently goes below. To add rules, use extend-select: select would\n# replace the shared list.\n" + extendLine + "\n"
		}
	}
	return out
}
