package strand

import (
	"regexp"
	"slices"
	"strings"
)

const (
	swiftlintShared = "swiftlint.shared.yml"
	tsconfigShared  = "tsconfig.shared.json"
	eslintShared    = "eslint.shared.js"
	eslintExtension = "eslint.extension.js"
	vitestExtension = "vitest.extension.js"

	packageJSON = "package.json"
	moduleType  = `"type": "module"`
)

// ownFile is a file of the repository's own that has to name shared ones, for
// a tool that starts from several files.
type ownFile struct {
	// names are what the tool reads, in its order. frip writes the first.
	names []string
	uses  []use
	// comment starts a line that is a comment.
	comment string
	// first is what a first version says, for the units a component has.
	first func(has func(unit string) bool) string
}

// use is what the file has to say to use a unit.
type use struct {
	unit string
	// name is looked for in a line of the file.
	name *regexp.Regexp
	// missing names it in a report, and text is what to add.
	missing, text string
}

func ownFiles() []ownFile {
	path := func(unit, file, text string) use {
		return use{unit: unit, name: regexp.MustCompile(`["']\./` + regexp.QuoteMeta(file) + `["']`), missing: "./" + file, text: text}
	}
	const (
		first     = "import { first, last } from \"./" + eslintShared + "\";\n"
		extension = "import { extension } from \"./" + eslintExtension + "\";\n"
	)
	return []ownFile{
		{
			names: []string{"eslint.config.js", "eslint.config.mjs", "eslint.config.cjs", "eslint.config.ts", "eslint.config.mts", "eslint.config.cts"},
			uses: []use{
				path("browser-extension", eslintExtension, extension+"// ...extension goes in the exported list, before the rules of your own.\n"),
				path("eslint", eslintShared, first+"// ...first goes at the start of the exported list, and ...last at its end.\n"),
			},
			comment: "//",
			first: func(has func(string) bool) string {
				var imports string
				var list []string
				if has("browser-extension") {
					imports, list = extension, []string{"...extension"}
				}
				if has("eslint") {
					imports, list = imports+first, append(append([]string{"...first"}, list...), "...last")
				}
				return imports + "\n// frip manages the shared files. This repository's own rules go before\n" +
					"// ...last, which turns off what Prettier decides.\nexport default [" + strings.Join(list, ", ") + "];\n"
			},
		},
		{
			names: []string{".swiftlint.yml"},
			uses: []use{{
				unit: "swiftlint", name: regexp.MustCompile(`^parent_config:\s*["']?` + regexp.QuoteMeta(swiftlintShared) + `["']?\s*(#.*)?$`),
				missing: "parent_config: " + swiftlintShared, text: "parent_config: " + swiftlintShared + "\n",
			}},
			comment: "#",
			first: func(func(string) bool) string {
				return "# The shared rules. frip manages that file: what this repository does\n" +
					"# differently goes below, and adds to it.\nparent_config: " + swiftlintShared + "\n"
			},
		},
		{
			names:   []string{"tsconfig.json"},
			uses:    []use{path("typescript", tsconfigShared, "\"extends\": \"./"+tsconfigShared+"\"\n// or, beside another file: \"extends\": [\"./other.json\", \"./"+tsconfigShared+"\"]\n")},
			comment: "//",
			first: func(has func(string) bool) string {
				if has("browser-extension") {
					return "{\n  \"extends\": [\"./.wxt/tsconfig.json\", \"./" + tsconfigShared + "\"],\n" +
						"  \"include\": [\".wxt/wxt.d.ts\", \"**/*.ts\", \"**/*.svelte\"],\n  \"exclude\": [\"node_modules\", \".output\", \"coverage\"]\n}\n"
				}
				return "{\n  \"extends\": \"./" + tsconfigShared + "\"\n}\n"
			},
		},
		{
			names: []string{"vitest.config.ts", "vitest.config.mts", "vitest.config.cts", "vitest.config.js", "vitest.config.mjs", "vitest.config.cjs"},
			uses: []use{path("browser-extension", vitestExtension,
				"import { mergeConfig } from \"vitest/config\";\n\nimport shared from \"./"+vitestExtension+"\";\n\n"+
					"// Your own settings go in the second argument.\nexport default mergeConfig(shared, {});\n")},
			comment: "//",
			first: func(func(string) bool) string {
				return "import { mergeConfig } from \"vitest/config\";\n\nimport shared from \"./" + vitestExtension + "\";\n\n" +
					"// frip manages the shared file. This repository's own settings go in the\n// second argument, and add to it.\nexport default mergeConfig(shared, {});\n"
			},
		},
	}
}

// find is the file the tool reads and its text, or the first name when there
// is none.
func (o ownFile) find(read func(file string) string) (name, content string) {
	for _, n := range o.names {
		if c := read(n); c != "" {
			return n, c
		}
	}
	return o.names[0], ""
}

// says reports whether a line of content, but no comment, matches u.
func (o ownFile) says(content string, u use) bool {
	return slices.ContainsFunc(normalise(content), func(line string) bool {
		return !strings.HasPrefix(strings.TrimSpace(line), o.comment) && u.name.MatchString(line)
	})
}

func ownGaps(units []string, read func(file string) string) []Gap {
	var out []Gap
	for _, o := range ownFiles() {
		name, content := o.find(read)
		gap := Gap{File: name}
		for _, u := range o.uses {
			if contains(units, u.unit) && !o.says(content, u) {
				gap.Missing = append(gap.Missing, u.missing)
				gap.Text += u.text
			}
		}
		if gap.Missing != nil {
			out = append(out, gap)
		}
	}
	return append(out, packageGaps(units, read)...)
}

// ownStarters are the files that the units called units need and that are not
// there. They also use the units that the component has already.
func ownStarters(units []string, read func(file string) string) map[string]string {
	has := func(unit string) bool {
		return contains(units, unit) || read(toolingStrand{}.Main(unit)) != ""
	}
	out := map[string]string{}
	for _, o := range ownFiles() {
		needed := slices.ContainsFunc(o.uses, func(u use) bool { return contains(units, u.unit) })
		if name, content := o.find(read); needed && content == "" {
			out[name] = o.first(has)
		}
	}
	return out
}

// packageGaps says what package.json lacks for the shared files to load.
func packageGaps(units []string, read func(file string) string) []Gap {
	content := read(packageJSON)
	names := func(key string) bool {
		return regexp.MustCompile(regexp.QuoteMeta(`"`+key+`"`) + `\s*:`).MatchString(content)
	}
	var packages []string
	module := false
	for _, u := range toolingUnits() {
		if !contains(units, u.name) {
			continue
		}
		module = module || u.packages != nil
		for _, p := range u.packages {
			if !names(p) && !contains(packages, p) {
				packages = append(packages, p)
			}
		}
	}
	slices.Sort(packages)
	gap := Gap{File: packageJSON, Ask: "The shared settings do not load yet. frip installs nothing, so do this in the folder of " + packageJSON + ":"}
	if module && !regexp.MustCompile(`"type"\s*:\s*"module"`).MatchString(content) {
		gap.Missing = append(gap.Missing, moduleType)
		gap.Text += "# Add to " + packageJSON + ":\n" + moduleType + "\n"
	}
	if packages != nil {
		gap.Missing = append(gap.Missing, packages...)
		gap.Text += "pnpm add -D " + strings.Join(packages, " ") + "\n"
	}
	if gap.Missing == nil {
		return nil
	}
	return []Gap{gap}
}
