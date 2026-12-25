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
	base := path.Base(rel)
	return githubFile.MatchString(rel) || strings.HasSuffix(base, ".tf") || strings.HasSuffix(base, ".tfvars") || base == lockFile || inSettings(rel)
}

// The settings unit: the module that holds a repository's settings and the
// workflow that applies it, by path from the top folder. The Terraform
// files beside them, such as infra/main.tf, are the repository's own.
const (
	settingsUnit   = "settings"
	settingsModule = "infra/modules/repository"
	lockFile       = ".terraform.lock.hcl"
)

func settingsScope() []string {
	return []string{
		settingsModule, "infra/versions.tf", "infra/" + lockFile, "infra/.gitignore",
		"infra/README.md", ".github/workflows/terraform.yml",
	}
}

func inSettings(rel string) bool {
	return contains(settingsScope(), rel) || strings.HasPrefix(rel, settingsModule+"/")
}

func (githubStrand) RepositoryWide() bool { return true }

func (githubStrand) UnitNames([]string) []string { return []string{settingsUnit} }

func (githubStrand) Main(string) string { return settingsModule + "/main.tf" }

func (githubStrand) NotUnit(name string, _ []string) string {
	return name + " is not a unit of the github strand: its only one is " + settingsUnit
}

func (g githubStrand) Units(files, _ []string) []Unit {
	u := Unit{Name: settingsUnit, Main: g.Main(settingsUnit), Scope: settingsScope()}
	if !contains(files, u.Main) {
		return nil
	}
	for _, f := range files {
		if inSettings(f) {
			u.Files = append(u.Files, f)
		}
	}
	sort.Strings(u.Files)
	return []Unit{u}
}

// Expected is the unit whatever the repository holds: one that does
// without it says so in its own file.
func (githubStrand) Expected(_, _ []string) []string { return []string{settingsUnit} }

// Needs are the names and file name of the unit's workflow.
func (githubStrand) Needs(name string) (Needs, bool) {
	if name != settingsUnit {
		return Needs{}, false
	}
	return Needs{
		Variables: []string{"TF_CLOUD_ORGANIZATION", "TF_WORKSPACE"},
		Secrets:   []string{"TF_API_TOKEN", "TF_GITHUB_TOKEN"},
		Workflow:  "terraform.yml",
	}, true
}
