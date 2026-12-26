package strand

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Settings are a repository's settings on GitHub, as far as the settings
// unit has a say in them.
type Settings struct {
	Name, Description, Homepage                     string
	Topics                                          []string
	IsTemplate                                      bool
	HasIssues, HasProjects, HasWiki, HasDiscussions bool
	DefaultBranch                                   string
	// Rulesets are those for branches.
	Rulesets []Ruleset
	// Workflows are the repository's, and NotRequired the names of those that
	// the default branch does not wait for on purpose.
	Workflows   Workflows
	NotRequired []string
}

// Ruleset is a branch ruleset of a repository.
type Ruleset struct {
	ID   int64
	Name string
	// Include and Exclude are the branches it is for, as GitHub gives them:
	// "~ALL", "~DEFAULT_BRANCH" or a pattern of a full ref.
	Include, Exclude []string
	// Checks are the names of the checks it requires.
	Checks []string
}

// The files SettingsFiles gives.
const (
	SettingsMain    = "infra/main.tf"
	SettingsImports = "infra/imports.tf"
)

// SettingsFiles are a repository's own files beside the settings unit, by
// path from the top folder: they keep its settings as they are and adopt what
// exists into Terraform's state.
func SettingsFiles(s Settings) map[string]string {
	return map[string]string{SettingsMain: settingsMain(s), SettingsImports: settingsImports(s)}
}

// ManagesRepository reports whether a Terraform file defines a repository's
// settings itself.
func ManagesRepository(tf string) bool { return repositoryResource.MatchString(tf) }

var repositoryResource = regexp.MustCompile(`(?m)^\s*resource\s+"github_repository"\s`)

func settingsMain(s Settings) string {
	var b strings.Builder
	fmt.Fprintf(&b, `# This repository's settings, as they were on GitHub when frip wrote this file.
# ./modules/repository has the rules every repository shares, and the default of
# each argument left out here.

module %q {
  source = "./modules/repository"
`, moduleName(s.Name))
	block := func(args ...[2]string) {
		width := 0
		for _, a := range args {
			width = max(width, len(a[0]))
		}
		if len(args) > 0 {
			b.WriteString("\n")
		}
		for _, a := range args {
			fmt.Fprintf(&b, "  %-*s = %s\n", width, a[0], a[1])
		}
	}
	about := [][2]string{{"name", hclString(s.Name)}, {"description", hclString(s.Description)}}
	if s.Homepage != "" {
		about = append(about, [2]string{"homepage_url", hclString(s.Homepage)})
	}
	if len(s.Topics) > 0 {
		topics := make([]string, 0, len(s.Topics))
		for _, t := range s.Topics {
			topics = append(topics, hclString(t))
		}
		about = append(about, [2]string{"topics", "[" + strings.Join(topics, ", ") + "]"})
	}
	block(about...)
	var features [][2]string
	for _, f := range []struct {
		name          string
		value, normal bool
	}{
		{"is_template", s.IsTemplate, false},
		{"has_issues", s.HasIssues, true},
		{"has_projects", s.HasProjects, false},
		{"has_wiki", s.HasWiki, false},
		{"has_discussions", s.HasDiscussions, false},
	} {
		if f.value != f.normal {
			features = append(features, [2]string{f.name, strconv.FormatBool(f.value)})
		}
	}
	block(features...)
	if s.DefaultBranch != "main" {
		block([2]string{"default_branch", hclString(s.DefaultBranch)})
	}
	b.WriteString(`
  # The checks a pull request waits for, by job name, besides the one of its
  # title. Rename a job here too, or a pull request waits for a check that never
  # reports.
`)
	checks, others := s.requiredChecks()
	if len(others) > 0 {
		fmt.Fprintf(&b, `  # GitHub required none, so these are the jobs that run on every pull request.
  # Left out: %s.
  # Add what you want to wait for, by the names that a pull request shows.
`, strings.Join(others, ", "))
	}
	if len(checks) > 0 {
		b.WriteString("  required_checks = [\n")
		for _, c := range checks {
			fmt.Fprintf(&b, "    %s,\n", hclString(c))
		}
		b.WriteString("  ]\n")
	} else {
		b.WriteString("  required_checks = []\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func settingsImports(s Settings) string {
	var b strings.Builder
	b.WriteString(`# What the repository already had on GitHub, adopted into Terraform's state by
# the first apply. After that, these blocks do nothing and can go.
`)
	block := func(resource, id string) {
		fmt.Fprintf(&b, "\nimport {\n  to = module.%s.%s\n  id = %s\n}\n", moduleName(s.Name), resource, hclString(id))
	}
	block("github_repository.this", s.Name)
	block("github_branch_default.this", s.Name)
	branch, others := s.branchRuleset()
	if branch != nil {
		block("github_repository_ruleset.default_branch", fmt.Sprintf("%s:%d", s.Name, branch.ID))
	}
	for _, r := range s.Rulesets {
		if r.Name == blockedBranches {
			block("github_repository_ruleset.blocked_branches[0]", fmt.Sprintf("%s:%d", s.Name, r.ID))
		}
	}
	if len(others) > 0 {
		fmt.Fprintf(&b, `
# Not imported, and so left on GitHub beside the shared ruleset for %s:
# %s. Delete what you no longer need there.
`, s.DefaultBranch, strings.Join(others, ", "))
	}
	return b.String()
}

// The names of the settings unit's rulesets.
const (
	branchRules     = "main"
	blockedBranches = "blocked branches"
)

// branchRuleset is the ruleset that becomes the unit's one for the default
// branch: the one with its name, else the only one that covers the branch.
// others are the quoted names of the rest that cover it.
func (s Settings) branchRuleset() (found *Ruleset, others []string) {
	var covering []*Ruleset
	for i := range s.Rulesets {
		r := &s.Rulesets[i]
		switch {
		case r.Name == branchRules && found == nil:
			found = r
		case r.Name != blockedBranches && r.covers(s.DefaultBranch):
			covering = append(covering, r)
		}
	}
	if found == nil && len(covering) == 1 {
		return covering[0], nil
	}
	for _, r := range covering {
		others = append(others, strconv.Quote(r.Name))
	}
	return found, others
}

// checks are those any ruleset requires for the default branch, once each.
func (s Settings) checks() []string {
	var out []string
	for _, r := range s.Rulesets {
		if !r.covers(s.DefaultBranch) {
			continue
		}
		for _, c := range r.Checks {
			if !contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// requiredChecks are those to start with: the ones on GitHub, or the jobs of
// the repository's workflows when it requires none there but the title's.
// others are the jobs of these workflows that are left for the user to add.
func (s Settings) requiredChecks() (checks, others []string) {
	checks = s.checks()
	for _, c := range checks {
		if c != titleCheck {
			return checks, nil
		}
	}
	if names, left := s.Workflows.checks(s.DefaultBranch, s.NotRequired); len(names)+len(left) > 0 {
		return names, left
	}
	return checks, nil
}

func (r Ruleset) covers(branch string) bool {
	matches := func(refs []string) bool {
		for _, ref := range refs {
			if ref == "~ALL" || ref == "~DEFAULT_BRANCH" {
				return true
			}
			// "**/" also matches no folder at all.
			pattern := strings.ReplaceAll(ref, "**/", "")
			if ok, err := path.Match(pattern, "refs/heads/"+branch); ok && err == nil {
				return true
			}
		}
		return false
	}
	return matches(r.Include) && !matches(r.Exclude)
}

// moduleName turns a repository's name into a Terraform one.
func moduleName(repo string) string {
	name := strings.ReplaceAll(repo, ".", "-")
	if strings.HasPrefix(name, "-") || (name != "" && name[0] >= '0' && name[0] <= '9') {
		name = "_" + name
	}
	return name
}

// hclString quotes s for Terraform, with nothing in it taken as a template.
func hclString(s string) string {
	return `"` + strings.NewReplacer(
		`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`, "${", "$${", "%{", "%%{",
	).Replace(s) + `"`
}
