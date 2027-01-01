package add_test

import (
	"strings"
	"testing"
)

const titleFile = ".github/workflows/pr-title.yml"

func (e *env) titleCheck(t *testing.T) {
	t.Helper()
	e.version(t, "github/pr-title", 1, map[string]string{titleFile: "shared\n"})
}

// @openspec update#first-makefile
// @openspec update#lines-for-the-makefile
func TestPull_leftOpen(t *testing.T) {
	for name, tt := range map[string]struct {
		files      map[string]string
		body, open []string
	}{
		"first Makefile": {nil, []string{"a first Makefile"}, []string{"first Makefile"}},
		"lines to add": {map[string]string{"Makefile": "all:\n"},
			[]string{"before you merge", "Add these lines", "include mk/common.mk\ninclude mk/go.mk"}, []string{"what is left for you"}},
		"removed": {map[string]string{"Makefile": "include mk/*.mk\n", "mk/go/old.sh": "x\n"},
			[]string{"removes mk/go/old.sh"}, []string{"removes mk/go/old.sh"}},
	} {
		t.Run(name, func(t *testing.T) {
			o := newOnline(t)
			o.makeUnits(t)
			pull := open(t, plan(t, o.options(t, "make", o.repo(t, "a", goRepo(tt.files)))))
			wants(t, pull.LeaveOpen, tt.open...)
			wants(t, o.gh.pulls["me/a"].Body, tt.body...)
		})
	}
}

// The plan is for what is on GitHub, whatever the local copy has.
func TestPull_onlyOnGitHub(t *testing.T) {
	o := newOnline(t)
	o.titleCheck(t)
	o.version(t, "github/retry", 1, map[string]string{retryFile: "shared\n"})
	mac := o.repo(t, "mac", map[string]string{".github/workflows/ci.yml": macJob, retryFile: "own\n"})
	linux := o.repo(t, "linux", map[string]string{titleFile: "shared\n", ".github/workflows/ci.yml": "on: push\njobs:\n  t: { runs-on: ubuntu-latest }\n"})
	put(t, linux, ".github/workflows/ci.yml", macJob)
	put(t, mac, retryFile, "shared\n")

	opts := o.options(t, "github", o.root)
	opts.Unit = "retry"
	got := all(t, opts)
	if d := describe(got["me/linux"]); d != "" {
		t.Errorf("linux: %s", d)
	}
	pull := open(t, got["me/mac"])
	wants(t, pull.LeaveOpen, "replaces "+retryFile)
	wants(t, o.gh.pulls["me/mac"].Body, "adds github/retry version 1", "replaces "+retryFile)
	if text := o.show(t, "mac", retryFile); text != "shared\n" {
		t.Errorf("%s = %q", retryFile, text)
	}
}

func TestMake_unitsOfALanguage(t *testing.T) {
	e := newEnv(t)
	e.titleCheck(t)
	e.version(t, "github/audit-python", 1, map[string]string{".github/workflows/audit-python.yml": "py\n"})
	e.version(t, "github/audit-go", 1, map[string]string{".github/workflows/audit-go.yml": "go\n"})
	opts := e.options(t, "github", e.repo(t, "shop", map[string]string{yml: noCode, "server/pyproject.toml": ""}))

	text := describe(plan(t, opts))
	wants(t, text, "github/audit-python version 1", "github/pr-title version 1")
	if strings.Contains(text, "-go") {
		t.Errorf("a Go unit is mentioned: %s", text)
	}
	opts.Unit = "audit-go"
	if got := describe(plan(t, opts)); got != "" {
		t.Errorf("audit-go: plan = %s, want nothing", got)
	}
}

// @openspec update#own-title-check
// @openspec update#files-that-are-there-and-not-recorded#same-content
// @openspec update#keeping-its-own
func TestMake_notRecorded(t *testing.T) {
	for name, tt := range map[string]struct {
		content, yml    string
		added, replaced bool
	}{
		"its own":    {"mine\n", "", true, true},
		"the same":   {"shared\n", "", true, false},
		"not needed": {"mine\n", "not_needed:\n  .: [github/pr-title]\n", false, false},
		"recorded":   {"mine\n", "synced:\n  .:\n    github/pr-title: { version: 1, path: " + titleFile + " }\n", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.titleCheck(t)
			dir := e.repo(t, "griot", map[string]string{titleFile: tt.content, yml: noCode + tt.yml})
			p := plan(t, e.options(t, "github", dir))
			text := describe(p)
			if got := strings.Contains(text, "add github/pr-title version 1 on"); got != tt.added || !tt.added && text != "" {
				t.Fatalf("plan = %s", text)
			}
			if got := strings.Contains(text, "replacing "+titleFile); got != tt.replaced {
				t.Errorf("replaced = %v, want %v: %s", got, tt.replaced, text)
			}
			if !tt.added {
				return
			}
			apply(t, p)
			changed := yml + "\n"
			if tt.replaced {
				changed += titleFile + "\n"
			}
			if got := git(t, dir, "diff", "--name-only", "HEAD", branch); got != changed {
				t.Errorf("changed %q, want %q", got, changed)
			}
			if got := git(t, dir, "show", branch+":"+titleFile); got != "shared\n" {
				t.Errorf("workflow = %q", got)
			}
		})
	}
}
