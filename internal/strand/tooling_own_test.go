package strand_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

const (
	parentLine   = "parent_config: swiftlint.shared.yml"
	ownSwift     = ".swiftlint.yml"
	ownESLint    = "eslint.config.js"
	ownVitest    = "vitest.config.ts"
	ownTSConfig  = "tsconfig.json"
	npm          = "package.json"
	importShared = `import { first, last } from "./eslint.shared.js";`
	importExt    = `import { extension } from "./eslint.extension.js";`
	importVitest = `import shared from "./vitest.extension.js";`
)

// allPackages names every package that the shared files import.
const allPackages = `{
  "type": "module",
  "devDependencies": {
    "@eslint/js": "1", "@sveltejs/vite-plugin-svelte": "1", "@testing-library/jest-dom": "1",
    "@testing-library/svelte": "1", "@vitest/coverage-v8": "1", "eslint": "1", "eslint-config-prettier": "1", "eslint-plugin-svelte": "1",
    "globals": "1", "jsdom": "1", "prettier-plugin-svelte": "1", "svelte": "1", "typescript-eslint": "1", "vitest": "1", "wxt": "1"
  }
}
`

func extensionUnits() []string { return []string{"browser-extension", "eslint", "typescript"} }

func lacks(gaps []strand.Gap) map[string][]string {
	out := map[string][]string{}
	for _, g := range gaps {
		out[g.File] = append(out[g.File], g.Missing...)
	}
	return out
}

func TestTooling_ownFilesThatDoNotUseTheSharedOnes(t *testing.T) {
	for name, tt := range map[string]struct {
		units []string
		files map[string]string
		want  map[string][]string
	}{
		"swiftlint, line missing": {
			[]string{"swiftlint", "swift-format"}, map[string]string{ownSwift: "included:\n  - Sources\n"},
			map[string][]string{ownSwift: {parentLine}},
		},
		"swiftlint, line in a comment": {
			[]string{"swiftlint"}, map[string]string{ownSwift: "# " + parentLine + "\n"},
			map[string][]string{ownSwift: {parentLine}},
		},
		"swiftlint, line there": {
			[]string{"swiftlint"}, map[string]string{ownSwift: "included: [Sources]\r\nparent_config: \"swiftlint.shared.yml\" # shared\r\n"}, nil,
		},
		"swift-format needs nothing": {[]string{"swift-format"}, nil, nil},
		"tsconfig with options of its own": {
			[]string{"typescript"},
			map[string]string{ownTSConfig: `{"extends": ["./.wxt/tsconfig.json", "./tsconfig.shared.json"], "compilerOptions": {"allowJs": true}}`}, nil,
		},
		"tsconfig without it": {
			[]string{"typescript"}, map[string]string{ownTSConfig: "{\n  // ./tsconfig.shared.json\n  \"extends\": \"./.wxt/tsconfig.json\"\n}\n"},
			map[string][]string{ownTSConfig: {"./tsconfig.shared.json"}},
		},
		"both imports missing are one gap": {
			[]string{"browser-extension", "eslint"},
			map[string]string{ownESLint: "export default [];\n", ownVitest: importVitest, npm: allPackages},
			map[string][]string{ownESLint: {"./eslint.extension.js", "./eslint.shared.js"}},
		},
		"one of two files": {
			[]string{"browser-extension"},
			map[string]string{ownESLint: importExt, ownVitest: "export default {};\n", npm: allPackages},
			map[string][]string{ownVitest: {"./vitest.extension.js"}},
		},
		"another name that the tool reads": {
			[]string{"eslint"}, map[string]string{"eslint.config.mjs": "export default [];\n", npm: allPackages},
			map[string][]string{"eslint.config.mjs": {"./eslint.shared.js"}},
		},
		"packages": {
			[]string{"eslint"},
			map[string]string{ownESLint: importShared, npm: `{"type": "module", "devDependencies": {"@eslint/js": "1", "eslint": "1", "typescript-eslint": "1"}}`},
			map[string][]string{npm: {"eslint-config-prettier"}},
		},
		"module type": {
			[]string{"eslint"},
			map[string]string{ownESLint: importShared, npm: strings.Replace(allPackages, `"type": "module",`, "", 1)},
			map[string][]string{npm: {`"type": "module"`}},
		},
		"nothing missing": {
			extensionUnits(),
			map[string]string{
				ownESLint: importExt + "\n" + importShared, ownVitest: importVitest, npm: allPackages,
				ownTSConfig: `{"extends": "./tsconfig.shared.json"}`,
			}, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			gaps := toolingWirer(t).Gaps(tt.units, func(f string) string { return tt.files[f] })
			if got := lacks(gaps); !maps.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Gaps() lack %v, want %v", got, tt.want)
			}
			seen := map[string]bool{}
			for _, g := range gaps {
				if seen[g.File] {
					t.Errorf("%s has two gaps", g.File)
				}
				seen[g.File] = true
				for _, m := range g.Missing {
					if !strings.Contains(g.Text, m) {
						t.Errorf("the text for %s does not have %s:\n%s", g.File, m, g.Text)
					}
				}
			}
		})
	}
}

func TestTooling_firstOwnFiles(t *testing.T) {
	for name, tt := range map[string]struct {
		units []string
		files map[string]string
		want  []string
	}{
		"swift":                       {[]string{"swiftlint", "swift-format"}, nil, []string{ownSwift}},
		"swift, there":                {[]string{"swiftlint"}, map[string]string{ownSwift: "x\n"}, nil},
		"web page":                    {[]string{"eslint", "typescript"}, nil, []string{ownESLint, ownTSConfig}},
		"extension":                   {extensionUnits(), nil, []string{ownESLint, ownTSConfig, ownVitest}},
		"extension with its own":      {extensionUnits(), map[string]string{ownESLint: "x\n", ownTSConfig: "{}\n", ownVitest: "x\n"}, nil},
		"another name":                {[]string{"eslint"}, map[string]string{"eslint.config.mjs": "x\n"}, nil},
		"golangci-lint has none":      {[]string{"golangci-lint"}, nil, nil},
		"eslint, with the other unit": {[]string{"eslint"}, map[string]string{"eslint.extension.js": "x\n"}, []string{ownESLint}},
	} {
		t.Run(name, func(t *testing.T) {
			w := toolingWirer(t)
			starters := w.Starters(tt.units, func(f string) string { return tt.files[f] })
			if got := slices.Sorted(maps.Keys(starters)); !slices.Equal(got, tt.want) {
				t.Fatalf("Starters() = %v, want %v", got, tt.want)
			}
			after := func(f string) string {
				if s, ok := starters[f]; ok {
					return s
				}
				if f == npm {
					return allPackages
				}
				return tt.files[f]
			}
			for _, g := range w.Gaps(tt.units, after) {
				if _, ok := starters[g.File]; ok {
					t.Errorf("the first %s lacks %v", g.File, g.Missing)
				}
			}
			own, extension := starters[ownESLint], slices.Contains(tt.units, "browser-extension") || tt.files["eslint.extension.js"] != ""
			if own != "" && (strings.Contains(own, importExt) != extension || !strings.Contains(own, "...last]")) {
				t.Errorf("%s = %s", ownESLint, own)
			}
		})
	}
}
