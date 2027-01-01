package strand

import (
	"bytes"
	"encoding/json"
	"path"
	"slices"
	"strings"
)

// agentsStrand is the agents strand: the files that tell coding agents how to
// work in a repository, whichever agent reads them.
type agentsStrand struct{}

const (
	rulesDir     = ".agents/rules/"
	skillsDir    = ".agents/skills/"
	skillLinks   = ".claude/skills/" // where Claude Code looks for skills
	hooksDir     = ".claude/hooks/"
	agentsFile   = "AGENTS.md"
	claudeFile   = "CLAUDE.md"
	settingsFile = ".claude/settings.json"
)

func (agentsStrand) Name() string { return "agents" }

// Includes leaves out the files a person keeps for themselves.
func (agentsStrand) Includes(rel string) bool {
	base := path.Base(rel)
	if strings.Contains(base, ".local.") {
		return false
	}
	return inAgentFolder(rel) || rel == ".mcp.json" || contains([]string{agentsFile, claudeFile, "GEMINI.md"}, base)
}

// inAgentFolder reports whether rel is in a folder that is the agents
// strand's, whatever the file.
func inAgentFolder(rel string) bool {
	top, _, inside := strings.Cut(rel, "/")
	return inside && contains([]string{".agents", ".claude", ".gemini"}, top)
}

// agentsUnit is a unit of the agents strand: a rule, a skill and hooks that
// make sense only together, as far as it has them.
type agentsUnit struct {
	name string
	// rule is true when it has a rule.
	rule bool
	// skill is true when it has the skill of its name, and family when it also
	// has those whose names start with it: "openspec-explore".
	skill, family bool
	hooks         []agentHook
	// languages and tags are those it is for; nil when it is for every
	// repository.
	languages, tags []string
}

// agentHook is a script in hooksDir.
type agentHook struct {
	file string
	// event is when Claude Code runs it, "" for one that other hooks read, and
	// matcher the tools or sources it is for.
	event, matcher string
}

// agentsUnits are the units. Those for every repository come first, in the
// order an AGENTS.md imports their rules.
func agentsUnits() []agentsUnit {
	const beforeTool = "PreToolUse"
	// mode is a skill that hooks keep switched on.
	mode := func(name string) agentsUnit {
		return agentsUnit{name: name, skill: true, family: true, hooks: []agentHook{
			{file: name + "-activate.sh", event: "SessionStart", matcher: "*"},
			{file: name + "-config.sh"},
			{file: name + "-mode-tracker.sh", event: "UserPromptSubmit"},
		}}
	}
	return []agentsUnit{
		{name: "common", rule: true, hooks: []agentHook{
			{file: "check-branch-name.sh", event: beforeTool, matcher: "Bash"},
			{file: "check-shared-files.sh", event: beforeTool, matcher: "Write|Edit"},
		}},
		{name: "tdd", rule: true, skill: true, hooks: []agentHook{{file: "check-tdd.sh", event: beforeTool, matcher: "Write|Edit"}}},
		{name: "openspec", rule: true, skill: true, family: true},
		mode("troglodyte"),
		mode("ponytail"),
		{name: "deai", skill: true},
		{name: "share-improvement", skill: true},
		{name: "go", rule: true, languages: []string{"go"}},
		{name: "python", rule: true, languages: []string{"python"}},
		{name: "rust", rule: true, languages: []string{"rust"}},
		{name: "swift", rule: true, languages: []string{"swift"}},
		{name: "typescript", rule: true, languages: []string{"typescript"}},
		{name: "cli", rule: true, tags: []string{"cli"}},
		{name: "django", rule: true, tags: []string{"django"}},
		{name: "fastapi", rule: true, tags: []string{"fastapi"}},
		{name: "starlette", rule: true, tags: []string{"starlette"}},
		{name: "htmx", rule: true, tags: []string{"htmx"}},
		{name: "browser-extension", rule: true, tags: []string{"browser-extension"}},
	}
}

// main is the file that makes the unit exist.
func (u agentsUnit) main() string {
	if u.rule {
		return u.ruleFile()
	}
	return skillsDir + u.name + "/SKILL.md"
}

func (u agentsUnit) ruleFile() string { return rulesDir + u.name + ".md" }

func (u agentsUnit) importLine() string { return "@" + u.ruleFile() }

func (u agentsUnit) scope() []string {
	var out []string
	if u.rule {
		out = append(out, u.ruleFile())
	}
	for _, dir := range []string{skillsDir, skillLinks} {
		if u.skill {
			out = append(out, dir+u.name)
		}
		if u.family {
			out = append(out, dir+u.name+"-*")
		}
	}
	for _, h := range u.hooks {
		out = append(out, hooksDir+h.file)
	}
	return out
}

// agentsUnitsNamed are the units called names, in the order of the table.
func agentsUnitsNamed(names []string) []agentsUnit {
	return slices.DeleteFunc(agentsUnits(), func(u agentsUnit) bool { return !contains(names, u.name) })
}

func (agentsStrand) RepositoryWide() bool { return true }

func (agentsStrand) UnitNames([]string) []string {
	return sortedNames(agentsUnits())
}

func sortedNames(units []agentsUnit) []string {
	names := make([]string, 0, len(units))
	for _, u := range units {
		names = append(names, u.name)
	}
	slices.Sort(names)
	return names
}

func (agentsStrand) Main(name string) string {
	for _, u := range agentsUnitsNamed([]string{name}) {
		return u.main()
	}
	return ""
}

func (a agentsStrand) NotUnit(name string, languages []string) string {
	return notUnit(a.Name(), name, a.UnitNames(languages))
}

func (agentsStrand) Units(files, _ []string) []Unit {
	var out []Unit
	for _, au := range agentsUnits() {
		if !contains(files, au.main()) {
			continue
		}
		u := Unit{Name: au.name, Main: au.main(), Scope: au.scope()}
		for _, f := range files {
			if u.Holds(f) {
				u.Files = append(u.Files, f)
			}
		}
		slices.Sort(u.Files)
		out = append(out, u)
	}
	slices.SortFunc(out, func(a, b Unit) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func (agentsStrand) Expected(p Place) []string {
	return sortedNames(slices.DeleteFunc(agentsUnits(), func(u agentsUnit) bool {
		return u.languages != nil && !overlaps(u.languages, p.Languages) || u.tags != nil && !overlaps(u.tags, p.Tags)
	}))
}

// Gaps looks for the text of the imports and of the scripts' paths, and does
// not interpret the files.
func (agentsStrand) Gaps(units []string, read func(file string) string) []Gap {
	imported := map[string]bool{}
	for _, line := range normalise(read(agentsFile)) {
		imported[strings.TrimPrefix(strings.TrimSpace(line), "- ")] = true
	}
	settings := read(settingsFile)
	var imports, scripts []string
	var hooks []agentHook
	for _, u := range agentsUnitsNamed(units) {
		if u.rule && !imported[u.importLine()] {
			imports = append(imports, u.importLine())
		}
		for _, h := range u.hooks {
			if h.event != "" && !strings.Contains(settings, hooksDir+h.file) {
				hooks, scripts = append(hooks, h), append(scripts, hooksDir+h.file)
			}
		}
	}
	var out []Gap
	if len(imports) > 0 {
		out = append(out, Gap{File: agentsFile, Missing: imports, Text: strings.Join(imports, "\n") + "\n"})
	}
	if len(hooks) > 0 {
		out = append(out, Gap{File: settingsFile, Missing: scripts, Text: claudeSettings(hooks)})
	}
	return out
}

// Fill puts imports below the first run of them, as a later one can be an
// example. Without one it does not guess where in the user's text they go.
func (agentsStrand) Fill(g Gap, content string) (string, bool) {
	lines := strings.SplitAfter(content, "\n")
	last := slices.IndexFunc(lines, isRuleImport)
	if g.File != agentsFile || last < 0 {
		return content, false
	}
	for last+1 < len(lines) && isRuleImport(lines[last+1]) {
		last++
	}
	before, _, _ := strings.Cut(lines[last], "@")
	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}
	added := newline + before + strings.Join(g.Missing, newline+before)
	text := strings.TrimRight(lines[last], "\r\n")
	lines[last] = text + added + lines[last][len(text):]
	return strings.Join(lines, ""), true
}

// isRuleImport reports whether line imports a shared rule and nothing else.
func isRuleImport(line string) bool {
	line = strings.TrimPrefix(strings.TrimSpace(line), "- ")
	return strings.HasPrefix(line, "@"+rulesDir) && strings.HasSuffix(line, ".md") && !strings.ContainsAny(line, " \t")
}

func (a agentsStrand) Starters(units []string, _ func(string) string) map[string]string {
	out := map[string]string{}
	for _, g := range a.Gaps(units, func(string) string { return "" }) {
		out[g.File] = g.Text
	}
	if imports, ok := out[agentsFile]; ok {
		out[agentsFile] = "# AGENTS.md\n\nRead these files first. They apply here. frip manages them, so don't edit\nthem here: what this repository does differently goes below, and wins.\n\n" +
			imports + "\n## What this is\n"
		out[claudeFile] = "@" + agentsFile + "\n"
	}
	return out
}

// claudeSettings are Claude Code settings that run hooks and nothing else.
func claudeSettings(hooks []agentHook) string {
	type command struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	}
	type entry struct {
		Matcher string    `json:"matcher,omitempty"`
		Hooks   []command `json:"hooks"`
	}
	events := map[string][]entry{}
	for _, h := range hooks {
		run := command{Type: "command", Command: `bash "$CLAUDE_PROJECT_DIR"/` + hooksDir + h.file}
		events[h.event] = append(events[h.event], entry{Matcher: h.matcher, Hooks: []command{run}})
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{"hooks": events}); err != nil {
		return "" // strings always encode
	}
	return b.String()
}
