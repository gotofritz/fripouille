// Package stack finds a project's components and detects, from file names
// alone, each component's languages, tools and function. It works on a list
// of paths and never touches the filesystem.
package stack

import (
	"path"
	"sort"
	"strings"
)

// Unknown is the function of a component whose file names tell nothing.
const Unknown = "unknown"

// Options configures Find.
type Options struct {
	// MaxDepth is how many folder levels below the project root a
	// component may sit; the root itself is level 0.
	MaxDepth int
}

// Component is a folder holding a manifest.
type Component struct {
	// Path is the folder relative to the project root, "." for the root.
	Path      string
	Languages []string
	Tools     []string
	Function  string
	// Evidence lists the paths, relative to the project root, that gave
	// the languages, tools and function.
	Evidence []string
}

// rule tags a component when one of its globs matches a path relative to
// the component folder. A glob without "/" only matches direct entries.
type rule struct {
	tag   string
	globs []string
}

func manifestGlobs() []string {
	return []string{
		"go.mod", "package.json", "pyproject.toml", "setup.py", "requirements.txt",
		"Package.swift", "Cargo.toml", "lakefile.lean", "lakefile.toml",
		"*.xcodeproj", "*.xcworkspace", "*.tf",
	}
}

func languageRules() []rule {
	return []rule{
		{"go", []string{"go.mod"}},
		{"lean", []string{"lakefile.lean", "lakefile.toml", "lean-toolchain"}},
		{"python", []string{"pyproject.toml", "setup.py", "requirements*.txt"}},
		{"rust", []string{"Cargo.toml"}},
		{"swift", []string{"Package.swift", "*.xcodeproj", "*.xcworkspace"}},
		{"terraform", []string{"*.tf"}},
		{"typescript", []string{"tsconfig*.json"}},
		// javascript is package.json without typescript: see languages.
	}
}

func toolRules() []rule {
	return []rule{
		{"bun", []string{"bun.lock", "bun.lockb"}},
		{"docker", []string{"Dockerfile"}},
		{"make", []string{"Makefile", "makefile", "GNUmakefile"}},
		{"npm", []string{"package-lock.json"}},
		{"pnpm", []string{"pnpm-lock.yaml"}},
		{"poetry", []string{"poetry.lock"}},
		{"uv", []string{"uv.lock"}},
		{"yarn", []string{"yarn.lock"}},
	}
}

// functionRules are tried in order; the first match wins.
func functionRules() []rule {
	return []rule{
		{"browser-extension", []string{"wxt.config.*"}},
		{"django-app", []string{"manage.py"}},
		{"app", []string{"*.xcodeproj", "*.xcworkspace"}},
		{"spa", []string{"vite.config.*"}},
		{"cli", []string{"main.go", "cmd/*/main.go"}},
	}
}

// Languages returns the languages Find can detect, sorted. Each call
// returns a new slice.
func Languages() []string {
	out := []string{"javascript"} // the one without a rule: see languageRules
	for _, r := range languageRules() {
		out = append(out, r.tag)
	}
	sort.Strings(out)
	return out
}

// Functions returns the known function names, sorted. Each call returns a
// new slice.
func Functions() []string {
	return []string{"app", "browser-extension", "cli", "django-app", "fastapi-app", "github-settings", "library", "rest-server", "spa", Unknown}
}

// IsFunction reports whether name is a known function.
func IsFunction(name string) bool {
	for _, f := range Functions() {
		if f == name {
			return true
		}
	}
	return false
}

// Find returns the components among files (slash-separated paths relative
// to the project root), sorted by path.
func Find(files []string, opts Options) []Component {
	entries := withFolders(files)
	folders := componentFolders(entries, opts.MaxDepth)
	comps := make([]Component, 0, len(folders))
	for _, dir := range folders {
		comps = append(comps, detect(dir, relativeTo(dir, entries)))
	}
	return comps
}

// withFolders returns every file plus every folder above it, so folder
// markers such as *.xcodeproj can be matched like files.
func withFolders(files []string) []string {
	seen := map[string]bool{}
	for _, f := range files {
		f = strings.Trim(path.Clean(f), "/")
		for p := f; p != "." && p != ""; p = path.Dir(p) {
			seen[p] = true
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func componentFolders(entries []string, maxDepth int) []string {
	tfOnly := map[string]bool{}
	other := map[string]bool{}
	for _, e := range entries {
		name := path.Base(e)
		if !matchAny(manifestGlobs(), name) {
			continue
		}
		dir := path.Dir(e)
		if depth(dir) > maxDepth {
			continue
		}
		if strings.HasSuffix(name, ".tf") {
			tfOnly[dir] = true
		} else {
			other[dir] = true
		}
	}
	var folders []string
	for dir := range other {
		folders = append(folders, dir)
	}
	for dir := range tfOnly {
		if !other[dir] {
			folders = append(folders, dir)
		}
	}
	sort.Strings(folders)
	// A Terraform-only folder below another Terraform folder is a module of
	// it, not a component of its own.
	out := folders[:0]
	for _, dir := range folders {
		if !other[dir] && tfOnly[dir] && hasTerraformAncestor(dir, tfOnly) {
			continue
		}
		out = append(out, dir)
	}
	return append([]string{}, out...)
}

func hasTerraformAncestor(dir string, tf map[string]bool) bool {
	if dir == "." {
		return false
	}
	for p := path.Dir(dir); ; p = path.Dir(p) {
		if tf[p] {
			return true
		}
		if p == "." {
			return false
		}
	}
}

func depth(dir string) int {
	if dir == "." {
		return 0
	}
	return strings.Count(dir, "/") + 1
}

// relativeTo returns the entries below dir, as paths relative to dir.
func relativeTo(dir string, entries []string) []string {
	var out []string
	for _, e := range entries {
		switch {
		case dir == ".":
			out = append(out, e)
		case strings.HasPrefix(e, dir+"/"):
			out = append(out, strings.TrimPrefix(e, dir+"/"))
		}
	}
	return out
}

func detect(dir string, rel []string) Component {
	c := Component{Path: dir, Languages: []string{}, Tools: []string{}, Function: Unknown}
	evidence := map[string]bool{}
	tag := func(rules []rule) []string {
		tags := []string{}
		for _, r := range rules {
			if hits := matches(r.globs, rel); len(hits) > 0 {
				tags = append(tags, r.tag)
				for _, h := range hits {
					evidence[h] = true
				}
			}
		}
		return tags
	}
	c.Languages = tag(languageRules())
	if hits := matches([]string{"package.json"}, rel); len(hits) > 0 {
		evidence[hits[0]] = true
		if !contains(c.Languages, "typescript") {
			c.Languages = append(c.Languages, "javascript")
			sort.Strings(c.Languages)
		}
	}
	c.Tools = tag(toolRules())
	for _, r := range functionRules() {
		if hits := matches(r.globs, rel); len(hits) > 0 {
			c.Function = r.tag
			for _, h := range hits {
				evidence[h] = true
			}
			break
		}
	}
	c.Evidence = []string{}
	for e := range evidence {
		c.Evidence = append(c.Evidence, path.Join(dir, e))
	}
	sort.Strings(c.Evidence)
	return c
}

// matches returns the entries matching any glob. A glob only matches
// entries with the same number of path segments.
func matches(globs, rel []string) []string {
	var hits []string
	for _, e := range rel {
		if matchAny(globs, e) {
			hits = append(hits, e)
		}
	}
	return hits
}

func matchAny(globs []string, name string) bool {
	for _, g := range globs {
		if ok, _ := path.Match(g, name); ok {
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
