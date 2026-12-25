package strand

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

// makeStrand is the make strand: Makefiles and *.mk files, split into
// targets. It reads text only; it never runs make.
type makeStrand struct{}

func (makeStrand) Name() string { return "make" }

func (makeStrand) Includes(rel string) bool {
	base := path.Base(rel)
	return contains(makefileNames(), base) || (strings.HasSuffix(base, ".mk") && base != ".mk")
}

// requiredTargets is the table of targets components must have. Adding a
// required target is one row plus a test.
func requiredTargets() []Required {
	return []Required{
		{Target: "help"},
		{Target: "lint"},
		{Target: "qa"},
		{Target: "test"},
		{Target: "install", Languages: []string{"go", "rust", "swift"}},
	}
}

func (makeStrand) Required(languages []string, function string) []string {
	return required(requiredTargets(), languages, function)
}

// ruleLine matches "names: rest"; rest decides whether it is a rule or an
// assignment (":=", "::=").
var ruleLine = regexp.MustCompile(`^([^\s#:=][^:=]*?)\s*:(.*)$`)

// directives start lines that are never rules. A keyword must end the
// word: "export-tsv:" is a target.
var directives = regexp.MustCompile(`^-?(ifeq|ifneq|ifdef|ifndef|else|endif|include|sinclude|export|unexport|override|vpath)([\s(]|$)`)

// targetVariable matches what follows the colon of a target-specific
// variable, "demo: export DB = demo.sqlite3": optional modifiers, then an
// assignment.
var targetVariable = regexp.MustCompile(`^\s*((export|unexport|override|private)\s+)*[^\s=:;#]+\s*(=|:=|::=|\+=|\?=|!=)`)

// Items splits a Makefile into targets. A target's block is the comment
// lines directly above its rule line, the rule line, and the recipe lines
// after it. A rule naming several targets gives each the same block.
// Special targets (".PHONY") and pattern rules ("%.o") are not targets.
// As in make, a recipe may come after blank or comment lines; it is not in
// the block, but the rule then has a recipe and is not an addition.
func (makeStrand) Items(content string) []Item {
	var items []Item
	var comments, block []string
	var names []string
	inDefine, continued := false, false
	rule, recipe := "", false // the current rule line, continuations joined, and whether it has a recipe
	var last []Item           // the items of the last rule, while a recipe may still follow
	flush := func() {
		if names == nil {
			return
		}
		text := []byte(strings.Join(block, "\n") + "\n")
		start := len(items)
		for _, n := range names {
			items = append(items, Item{Name: n, Text: text, Addition: !recipe && onlyPrerequisites(rule)})
		}
		last = items[start:]
		block, names = nil, nil
	}
	for _, line := range normalise(content) {
		switch {
		case inDefine:
			if strings.HasPrefix(strings.TrimSpace(line), "endef") {
				inDefine = false
			}
			continue
		case continued:
			block = append(block, line)
			if !recipe {
				rule = strings.TrimSuffix(rule, `\`) + " " + line
			}
		case strings.HasPrefix(line, "\t") && names != nil:
			block = append(block, line)
			recipe = true
		case strings.HasPrefix(line, "#"):
			flush()
			comments = append(comments, line)
		case line == "" || strings.HasPrefix(line, "\t"):
			flush()
			comments = nil
			if line != "" {
				for i := range last {
					last[i].Addition = false
				}
			}
		case strings.HasPrefix(line, "define ") || line == "define":
			flush()
			comments = nil
			inDefine = true
		default:
			flush()
			last = nil
			if targets, ok := ruleTargets(line); ok {
				names, rule, recipe = targets, line, false
				block = append(append(block, comments...), line)
			}
			comments = nil
		}
		continued = names != nil && strings.HasSuffix(line, `\`)
	}
	flush()
	return items
}

// ruleTargets returns the targets a rule line names, or false when the
// line is not a rule or names only special and pattern targets.
func ruleTargets(line string) ([]string, bool) {
	if directives.MatchString(line) {
		return nil, false
	}
	m := ruleLine.FindStringSubmatch(line)
	if m == nil || strings.HasPrefix(m[2], "=") || strings.HasPrefix(m[2], ":=") || targetVariable.MatchString(m[2]) {
		return nil, false
	}
	var out []string
	for _, n := range strings.Fields(m[1]) {
		if !strings.HasPrefix(n, ".") && !strings.Contains(n, "%") {
			out = append(out, n)
		}
	}
	return out, len(out) > 0
}

// onlyPrerequisites reports whether a rule line names prerequisites and
// has no recipe after a ";".
func onlyPrerequisites(rule string) bool {
	rule, _, _ = strings.Cut(rule, "#")
	_, rest, _ := strings.Cut(rule, ":")
	rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	return rest != "" && !strings.Contains(rest, ";")
}

// Shared includes are "mk/<name>.mk", with helper files in "mk/<name>/".
const (
	includeFolder = "mk"
	commonInclude = "common"
)

func (makeStrand) UnitNames(languages []string) []string {
	names := append([]string{commonInclude}, languages...)
	sort.Strings(names)
	return names
}

func (makeStrand) Main(name string) string { return path.Join(includeFolder, name+".mk") }

func (makeStrand) NotUnit(name string, languages []string) string {
	return name + " is not a shared include: they are named common or after a language (" + strings.Join(languages, ", ") + ")"
}

func (m makeStrand) Units(files, languages []string) []Unit {
	var units []Unit
	for _, name := range m.UnitNames(languages) {
		helpers := path.Join(includeFolder, name)
		u := Unit{Name: name, Main: m.Main(name), Base: includeFolder}
		if !contains(files, u.Main) {
			continue
		}
		for _, f := range files {
			if f == u.Main || strings.HasPrefix(f, helpers+"/") {
				u.Files = append(u.Files, f)
			}
		}
		sort.Strings(u.Files)
		u.Scope = []string{u.Main, helpers}
		units = append(units, u)
	}
	return units
}

func (makeStrand) Expected(languages, files []string) []string {
	out := append([]string(nil), languages...)
	for _, name := range makefileNames() {
		if contains(files, name) {
			out = append(out, commonInclude)
			break
		}
	}
	sort.Strings(out)
	return out
}

func makefileNames() []string { return []string{"Makefile", "makefile", "GNUmakefile"} }
