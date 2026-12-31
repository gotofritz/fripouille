package status_test

import (
	"bytes"
	"context"
	"errors"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/status"
)

// fakeRepo is what fakeGitHub knows about one repository.
type fakeRepo struct {
	variables, secrets []string
	run                *ghx.Run
	err                error
	// checks are those main requires, and noChecks the error about them.
	checks   []string
	noChecks error
	// latest is main's latest commit, the copy's own when empty, and
	// noLatest the error about it.
	latest   string
	noLatest error
}

type fakeGitHub struct {
	repos map[string]fakeRepo
	delay time.Duration
	// root holds the copies.
	root string

	mu    sync.Mutex
	asked map[string]bool
	// defaults counts the questions about default branches.
	defaults int
}

func (f *fakeGitHub) repo(name string) fakeRepo {
	time.Sleep(f.delay)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.asked == nil {
		f.asked = map[string]bool{}
	}
	f.asked[name] = true
	return f.repos[name]
}

func (f *fakeGitHub) Variables(_ context.Context, repo string) ([]string, error) {
	r := f.repo(repo)
	return r.variables, r.err
}

func (f *fakeGitHub) Secrets(_ context.Context, repo string) ([]string, error) {
	r := f.repo(repo)
	return r.secrets, r.err
}

func (f *fakeGitHub) Repository(_ context.Context, repo string) (ghx.Repository, error) {
	f.mu.Lock()
	f.defaults++
	f.mu.Unlock()
	return ghx.Repository{DefaultBranch: "main"}, f.repos[repo].err
}

func (f *fakeGitHub) LatestCommit(_ context.Context, repo, branch string) (string, error) {
	r := f.repos[repo]
	if branch != "main" {
		return "", errors.New("asked about " + branch)
	}
	if r.latest != "" || r.noLatest != nil {
		return r.latest, r.noLatest
	}
	head, err := gitx.NewRunner().Run(context.Background(), filepath.Join(f.root, path.Base(repo)), "rev-parse", "HEAD")
	return strings.TrimSpace(head), err
}

func (f *fakeGitHub) RequiredChecks(_ context.Context, repo, branch string) ([]string, error) {
	r := f.repo(repo)
	if branch != "main" {
		return nil, errors.New("asked about " + branch)
	}
	return r.checks, r.noChecks
}

func (f *fakeGitHub) LastPushRun(_ context.Context, repo, workflow string) (*ghx.Run, error) {
	r := f.repo(repo)
	if workflow != "terraform.yml" {
		return nil, errors.New("asked about " + workflow)
	}
	return r.run, r.err
}

var (
	allVariables = []string{"OTHER", "TF_CLOUD_ORGANIZATION", "TF_WORKSPACE"}
	allSecrets   = []string{"TF_API_TOKEN", "TF_GITHUB_TOKEN"}
	passed       = &ghx.Run{Passed: true, Date: "2027-03-01", URL: "https://github.com/r/1"}
	failed       = &ghx.Run{Date: "2027-03-02", URL: "https://github.com/r/2"}
)

// settingsRepo makes an instance with the settings unit and a GitHub origin.
func settingsRepo(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, name)
	repoWith(t, dir, "components: {}\n", settingsFiles())
	git(t, dir, "remote", "add", "origin", "git@github.com:me/"+name+".git")
}

func setupOf(t *testing.T, res status.Result, name string) *status.Setup {
	t.Helper()
	return github(t, res, name).Components["."].Units["settings"].Setup
}

func TestRun_setupStates(t *testing.T) {
	lastPassed := &status.LastRun{Result: "passed", Date: "2027-03-01", URL: "https://github.com/r/1"}
	lastFailed := &status.LastRun{Result: "failed", Date: "2027-03-02", URL: "https://github.com/r/2"}
	cases := map[string]struct {
		repo   fakeRepo
		want   status.Setup
		issues []string
	}{
		"working": {
			fakeRepo{variables: allVariables, secrets: allSecrets, run: passed},
			status.Setup{State: "working", LastRun: lastPassed}, nil,
		},
		"never": {
			fakeRepo{variables: allVariables, secrets: allSecrets},
			status.Setup{State: "never_applied"},
			[]string{"github .: settings never applied"},
		},
		"failing": {
			fakeRepo{variables: allVariables, secrets: allSecrets, run: failed},
			status.Setup{State: "failing", LastRun: lastFailed},
			[]string{"github .: applying the settings failed on 2027-03-02: https://github.com/r/2"},
		},
		"nosecrets": {
			fakeRepo{variables: allVariables, run: failed},
			status.Setup{State: "incomplete", MissingSecrets: allSecrets, LastRun: lastFailed},
			[]string{"github .: setup lacks secrets TF_API_TOKEN, TF_GITHUB_TOKEN"},
		},
		"deleted": {
			fakeRepo{variables: allVariables[:2], secrets: allSecrets[:1], run: passed},
			status.Setup{State: "incomplete", MissingVariables: []string{"TF_WORKSPACE"}, MissingSecrets: []string{"TF_GITHUB_TOKEN"}, LastRun: lastPassed},
			[]string{"github .: setup lacks variable TF_WORKSPACE and secret TF_GITHUB_TOKEN"},
		},
	}
	root := t.TempDir()
	gh := &fakeGitHub{repos: map[string]fakeRepo{}}
	for name, tc := range cases {
		settingsRepo(t, root, name)
		gh.repos["me/"+name] = tc.repo
	}
	res := run(t, status.Options{Root: root, GitHub: gh, Strands: strandsNamed("github")})
	sum := status.Summarize(res.Report)
	for name, tc := range cases {
		if got := setupOf(t, res, name); got == nil || !reflect.DeepEqual(*got, tc.want) {
			t.Errorf("%s: setup = %+v, want %+v", name, got, tc.want)
		}
		if got := sum.ByInstance[name].Issues; !reflect.DeepEqual(got, tc.issues) {
			t.Errorf("%s: issues = %q, want %q", name, got, tc.issues)
		}
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q", res.Warnings)
	}

	var out bytes.Buffer
	if err := status.Write(&out, res.Report, "yaml"); err != nil {
		t.Fatal(err)
	}
	want := `                setup:
                  state: incomplete
                  missing_variables:
                    - TF_WORKSPACE
                  missing_secrets:
                    - TF_GITHUB_TOKEN
                  last_run:
                    result: passed
                    date: "2027-03-01"
                    url: https://github.com/r/1
`
	if !strings.Contains(out.String(), want) {
		t.Errorf("verbose report lacks\n%s\nin\n%s", want, out.String())
	}
}

func TestRun_setupNotAsked(t *testing.T) {
	root := t.TempDir()
	settingsRepo(t, root, "has")
	yarkie := filepath.Join(root, "yarkie")
	repoWith(t, yarkie, "components: {}\n", map[string][]byte{"infra/main.tf": nil})
	git(t, yarkie, "remote", "add", "origin", "git@github.com:me/yarkie.git")

	gh := &fakeGitHub{}
	run(t, status.Options{Root: root, GitHub: gh})
	if !reflect.DeepEqual(gh.asked, map[string]bool{"me/has": true}) {
		t.Errorf("asked about the setup of %v, want only me/has", gh.asked)
	}

	gh = &fakeGitHub{}
	run(t, status.Options{Root: root, GitHub: gh, Strands: strandsNamed("make")})
	if len(gh.asked) != 0 {
		t.Errorf("only make reported: asked about the setup of %v", gh.asked)
	}
}

func TestRun_setupUnchecked(t *testing.T) {
	offline, refused := errors.New("GitHub cannot be reached"), errors.New("GitHub refused")
	good := fakeRepo{variables: allVariables, secrets: allSecrets, run: passed}
	for _, tc := range []struct {
		name     string
		repos    map[string]fakeRepo
		states   map[string]string
		warnings []string
	}{
		{
			"no network",
			map[string]fakeRepo{"me/a": {err: offline}, "me/b": {err: offline}, "me/c": {err: offline}},
			map[string]string{"a": "unchecked", "b": "unchecked", "c": "unchecked"},
			[]string{"a, b, c not checked with GitHub: GitHub cannot be reached"},
		},
		{
			"no access to one",
			map[string]fakeRepo{"me/a": {err: refused}, "me/b": good, "me/c": good},
			map[string]string{"a": "unchecked", "b": "working", "c": "working"},
			[]string{"a not checked with GitHub: GitHub refused"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name := range tc.states {
				settingsRepo(t, root, name)
			}
			res := run(t, status.Options{Root: root, GitHub: &fakeGitHub{repos: tc.repos}, Strands: strandsNamed("github")})
			for name, want := range tc.states {
				if got := setupOf(t, res, name); got == nil || !reflect.DeepEqual(*got, status.Setup{State: want, LastRun: got.LastRun}) {
					t.Errorf("%s: setup = %+v, want %s", name, got, want)
				}
				if got := status.Summarize(res.Report).ByInstance[name].Issues; len(got) != 0 {
					t.Errorf("%s: issues = %q, want none", name, got)
				}
			}
			if !reflect.DeepEqual(res.Warnings, tc.warnings) {
				t.Errorf("warnings = %q, want %q", res.Warnings, tc.warnings)
			}
		})
	}

	t.Run("no GitHub remote", func(t *testing.T) {
		root := t.TempDir()
		repoWith(t, filepath.Join(root, "local"), "components: {}\n", settingsFiles())
		gh := &fakeGitHub{}
		res := run(t, status.Options{Root: root, GitHub: gh})
		if got := setupOf(t, res, "local"); got == nil || got.State != "unchecked" || len(gh.asked) != 0 {
			t.Errorf("setup = %+v, asked about %v", got, gh.asked)
		}
		if want := []string{"GitHub setup of local not checked: no origin on GitHub"}; !reflect.DeepEqual(res.Warnings, want) {
			t.Errorf("warnings = %q, want %q", res.Warnings, want)
		}
	})
}

func TestRun_setupAskedTogether(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		settingsRepo(t, root, name)
	}
	gh := &fakeGitHub{delay: 200 * time.Millisecond}
	start := time.Now()
	run(t, status.Options{Root: root, GitHub: &fakeGitHub{}})
	base := time.Since(start)
	start = time.Now()
	run(t, status.Options{Root: root, GitHub: gh})
	// One after the other would take 6 x 3 x 200 ms.
	if extra := time.Since(start) - base; extra > 2*time.Second {
		t.Errorf("the check took %v, want about 0.6 s", extra)
	}
}

func TestRun_workflowsNotRequired(t *testing.T) {
	const (
		ci      = "on: { pull_request: { branches: [main] } }\njobs:\n  b: { name: Build & Test }\n  c: { name: CI passed }\n"
		quality = "on: pull_request\njobs:\n  lint: { name: Lint }\n"
	)
	const dir = ".github/workflows/"
	working := fakeRepo{variables: allVariables, secrets: allSecrets, run: passed}
	with := func(checks ...string) fakeRepo {
		r := working
		r.checks = checks
		return r
	}
	refused := working
	refused.noChecks = errors.New("refused")
	root := t.TempDir()
	gh := &fakeGitHub{repos: map[string]fakeRepo{}}
	cases := map[string]struct {
		instance string
		files    map[string]string
		repo     fakeRepo
		want     []string
		issues   []string
	}{
		"nothing": {"", map[string]string{"ci.yml": ci, "quality-check.yml": quality}, working, []string{"ci.yml", "quality-check.yml"},
			[]string{"github .: a pull request can be merged before ci.yml and quality-check.yml pass: infra/main.tf requires no job of them"}},
		"one": {"", map[string]string{"ci.yml": ci, "quality-check.yml": quality}, with("Lint"), []string{"ci.yml"},
			[]string{"github .: a pull request can be merged before ci.yml passes: infra/main.tf requires no job of it"}},
		"all":     {"", map[string]string{"ci.yml": ci, "quality-check.yml": quality}, with("CI passed", "Lint"), nil, nil},
		"purpose": {"not_required: [ci.yml]\n", map[string]string{"ci.yml": ci}, working, nil, nil},
		"audits":  {"", map[string]string{"audit-go.yml": quality}, working, nil, nil},
		"broken":  {"", map[string]string{"bad.yml": "on: [\n", "ci.yml": ci}, with("CI passed"), nil, nil},
		"refused": {"", map[string]string{"ci.yml": ci}, refused, nil, nil},
	}
	for name, tc := range cases {
		files := settingsFiles()
		for f, text := range tc.files {
			files[dir+f] = []byte(text)
		}
		repo := filepath.Join(root, name)
		repoWith(t, repo, "components: {}\n"+tc.instance, files)
		git(t, repo, "remote", "add", "origin", "git@github.com:me/"+name+".git")
		gh.repos["me/"+name] = tc.repo
	}
	// Without the settings, its rules are not frip's business.
	repoWith(t, filepath.Join(root, "without"), "components: {}\n", map[string][]byte{dir + "ci.yml": []byte(ci), dir + "bad.yml": []byte("on: [\n")})

	res := run(t, status.Options{Root: root, GitHub: gh, Strands: strandsNamed("github")})
	sum := status.Summarize(res.Report)
	for name, tc := range cases {
		state := status.SetupWorking
		if name == "refused" {
			state = status.SetupUnchecked
		}
		if got := setupOf(t, res, name); got.State != state || !reflect.DeepEqual(got.NotRequired, tc.want) {
			t.Errorf("%s: setup = %+v, want %s and %v", name, got, state, tc.want)
		}
		if got := sum.ByInstance[name].Issues; !reflect.DeepEqual(got, tc.issues) {
			t.Errorf("%s: issues = %q, want %q", name, got, tc.issues)
		}
	}
	if want := []string{
		"broken: .github/workflows/bad.yml cannot be read as a workflow",
		"GitHub setup of refused not checked: refused",
	}; !reflect.DeepEqual(res.Warnings, want) {
		t.Errorf("warnings = %q, want %q", res.Warnings, want)
	}
}
