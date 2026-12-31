package strand

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

// githubStrand is the github strand: the files that configure GitHub, both
// its own under .github/ and the repository's settings kept as Terraform.
// It reads text only; it never runs terraform.
type githubStrand struct{}

func (githubStrand) Name() string { return "github" }

// githubFile matches the path, from the repository's top folder, of a file
// GitHub itself reads. Template names can be in any letter case.
var githubFile = regexp.MustCompile(`^\.github/(workflows/[^/]+\.ya?ml|actions/(.+/)?action\.ya?ml|dependabot\.ya?ml|CODEOWNERS|(?i:(pull_request|issue)_template(\.[^/]+|/[^/]+)))$`)

func (githubStrand) Includes(rel string) bool {
	if inAgentFolder(rel) {
		return false
	}
	base := path.Base(rel)
	return githubFile.MatchString(rel) || strings.HasSuffix(base, ".tf") || strings.HasSuffix(base, ".tfvars") || base == lockFile || inGitHubUnit(rel)
}

const lockFile = ".terraform.lock.hcl"

// githubUnit is a unit of the github strand. Its paths start from the
// repository's top folder.
type githubUnit struct {
	name string
	// main is the file that makes the unit exist.
	main string
	// scope are the files and folders that hold every file of the unit.
	scope []string
	// languages and functions are those it is for; nil when it is for all.
	languages, functions []string
	// macOS is true when it is only for a repository with a job on macOS.
	macOS bool
	// needs is what it needs on GitHub; nil when nothing.
	needs *Needs
	// neverRequired is true when a default branch need not wait for the
	// unit's workflow.
	neverRequired bool
}

func (u githubUnit) holds(rel string) bool { return Unit{Scope: u.scope}.Holds(rel) }

// githubUnits are the units, sorted by name. Another shared workflow is one
// more row.
func githubUnits() []githubUnit {
	const (
		workflows = workflowsDir + "/"
		scripts   = ".github/scripts/"
		module    = "infra/modules/repository"
	)
	// workflow is a unit made of workflows; the first makes it exist.
	workflow := func(name string, languages []string, files ...string) githubUnit {
		for i, f := range files {
			files[i] = workflows + f
		}
		return githubUnit{name: name, main: files[0], scope: files, languages: languages}
	}
	// An audit fails when a vulnerability is published, whatever the pull
	// request does.
	audit := func(name string, languages ...string) githubUnit {
		u := workflow(name, languages, name+".yml")
		u.neverRequired = true
		return u
	}
	return []githubUnit{
		audit("audit-go", "go"),
		audit("audit-javascript", "javascript", "typescript"),
		audit("audit-python", "python"),
		workflow("ci-go", []string{"go"}, "ci-go.yml"),
		workflow("ci-javascript", []string{"javascript", "typescript"}, "ci-javascript.yml"),
		workflow("ci-python", []string{"python"}, "ci-python.yml"),
		workflow("ci-swift", []string{"swift"}, "ci-swift.yml"),
		{name: "pr-template", main: ".github/PULL_REQUEST_TEMPLATE.md", scope: []string{".github/PULL_REQUEST_TEMPLATE.md"}},
		workflow("pr-title", nil, "pr-title.yml"),
		{
			name: "release-extension", main: workflows + "release-extension.yml",
			scope:     []string{workflows + "release-extension.yml", scripts + "release-extension.sh"},
			functions: []string{"browser-extension"},
		},
		workflow("release-go", []string{"go"}, "auto-release.yml", "release.yml"),
		{
			name: "release-python", main: workflows + "release-python.yml",
			scope:     []string{workflows + "release-python.yml", scripts + "release-python.sh"},
			languages: []string{"python"},
		},
		{
			name: "release-swift", main: workflows + "release-swift.yml",
			scope:     []string{workflows + "release-swift.yml", scripts + "release-swift"},
			languages: []string{"swift"}, functions: []string{"app"}, // a library has nothing to zip
		},
		{
			name: "retry", main: workflows + "retry.yml",
			scope: []string{workflows + "retry.yml", scripts + "retry-without-runner.sh"},
			macOS: true, // the runners that GitHub runs out of
		},
		// The module that holds a repository's settings and the workflow
		// that applies it. The Terraform files beside them, such as
		// infra/main.tf, are the repository's own.
		{
			name: "settings", main: module + "/main.tf",
			scope: []string{
				module, "infra/versions.tf", "infra/" + lockFile, "infra/.gitignore",
				"infra/README.md", workflows + "terraform.yml",
			},
			neverRequired: true, // it runs only when the settings change
			needs: &Needs{
				Variables: []string{"TF_CLOUD_ORGANIZATION", "TF_WORKSPACE"},
				Secrets:   []string{"TF_API_TOKEN", "TF_GITHUB_TOKEN"},
				Workflow:  "terraform.yml",
			},
		},
	}
}

// githubUnitNamed is the unit called name, the zero unit when there is none.
func githubUnitNamed(name string) githubUnit {
	for _, u := range githubUnits() {
		if u.name == name {
			return u
		}
	}
	return githubUnit{}
}

func inGitHubUnit(rel string) bool {
	for _, u := range githubUnits() {
		if u.holds(rel) {
			return true
		}
	}
	return false
}

func (githubStrand) RepositoryWide() bool { return true }

func (githubStrand) UnitNames([]string) []string {
	var names []string
	for _, u := range githubUnits() {
		names = append(names, u.name)
	}
	return names
}

func (githubStrand) Main(name string) string { return githubUnitNamed(name).main }

func (g githubStrand) NotUnit(name string, _ []string) string {
	return notUnit(g.Name(), name, g.UnitNames(nil))
}

func (githubStrand) Units(files, _ []string) []Unit {
	var out []Unit
	for _, gu := range githubUnits() {
		if !contains(files, gu.main) {
			continue
		}
		u := Unit{Name: gu.name, Main: gu.main, Scope: gu.scope}
		for _, f := range files {
			if gu.holds(f) {
				u.Files = append(u.Files, f)
			}
		}
		sort.Strings(u.Files)
		out = append(out, u)
	}
	return out
}

// Expected is every unit for the languages, the functions, the macOS jobs or all
// repositories, whatever units the repository holds: one that does without it
// says so in its own file.
func (githubStrand) Expected(p Place) []string {
	var names []string
	for _, u := range githubUnits() {
		if (u.languages == nil || overlaps(u.languages, p.Languages)) &&
			(u.functions == nil || overlaps(u.functions, p.Functions)) && (!u.macOS || p.MacOSJob) {
			names = append(names, u.name)
		}
	}
	return names
}

// Needs are the names and file name of the unit's workflow.
func (githubStrand) Needs(name string) (Needs, bool) {
	if n := githubUnitNamed(name).needs; n != nil {
		return *n, true
	}
	return Needs{}, false
}
