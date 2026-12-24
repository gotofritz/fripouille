package strand

import (
	"path"
	"regexp"
	"strings"
)

// makeStrand is the make strand: Makefiles and *.mk files, split into
// targets. It reads text only; it never runs make.
type makeStrand struct{}

func (makeStrand) Name() string { return "make" }

func (makeStrand) Includes(rel string) bool {
	switch base := path.Base(rel); base {
	case "Makefile", "makefile", "GNUmakefile":
		return true
	default:
		return strings.HasSuffix(base, ".mk") && base != ".mk"
	}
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

// directives start lines that are never rules.
var directives = regexp.MustCompile(`^-?(ifeq|ifneq|ifdef|ifndef|else|endif|include|sinclude|export|unexport|override|vpath)\b`)

// Items splits a Makefile into targets. A target's block is the comment
// lines directly above its rule line, the rule line, and the recipe lines
// after it. A rule naming several targets gives each the same block.
// Special targets (".PHONY") and pattern rules ("%.o") are not targets.
func (makeStrand) Items(content string) []Item {
	var items []Item
	var comments, block []string
	var names []string
	inDefine, continued := false, false
	flush := func() {
		text := []byte(strings.Join(block, "\n") + "\n")
		for _, n := range names {
			items = append(items, Item{Name: n, Text: text})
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
		case continued || (strings.HasPrefix(line, "\t") && names != nil):
			block = append(block, line)
		case strings.HasPrefix(line, "#"):
			flush()
			comments = append(comments, line)
		case line == "" || strings.HasPrefix(line, "\t"):
			flush()
			comments = nil
		case strings.HasPrefix(line, "define ") || line == "define":
			flush()
			comments = nil
			inDefine = true
		default:
			flush()
			if targets, ok := ruleTargets(line); ok {
				names = targets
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
	if m == nil || strings.HasPrefix(m[2], "=") || strings.HasPrefix(m[2], ":=") {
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
