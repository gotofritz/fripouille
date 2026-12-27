package strand

import (
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// makeStrand is the make strand: Makefiles and *.mk files, split into
// targets. It reads text only; it never runs make.
type makeStrand struct{}

func (makeStrand) Name() string { return "make" }

func (makeStrand) Includes(rel string) bool {
	base := path.Base(rel)
	return !inAgentFolder(rel) && (contains(makefileNames(), base) || strings.HasSuffix(base, ".mk") && base != ".mk")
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

func (makeStrand) CanRequire(item string) bool {
	return slices.ContainsFunc(requiredTargets(), func(r Required) bool { return r.Target == item })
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
// A target in several rules is one item, unless more than one has a recipe:
// make then uses only the last.
func (makeStrand) Items(content string) []Item {
	var items []Item
	var bare []bool // for each item, whether its rule has no recipe
	var comments, block []string
	var names []string
	inDefine, continued := false, false
	rule, recipe := "", false // the current rule line, continuations joined, and whether it has a recipe
	last := 0                 // the first item of the last rule, while a recipe may still follow
	flush := func() {
		if names == nil {
			return
		}
		text := []byte(strings.Join(block, "\n") + "\n")
		last = len(items)
		for _, n := range names {
			items = append(items, Item{Name: n, Text: text, Addition: !recipe && onlyPrerequisites(rule)})
			bare = append(bare, !recipe && !recipeOnLine(rule))
		}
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
				for i := last; i < len(items); i++ {
					items[i].Addition, bare[i] = false, false
				}
			}
		case strings.HasPrefix(line, "define ") || line == "define":
			flush()
			comments = nil
			inDefine = true
		default:
			flush()
			last = len(items)
			if targets, ok := ruleTargets(line); ok {
				names, rule, recipe = targets, line, false
				block = append(append(block, comments...), line)
			}
			comments = nil
		}
		continued = names != nil && strings.HasSuffix(line, `\`)
	}
	flush()
	return joinRules(items, bare)
}

// joinRules makes one item of a target's rules when at most one of them has a
// recipe; bare says, for each item, that its rule has none.
func joinRules(items []Item, bare []bool) []Item {
	recipes := map[string]int{}
	for i, it := range items {
		if !bare[i] {
			recipes[it.Name]++
		}
	}
	var out []Item
	at := map[string]int{}
	for _, it := range items {
		i, seen := at[it.Name]
		if !seen || recipes[it.Name] > 1 {
			at[it.Name] = len(out)
			out = append(out, it)
			continue
		}
		out[i].Text = append(slices.Clone(out[i].Text), it.Text...)
		out[i].Addition = out[i].Addition && it.Addition
	}
	return out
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
	return afterColon(rule) != "" && !recipeOnLine(rule)
}

// recipeOnLine reports whether a rule line has a recipe after a ";".
func recipeOnLine(rule string) bool { return strings.Contains(afterColon(rule), ";") }

// afterColon is what a rule line has after its targets, without a comment.
func afterColon(rule string) string {
	rule, _, _ = strings.Cut(rule, "#")
	_, rest, _ := strings.Cut(rule, ":")
	return strings.TrimSpace(strings.TrimPrefix(rest, ":"))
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

func (makeStrand) Expected(p Place) []string {
	out := append([]string(nil), p.Languages...)
	for _, name := range makefileNames() {
		if contains(p.Files, name) {
			out = append(out, commonInclude)
			break
		}
	}
	sort.Strings(out)
	return out
}

func makefileNames() []string { return []string{"Makefile", "makefile", "GNUmakefile"} }
