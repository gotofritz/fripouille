package status_test

import (
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/strand"
)

// neverSeen is a commit that no copy has.
var neverSeen = strings.Repeat("a", 40)

// onGitHub makes a committed instance with a GitHub origin, and returns its
// folder.
func onGitHub(t *testing.T, root, name string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	repoWith(t, dir, "components: {}\n", map[string][]byte{"README.md": []byte(name)})
	git(t, dir, "remote", "add", "origin", "https://github.com/me/"+name+".git")
	return dir
}

func head(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func strandsNamed(name string) []strand.Strand {
	var out []strand.Strand
	for _, s := range strand.All() {
		if s.Name() == name {
			out = append(out, s)
		}
	}
	return out
}

func TestRun_copies(t *testing.T) {
	root := t.TempDir()
	gh := &fakeGitHub{repos: map[string]fakeRepo{}}
	latest := func(name, commit string) { gh.repos["me/"+name] = fakeRepo{latest: commit} }

	onGitHub(t, root, "merged")
	latest("merged", neverSeen)

	dir := onGitHub(t, root, "unpushed")
	latest("unpushed", head(t, dir))
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "mine")

	dir = onGitHub(t, root, "oldbranch")
	git(t, dir, "checkout", "-q", "-b", "fix/typo")
	git(t, dir, "checkout", "-q", "main")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "two")
	latest("oldbranch", head(t, dir))
	git(t, dir, "checkout", "-q", "fix/typo")

	dir = onGitHub(t, root, "newbranch")
	git(t, dir, "checkout", "-q", "-b", "fix/typo")
	latest("newbranch", head(t, dir))

	dir = onGitHub(t, root, "detached")
	git(t, dir, "checkout", "-q", "--detach")
	latest("detached", neverSeen)

	repoWith(t, filepath.Join(root, "notes"), "components: {}\n", map[string][]byte{"README.md": nil})

	// Whichever strands are reported.
	res := run(t, status.Options{Root: root, GitHub: gh, Strands: strandsNamed("make")})
	sum := status.Summarize(res.Report)
	for name, tc := range map[string]struct {
		want   *status.Copy
		issues []string
	}{
		"merged":    {&status.Copy{State: "behind", DefaultBranch: "main", Branch: "main"}, []string{"behind GitHub: main has newer commits"}},
		"unpushed":  {&status.Copy{State: "current", DefaultBranch: "main", Branch: "main"}, nil},
		"oldbranch": {&status.Copy{State: "behind", DefaultBranch: "main", Branch: "fix/typo"}, []string{"behind GitHub: main has newer commits, and fix/typo is checked out"}},
		"newbranch": {&status.Copy{State: "current", DefaultBranch: "main", Branch: "fix/typo"}, nil},
		"detached":  {&status.Copy{State: "behind", DefaultBranch: "main"}, []string{"behind GitHub: main has newer commits, and no branch is checked out"}},
		"notes":     {nil, nil},
	} {
		if got := res.Report.ByInstance[name].Copy; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: copy = %+v, want %+v", name, got, tc.want)
		}
		if got := sum.ByInstance[name].Issues; !reflect.DeepEqual(got, tc.issues) {
			t.Errorf("%s: issues = %q, want %q", name, got, tc.issues)
		}
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
	if got := res.Report.Behind(); got != 3 {
		t.Errorf("Behind() = %d, want 3", got)
	}

	var out bytes.Buffer
	if err := status.Write(&out, res.Report, "yaml"); err != nil {
		t.Fatal(err)
	}
	if want := "    copy:\n      state: behind\n      default_branch: main\n      branch: fix/typo\n"; !strings.Contains(out.String(), want) {
		t.Errorf("verbose report lacks\n%s\nin\n%s", want, out.String())
	}
}

// The copy's issue comes before those of the strands, and one answer about
// the default branch does for both checks.
func TestRun_copyAndSetup(t *testing.T) {
	root := t.TempDir()
	settingsRepo(t, root, "a")
	gh := &fakeGitHub{repos: map[string]fakeRepo{"me/a": {latest: neverSeen, variables: allVariables, secrets: allSecrets}}}
	res := run(t, status.Options{Root: root, GitHub: gh, Strands: strandsNamed("github")})
	want := []string{"behind GitHub: main has newer commits", "github .: settings never applied"}
	if got := status.Summarize(res.Report).ByInstance["a"].Issues; !reflect.DeepEqual(got, want) {
		t.Errorf("issues = %q, want %q", got, want)
	}
	if gh.defaults != 1 {
		t.Errorf("asked %d times about the default branch, want once", gh.defaults)
	}
}

func TestRun_copiesUnchecked(t *testing.T) {
	root := t.TempDir()
	onGitHub(t, root, "a")
	onGitHub(t, root, "b")
	settingsRepo(t, root, "c")
	offline := errors.New("GitHub cannot be reached")
	gh := &fakeGitHub{repos: map[string]fakeRepo{"me/a": {noLatest: offline}, "me/b": {err: offline}, "me/c": {err: offline}}}
	res := run(t, status.Options{Root: root, GitHub: gh, Strands: strandsNamed("github")})
	for _, name := range []string{"a", "b", "c"} {
		if got := res.Report.ByInstance[name].Copy; got == nil || got.State != "unchecked" {
			t.Errorf("%s: copy = %+v, want unchecked", name, got)
		}
		if got := status.Summarize(res.Report).ByInstance[name].Issues; len(got) != 0 {
			t.Errorf("%s: issues = %q, want none", name, got)
		}
	}
	if want := []string{"a, b, c not checked with GitHub: GitHub cannot be reached"}; !reflect.DeepEqual(res.Warnings, want) {
		t.Errorf("warnings = %q, want %q", res.Warnings, want)
	}
}
