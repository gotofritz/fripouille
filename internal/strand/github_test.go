package strand_test

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/gotofritz/fripouille/internal/strand"
)

func githubStrand(t *testing.T) strand.Strand {
	t.Helper()
	for _, s := range strand.All() {
		if s.Name() == "github" {
			return s
		}
	}
	t.Fatal("no github strand")
	return nil
}

func githubUnits(t *testing.T) strand.Unitizer {
	t.Helper()
	u, ok := githubStrand(t).(strand.Unitizer)
	if !ok {
		t.Fatal("github strand is not a Unitizer")
	}
	return u
}

func TestGithub_includes(t *testing.T) {
	s := githubStrand(t)
	tests := map[string]bool{
		".github/workflows/ci.yml":                      true,
		".github/workflows/release.yaml":                true,
		".github/workflows/README.md":                   false,
		".github/workflows/old/ci.yml":                  false,
		".github/actions/setup/action.yml":              true,
		".github/actions/lang/go/action.yaml":           true,
		".github/actions/setup/run.sh":                  false,
		".github/dependabot.yml":                        false,
		".github/dependabot.yaml":                       false,
		".github/CODEOWNERS":                            true,
		".github/PULL_REQUEST_TEMPLATE.md":              true,
		".github/pull_request_template.md":              true,
		".github/PULL_REQUEST_TEMPLATE/release.md":      true,
		".github/ISSUE_TEMPLATE.md":                     true,
		".github/ISSUE_TEMPLATE/bug.yml":                true,
		".github/issue_template/config.yml":             true,
		".github/scripts/touches.sh":                    false,
		".github/release.yml":                           false,
		"third_party/lib/.github/workflows/ci.yml":      false,
		"infra/main.tf":                                 true,
		"infra/prod.tfvars":                             true,
		"infra/.terraform.lock.hcl":                     true,
		"terraform/github/main.tf":                      true,
		"infra/.gitignore":                              true,
		"infra/README.md":                               true,
		"infra/modules/repository/README.md":            true,
		"infra/modules/other/README.md":                 false,
		"infra/notes.md":                                false,
		"README.md":                                     false,
		"docs/main.tf.md":                               false,
		"terraform/github/modules/repository/README.md": false,
	}
	for path, want := range tests {
		if got := s.Includes(path); got != want {
			t.Errorf("Includes(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestGithub_units(t *testing.T) {
	uz := githubUnits(t)
	files := []string{
		".github/workflows/ci.yml", ".github/workflows/terraform.yml", "infra/.gitignore", "infra/.terraform.lock.hcl",
		"infra/README.md", "infra/imports.tf", "infra/main.tf", "infra/modules/repository/main.tf",
		"infra/modules/repository/variables.tf", "infra/versions.tf", "main.go",
	}
	got := uz.Units(files, known)
	if len(got) != 1 {
		t.Fatalf("Units() = %+v, want one", got)
	}
	u := got[0]
	if u.Name != "settings" || u.Main != "infra/modules/repository/main.tf" || u.Base != "" {
		t.Errorf("unit = %+v", u)
	}
	if want := []string{
		".github/workflows/terraform.yml", "infra/.gitignore", "infra/.terraform.lock.hcl", "infra/README.md",
		"infra/modules/repository/main.tf", "infra/modules/repository/variables.tf", "infra/versions.tf",
	}; !reflect.DeepEqual(u.Files, want) {
		t.Errorf("files = %v, want %v", u.Files, want)
	}
	if want := []string{
		"infra/modules/repository", "infra/versions.tf", "infra/.terraform.lock.hcl", "infra/.gitignore",
		"infra/README.md", ".github/workflows/terraform.yml",
	}; !reflect.DeepEqual(u.Scope, want) {
		t.Errorf("scope = %v, want %v", u.Scope, want)
	}
	for name, files := range map[string][]string{
		"module in another folder": {"terraform/github/modules/repository/main.tf"},
		"single file":              {"infra/repository.tf", "infra/versions.tf"},
	} {
		if got := uz.Units(files, known); len(got) != 0 {
			t.Errorf("%s: Units() = %+v, want none", name, got)
		}
	}
}

func TestGithub_expected(t *testing.T) {
	for _, tt := range []struct{ languages, functions, want []string }{
		{nil, nil, []string{"pr-template", "pr-title", "settings"}},
		{[]string{"swift", "terraform"}, []string{"library"}, []string{"ci-swift", "pr-template", "pr-title", "settings"}},
		{[]string{"swift"}, []string{"app", "unknown"}, []string{"ci-swift", "pr-template", "pr-title", "release-swift", "settings"}},
		{[]string{"python"}, nil, []string{"audit-python", "ci-python", "pr-template", "pr-title", "release-python", "settings"}},
		{[]string{"go"}, []string{"app"}, []string{"audit-go", "ci-go", "pr-template", "pr-title", "release-go", "settings"}},
		{[]string{"javascript"}, nil, []string{"audit-javascript", "ci-javascript", "pr-template", "pr-title", "settings"}},
		{[]string{"typescript"}, []string{"browser-extension"}, []string{"audit-javascript", "ci-javascript", "pr-template", "pr-title", "release-extension", "settings"}},
		{[]string{"python", "typescript"}, nil, []string{"audit-javascript", "audit-python", "ci-javascript", "ci-python", "pr-template", "pr-title", "release-python", "settings"}},
	} {
		if got := githubUnits(t).Expected(strand.Place{Languages: tt.languages, Functions: tt.functions}); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Expected(%v, %v) = %v, want %v", tt.languages, tt.functions, got, tt.want)
		}
	}
	mac := strand.Place{Languages: []string{"swift"}, MacOSJob: true}
	if got, want := githubUnits(t).Expected(mac), []string{"ci-swift", "pr-template", "pr-title", "retry", "settings"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with a macOS job: Expected() = %v, want %v", got, want)
	}
	want := []string{"audit-go", "audit-javascript", "audit-python", "ci-go", "ci-javascript", "ci-python", "ci-swift", "pr-template", "pr-title", "release-extension", "release-go", "release-python", "release-swift", "retry", "settings"}
	if got := githubUnits(t).UnitNames(known); !reflect.DeepEqual(got, want) {
		t.Errorf("UnitNames() = %v, want %v", got, want)
	}
}

func TestGithub_titleUnit(t *testing.T) {
	const file = ".github/workflows/pr-title.yml"
	uz := githubUnits(t)
	want := strand.Unit{Name: "pr-title", Main: file, Files: []string{file}, Scope: []string{file}}
	if got := uz.Units([]string{".github/workflows/ci.yml", file}, known); !reflect.DeepEqual(got, []strand.Unit{want}) {
		t.Errorf("Units() = %+v, want only %+v", got, want)
	}
	if got := uz.Units([]string{"infra/modules/repository/main.tf", file}, known); len(got) != 2 || got[0].Name != "pr-title" || got[1].Name != "settings" {
		t.Errorf("with the settings: Units() = %+v, want both, sorted", got)
	}
	if got := uz.Main("pr-title"); got != file {
		t.Errorf("Main() = %q", got)
	}
	if _, ok := githubStrand(t).(strand.Needer).Needs("pr-title"); ok {
		t.Error("the title check needs something on GitHub")
	}
}

func TestGithub_languageUnits(t *testing.T) {
	const dir = ".github/workflows/"
	uz := githubUnits(t)
	for name, files := range map[string][]string{
		"audit-go":         {dir + "audit-go.yml"},
		"audit-javascript": {dir + "audit-javascript.yml"},
		"audit-python":     {dir + "audit-python.yml"},
		"ci-go":            {dir + "ci-go.yml"},
		"ci-javascript":    {dir + "ci-javascript.yml"},
		"ci-python":        {dir + "ci-python.yml"},
		"ci-swift":         {dir + "ci-swift.yml"},
		"release-go":       {dir + "auto-release.yml", dir + "release.yml"},
	} {
		want := strand.Unit{Name: name, Main: files[0], Files: files, Scope: files}
		others := []string{".github/scripts/ci-setup.sh", ".github/scripts/code-changed.sh", dir + "ci.yml"}
		if got := uz.Units(append(others, files...), known); !reflect.DeepEqual(got, []strand.Unit{want}) {
			t.Errorf("Units() = %+v, want only %+v", got, want)
		}
		if _, ok := githubStrand(t).(strand.Needer).Needs(name); ok {
			t.Errorf("%s needs something on GitHub", name)
		}
	}
	if got := uz.Units([]string{dir + "release.yml"}, known); len(got) != 0 {
		t.Errorf("a release workflow of its own: Units() = %+v, want none", got)
	}
}

func TestGithub_templateUnit(t *testing.T) {
	const file = ".github/PULL_REQUEST_TEMPLATE.md"
	uz := githubUnits(t)
	want := strand.Unit{Name: "pr-template", Main: file, Files: []string{file}, Scope: []string{file}}
	if got := uz.Units([]string{".github/ISSUE_TEMPLATE.md", file}, known); !reflect.DeepEqual(got, []strand.Unit{want}) {
		t.Errorf("Units() = %+v, want only %+v", got, want)
	}
	if got := uz.Units([]string{".github/pull_request_template.md"}, known); len(got) != 0 {
		t.Errorf("a template in lower case: Units() = %+v, want none", got)
	}
	if _, ok := githubStrand(t).(strand.Needer).Needs("pr-template"); ok {
		t.Error("the template needs something on GitHub")
	}
}

func TestGithub_releaseUnitsWithScripts(t *testing.T) {
	const workflows, scripts = ".github/workflows/", ".github/scripts/"
	uz := githubUnits(t)
	for name, tt := range map[string]struct{ files, scope []string }{
		"release-swift": {
			[]string{scripts + "release-swift/next-version.sh", workflows + "release-swift.yml"},
			[]string{workflows + "release-swift.yml", scripts + "release-swift"},
		},
		"release-extension": {
			[]string{scripts + "release-extension.sh", workflows + "release-extension.yml"},
			[]string{workflows + "release-extension.yml", scripts + "release-extension.sh"},
		},
		"release-python": {
			[]string{scripts + "release-python.sh", workflows + "release-python.yml"},
			[]string{workflows + "release-python.yml", scripts + "release-python.sh"},
		},
	} {
		want := strand.Unit{Name: name, Main: tt.scope[0], Files: tt.files, Scope: tt.scope}
		files := append([]string{scripts + "retry-without-runner.sh", workflows + "release.yml"}, tt.files...)
		if got := uz.Units(files, known); !reflect.DeepEqual(got, []strand.Unit{want}) {
			t.Errorf("Units() = %+v, want only %+v", got, want)
		}
		if got := uz.Units([]string{workflows + "release.yml", tt.files[0]}, known); len(got) != 0 {
			t.Errorf("%s without its workflow: Units() = %+v, want none", name, got)
		}
		if _, ok := githubStrand(t).(strand.Needer).Needs(name); ok {
			t.Errorf("%s needs something on GitHub", name)
		}
	}
}

func TestGithub_retryUnit(t *testing.T) {
	const main, helper = ".github/workflows/retry.yml", ".github/scripts/retry-without-runner.sh"
	files := []string{".github/scripts/code-changed.sh", helper, ".github/workflows/ci.yml", main}
	uz := githubUnits(t)
	want := strand.Unit{Name: "retry", Main: main, Files: []string{helper, main}, Scope: []string{main, helper}}
	if got := uz.Units(files, known); !reflect.DeepEqual(got, []strand.Unit{want}) {
		t.Errorf("Units() = %+v, want only %+v", got, want)
	}
	if got := uz.Units([]string{helper}, known); len(got) != 0 {
		t.Errorf("only the script: Units() = %+v, want none", got)
	}
	if _, ok := githubStrand(t).(strand.Needer).Needs("retry"); ok {
		t.Error("the retry needs something on GitHub")
	}
}

func TestRepositoryWide(t *testing.T) {
	if !strand.RepositoryWide(githubStrand(t)) {
		t.Error("github: units belong to the whole repository")
	}
	if strand.RepositoryWide(makeStrand(t)) {
		t.Error("make: units belong to components")
	}
}

func TestIsUnitKey_github(t *testing.T) {
	for key, want := range map[string]bool{"github/settings": true, "github/pr-title": true, "github/ci": false, "github/setings": false, "github/go": false} {
		if got := strand.IsUnitKey(key, known); got != want {
			t.Errorf("IsUnitKey(%q) = %v, want %v", key, got, want)
		}
	}
}

func TestUnitizer_messages(t *testing.T) {
	if got := githubUnits(t).Main("settings"); got != "infra/modules/repository/main.tf" {
		t.Errorf("github Main() = %q", got)
	}
	if got := unitizer(t).Main("go"); got != "mk/go.mk" {
		t.Errorf("make Main() = %q", got)
	}
	if got := githubUnits(t).NotUnit("ci", known); !strings.Contains(got, "ci is not a unit") || !strings.Contains(got, "release-swift, retry and settings") {
		t.Errorf("github NotUnit() = %q", got)
	}
	if got := unitizer(t).NotUnit("seed", known); !strings.Contains(got, "seed is not a shared include") || !strings.Contains(got, "go, python") {
		t.Errorf("make NotUnit() = %q", got)
	}
}

func TestGitHubNeeds(t *testing.T) {
	needer, ok := githubStrand(t).(strand.Needer)
	if !ok {
		t.Fatal("github strand is not a Needer")
	}
	n, ok := needer.Needs("settings")
	if !ok || n.Workflow != "terraform.yml" {
		t.Fatalf("Needs() = %+v, %v", n, ok)
	}
	if _, ok := needer.Needs("other"); ok {
		t.Error("a unit that does not exist needs something")
	}
	data, err := os.ReadFile("../../.github/workflows/" + n.Workflow)
	if err != nil {
		t.Fatal(err)
	}
	for prefix, want := range map[string][]string{"vars": n.Variables, "secrets": n.Secrets} {
		seen := map[string]bool{}
		for _, m := range regexp.MustCompile(prefix+`\.([A-Z_]+)`).FindAllStringSubmatch(string(data), -1) {
			seen[m[1]] = true
		}
		if len(seen) != 2 || len(want) != 2 || !seen[want[0]] || !seen[want[1]] {
			t.Errorf("%s: the workflow uses %v, the strand states %v", prefix, seen, want)
		}
	}
}

func TestPRTitleWorkflow(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/pr-title.yml")
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		On struct {
			PullRequest struct{ Types []string } `yaml:"pull_request"`
		}
		Jobs map[string]struct {
			Steps []struct {
				Run string
				Env map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(w.On.PullRequest.Types, "edited") {
		t.Error("a title that is edited is not checked again")
	}
	steps := w.Jobs["title"].Steps
	check := steps[len(steps)-1]
	// 0 is no limit.
	if got := check.Env["MAX_LENGTH"]; got != "${{ github.event.pull_request.user.login == 'dependabot[bot]' && '0' || '72' }}" {
		t.Errorf("MAX_LENGTH = %q", got)
	}
	if !strings.HasSuffix(strings.TrimSpace(check.Run), `cz check --message-length-limit "$MAX_LENGTH" --message "$PR_TITLE"`) {
		t.Errorf("run = %q", check.Run)
	}
}
