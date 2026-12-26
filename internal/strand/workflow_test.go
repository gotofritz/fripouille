package strand_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

const workflows = ".github/workflows/"

func TestReadWorkflows_everyPull(t *testing.T) {
	const jobs = "jobs:\n  qa: { runs-on: x }\n"
	for name, tc := range map[string]struct {
		text string
		want bool
	}{
		"word":                 {"on: pull_request\n" + jobs, true},
		"list":                 {"on: [push, pull_request]\n" + jobs, true},
		"map":                  {"on:\n  pull_request:\n" + jobs, true},
		"push only":            {"on:\n  push:\n    branches: [main]\n" + jobs, false},
		"no trigger":           {jobs, false},
		"paths":                {"on:\n  pull_request:\n    paths: [Makefile]\n" + jobs, false},
		"paths ignored":        {"on:\n  pull_request:\n    paths-ignore: ['docs/**']\n" + jobs, false},
		"this branch":          {"on:\n  pull_request:\n    branches: [main]\n" + jobs, true},
		"this branch, a word":  {"on:\n  pull_request:\n    branches: main\n" + jobs, true},
		"every branch":         {"on:\n  pull_request:\n    branches: ['**']\n" + jobs, true},
		"another branch":       {"on:\n  pull_request:\n    branches: ['release/*']\n" + jobs, false},
		"but this branch":      {"on:\n  pull_request:\n    branches: ['**', '!main']\n" + jobs, false},
		"this branch ignored":  {"on:\n  pull_request:\n    branches-ignore: ['ma*']\n" + jobs, false},
		"other ignored":        {"on:\n  pull_request:\n    branches-ignore: [gh-pages]\n" + jobs, true},
		"new commits":          {"on:\n  pull_request:\n    types: [opened, synchronize]\n" + jobs, true},
		"once closed":          {"on:\n  pull_request:\n    types: [closed]\n" + jobs, false},
		"only for some":        {"on: pull_request\njobs:\n  merge:\n    if: github.actor == 'dependabot[bot]'\n", false},
		"one of them for some": {"on: pull_request\njobs:\n  qa: {}\n  badge: { if: github.event_name == 'push' }\n", true},
		"always":               {"on: pull_request\njobs:\n  qa: { if: '${{ always() }}' }\n", true},
	} {
		t.Run(name, func(t *testing.T) {
			ws, broken := strand.ReadWorkflows(map[string]string{workflows + "ci.yml": tc.text})
			if len(broken) != 0 {
				t.Fatalf("broken = %v", broken)
			}
			if got := len(ws.NotRequired("main", nil, nil)) == 1; got != tc.want {
				t.Errorf("runs on every pull request = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWorkflows_requiredJob(t *testing.T) {
	for _, tc := range []struct {
		job, check string
		want       bool
	}{
		{"qa: {}", "qa", true},
		{"qa: { name: make qa }", "make qa", true},
		{"qa: { name: make qa }", "qa", false},
		{"qa: {}", "qa (3.14)", false},
		{"qa: { strategy: { matrix: { v: ['3.14'] } } }", "qa (3.14)", true},
		{"b: { name: 'Build & Test (${{ matrix.os }})', strategy: { matrix: { os: [x] } } }", "Build & Test (macos-latest)", true},
		{"b: { name: 'Build & Test (${{ matrix.os }})', strategy: { matrix: { os: [x] } } }", "Build", false},
		{"call: { uses: ./.github/workflows/qa.yml }", "call / qa", true},
	} {
		ws, _ := strand.ReadWorkflows(map[string]string{workflows + "ci.yml": "on: pull_request\njobs:\n  other: {}\n  " + tc.job + "\n"})
		if got := len(ws.NotRequired("main", []string{tc.check}, nil)) == 0; got != tc.want {
			t.Errorf("%s waits for %q = %v, want %v", tc.job, tc.check, got, tc.want)
		}
	}
}

func TestWorkflows_whichFiles(t *testing.T) {
	const everyPull = "on: pull_request\njobs:\n  qa: {}\n"
	ws, broken := strand.ReadWorkflows(map[string]string{
		workflows + "b.yml": everyPull, workflows + "a.yaml": everyPull, workflows + "hugo.yaml": everyPull,
		workflows + "audit-go.yml": everyPull, workflows + "audit-python.yml": everyPull, workflows + "audit-javascript.yml": everyPull,
		workflows + "terraform.yml": everyPull, workflows + "bad.yml": "on: [\n", workflows + "empty.yml": "",
		workflows + "more/deep.yml": everyPull, "ci.yml": everyPull, workflows + "README.md": "on: [\n",
	})
	if want := []string{"a.yaml", "b.yml"}; !reflect.DeepEqual(ws.NotRequired("main", nil, []string{"hugo.yaml"}), want) {
		t.Errorf("not required = %v, want %v", ws.NotRequired("main", nil, []string{"hugo.yaml"}), want)
	}
	if want := []string{workflows + "bad.yml"}; !reflect.DeepEqual(broken, want) {
		t.Errorf("broken = %v, want %v", broken, want)
	}
}

func TestHasMacOSJob(t *testing.T) {
	const matrix = "runs-on: '${{ matrix.os }}', strategy: { matrix: "
	for job, want := range map[string]bool{
		"runs-on: macos-latest":                                                true,
		"runs-on: xcode-27":                                                    true,
		"runs-on: [self-hosted, macos-26]":                                     true,
		"runs-on: { group: big, labels: [macos-26] }":                          true,
		matrix + "{ os: [ubuntu-latest, macos-latest] } }":                     true,
		matrix + "{ include: [{ os: xcode-27 }] } }":                           true,
		"runs-on: ubuntu-latest":                                               false,
		matrix + "{ os: [ubuntu-latest, windows-latest] } }":                   false,
		"runs-on: ubuntu-latest, strategy: { matrix: { os: [macos-latest] } }": false,
		"name: macos-latest, runs-on: ubuntu-latest, steps: [{ name: macos-latest, run: echo macos-latest }]": false,
		"uses: ./.github/workflows/macos-latest.yml":                                                          false,
	} {
		text := "# macos-latest\non: push\njobs:\n  other: { runs-on: ubuntu-latest }\n  it: { " + job + " }\n"
		if got := strand.HasMacOSJob(map[string]string{workflows + "ci.yml": text}); got != want {
			t.Errorf("%s: HasMacOSJob() = %v, want %v", job, got, want)
		}
	}
	const mac = "on: push\njobs:\n  it: { runs-on: macos-latest }\n"
	for name, tc := range map[string]struct {
		files map[string]string
		want  bool
	}{
		"none":                         {nil, false},
		"next to one that is not YAML": {map[string]string{workflows + "a.yml": "on: [\n", workflows + "b.yml": mac}, true},
		"not YAML":                     {map[string]string{workflows + "a.yml": mac + "on: [\n"}, false},
		"not a workflow":               {map[string]string{"ci.yml": mac}, false},
		"in a shared workflow":         {map[string]string{workflows + "terraform.yml": mac}, true},
	} {
		if got := strand.HasMacOSJob(tc.files); got != tc.want {
			t.Errorf("%s: HasMacOSJob() = %v, want %v", name, got, tc.want)
		}
	}
}

func TestSettingsFiles_checksFromWorkflows(t *testing.T) {
	files := map[string]string{
		workflows + "ci.yml":            "on: pull_request\njobs:\n  z: { name: Build }\n  a: { name: 'Test (${{ matrix.os }})', strategy: { matrix: { os: [x] } } }\n  passed: { name: CI passed, if: always() }\n  badge: { if: github.event_name == 'push' }\n",
		workflows + "quality-check.yml": "on: pull_request\njobs:\n  lint: {}\n  build: { name: Build }\n",
		workflows + "pr-title.yml":      "on: pull_request\njobs:\n  title: { name: Conventional Commit title }\n",
		workflows + "audit-go.yml":      "on: pull_request\njobs:\n  audit: { name: Vulnerability scan }\n",
		workflows + "hugo.yaml":         "on: pull_request\njobs:\n  site: {}\n",
		workflows + "release.yml":       "on: push\njobs:\n  release: {}\n",
	}
	main := func(checks []string, files map[string]string) string {
		ws, _ := strand.ReadWorkflows(files)
		s := plainSettings()
		s.Workflows, s.NotRequired = ws, []string{"hugo.yaml"}
		s.Rulesets = []strand.Ruleset{{ID: 1, Name: "main", Include: []string{"~DEFAULT_BRANCH"}, Checks: checks}}
		return strand.SettingsFiles(s)["infra/main.tf"]
	}
	for name, checks := range map[string][]string{"nothing required": nil, "only the title": {"Conventional Commit title"}} {
		got := main(checks, files)
		if want := "  required_checks = [\n    \"Build\",\n    \"CI passed\",\n    \"lint\",\n  ]\n"; !strings.Contains(got, want) {
			t.Errorf("%s: main.tf = \n%s\nwant\n%s", name, got, want)
		}
		if !strings.Contains(got, "Test (${{ matrix.os }}), badge") {
			t.Errorf("%s: the jobs left out are not named:\n%s", name, got)
		}
	}
	if got := main([]string{"lint"}, files); !strings.Contains(got, "required_checks = [\n    \"lint\",\n  ]") || strings.Contains(got, "badge") {
		t.Errorf("not as on GitHub:\n%s", got)
	}
	if got := main(nil, map[string]string{workflows + "pr-title.yml": files[workflows+"pr-title.yml"]}); !strings.Contains(got, "required_checks = []") {
		t.Errorf("want no checks:\n%s", got)
	}
}
