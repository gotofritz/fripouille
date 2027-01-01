package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/store"
)

// gitEnv isolates git from the machine's config and gives commits an author.
func gitEnv() []string {
	return append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = gitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// cleanRepo makes a committed repository at dir with a Go cli component.
func cleanRepo(t *testing.T, dir string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "go.mod"), "module x\n")
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n")
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
}

// scripted answers from a list, and runs a hook before each dirty answer.
type scripted struct {
	answers []Choice
	asked   []string
	// components are those of each question about a new project.
	components []string
	onDirty    func(project string)
	unignore   bool
}

func (s *scripted) AskUnignore(path, entry string, wildcard bool) (bool, error) {
	s.asked = append(s.asked, fmt.Sprintf("unignore:%s:%v", entry, wildcard))
	return s.unignore, nil
}

func (s *scripted) next() Choice {
	if len(s.answers) == 0 {
		return Skip
	}
	c := s.answers[0]
	s.answers = s.answers[1:]
	return c
}

func (s *scripted) Ask(project string, components []string, _ bool) (Choice, error) {
	s.asked = append(s.asked, project)
	s.components = append(s.components, strings.Join(components, ", "))
	return s.next(), nil
}

func (s *scripted) AskDirty(project string) (Choice, error) {
	s.asked = append(s.asked, "dirty:"+project)
	if s.onDirty != nil {
		s.onDirty(project)
	}
	return s.next(), nil
}

type env struct {
	root, store, hubPath string
}

// newEnv gives the test its own config folder and a new store in its own
// data folder.
func newEnv(t *testing.T) env {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	dir := filepath.Join(data, "fripouille")
	if err := store.Open(dir, gitx.NewRunner()).Create(context.Background(), hub.Hub{}); err != nil {
		t.Fatal(err)
	}
	return env{root: t.TempDir(), store: dir, hubPath: filepath.Join(dir, hub.FileName)}
}

// editHub replaces the store's hub by hand and commits it, as a user would.
func (e env) editHub(t *testing.T, content string) {
	t.Helper()
	writeFile(t, e.hubPath, content)
	gitIn(t, e.store, "add", "-A")
	gitIn(t, e.store, "commit", "-q", "--allow-empty", "-m", "hand edit")
}

func (e env) saveHub(t *testing.T, h hub.Hub) {
	t.Helper()
	if err := hub.Save(e.hubPath, h); err != nil {
		t.Fatal(err)
	}
	gitIn(t, e.store, "add", "-A")
	gitIn(t, e.store, "commit", "-q", "--allow-empty", "-m", "hand edit")
}

// storeClean fails the test when the store has uncommitted changes.
func (e env) storeClean(t *testing.T) {
	t.Helper()
	out, err := exec.Command("git", "-C", e.store, "status", "--porcelain").Output()
	if err != nil || len(out) != 0 {
		t.Errorf("store not clean: %q, %v", out, err)
	}
}

func (e env) run(t *testing.T, p Prompter, tty bool, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	return e.runIn(t, e.root, p, tty, args...)
}

func (e env) runIn(t *testing.T, cwd string, p Prompter, tty bool, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	return e.runWith(t, nil, cwd, p, tty, args...)
}

func (e env) runWith(t *testing.T, g pulls.GitHub, cwd string, p Prompter, tty bool, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := newDiscoverCmd(discoverDeps{
		prompter: func(io.Reader, io.Writer) Prompter { return p },
		terminal: func(io.Reader, io.Writer) bool { return tty },
		getwd:    func() (string, error) { return cwd, nil },
		now:      func() time.Time { return time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC) },
		github:   func() pulls.GitHub { return g },
	})
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(append([]string{"--root", e.root}, args...))
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func (e env) hub(t *testing.T) hub.Hub {
	t.Helper()
	h, err := hub.Load(e.hubPath)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestRegister_createIgnoreSkip(t *testing.T) {
	e := newEnv(t)
	for _, n := range []string{"b", "c", "d"} {
		cleanRepo(t, filepath.Join(e.root, n))
	}
	p := &scripted{answers: []Choice{Create, Ignore, Skip}}
	stdout, stderr, err := e.run(t, p, true)
	if err != nil {
		t.Fatalf("discover error = %v", err)
	}
	if want := []string{"b", "c", "d"}; !reflect.DeepEqual(p.asked, want) {
		t.Errorf("asked %v, want %v (name order)", p.asked, want)
	}
	b := filepath.Join(e.root, "b")
	data, err := os.ReadFile(filepath.Join(b, ".fripouille.yml"))
	if err != nil {
		t.Fatalf("b has no .fripouille.yml: %v", err)
	}
	if !strings.Contains(string(data), "tags: [cli]") {
		t.Errorf(".fripouille.yml lacks the detected component:\n%s", data)
	}
	if !strings.Contains(stdout, "status: created") {
		t.Errorf("b is not reported as created:\n%s", stdout)
	}
	if exists(filepath.Join(e.root, "c", ".fripouille.yml")) || exists(filepath.Join(e.root, "d", ".fripouille.yml")) {
		t.Error("ignore or skip wrote a file")
	}
	h := e.hub(t)
	if !h.IsIgnored(filepath.Join(e.root, "c")) {
		t.Errorf("c is not on the ignored list: %+v", h.Ignored)
	}
	if got, ok := h.Instances["b"]; !ok || got.Path != b {
		t.Errorf("hub instances = %+v, want b at %s", h.Instances, b)
	}
	if _, ok := h.Instances["d"]; ok {
		t.Error("skipped d is in the hub")
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	last := strings.Join(lines[len(lines)-2:], "\n")
	if !strings.Contains(last, b) || !strings.Contains(last, "review") || !strings.Contains(last, "commit") {
		t.Errorf("stderr does not end with the action list:\n%s", stderr)
	}
	// The created file is not committed.
	out, err := exec.Command("git", "-C", b, "status", "--porcelain").Output()
	if err != nil || !strings.Contains(string(out), "?? .fripouille.yml") {
		t.Errorf("git status = %q, %v: want .fripouille.yml untracked", out, err)
	}

	// A second run: b is known, c is gone, d is asked again.
	p = &scripted{}
	stdout, stderr, err = e.run(t, p, true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.asked, []string{"d"}) {
		t.Errorf("second run asked %v, want [d]", p.asked)
	}
	if strings.Contains(stdout, "  c:") {
		t.Errorf("ignored c is reported:\n%s", stdout)
	}
	if !strings.Contains(stderr, "b: . (cli)") {
		t.Errorf("no summary line for known b:\n%s", stderr)
	}
	if strings.Contains(stderr, "review") {
		t.Errorf("action list printed with nothing created:\n%s", stderr)
	}
}

func TestRegister_dirtyRetry(t *testing.T) {
	e := newEnv(t)
	b := filepath.Join(e.root, "b")
	cleanRepo(t, b)
	writeFile(t, filepath.Join(b, "main.go"), "package main // changed\n")
	p := &scripted{
		answers: []Choice{Create, Retry},
		onDirty: func(string) { gitIn(t, b, "commit", "-q", "-am", "fix") },
	}
	stdout, _, err := e.run(t, p, true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.asked, []string{"b", "dirty:b"}) {
		t.Errorf("asked %v", p.asked)
	}
	if !exists(filepath.Join(b, ".fripouille.yml")) || !strings.Contains(stdout, "status: created") {
		t.Errorf("retry did not create:\n%s", stdout)
	}
}

func TestRegister_dirtySkip(t *testing.T) {
	e := newEnv(t)
	b := filepath.Join(e.root, "b")
	cleanRepo(t, b)
	writeFile(t, filepath.Join(b, "new.txt"), "x")
	stdout, _, err := e.run(t, &scripted{answers: []Choice{Create, Skip}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(b, ".fripouille.yml")) || !strings.Contains(stdout, "status: new") {
		t.Errorf("dirty skip wrote a file or changed status:\n%s", stdout)
	}
}

func TestRegister_noTerminal(t *testing.T) {
	e := newEnv(t)
	for _, n := range []string{"b", "c"} {
		cleanRepo(t, filepath.Join(e.root, n))
	}
	writeFile(t, filepath.Join(e.root, "c", "new.txt"), "x")
	p := &scripted{answers: []Choice{Create, Create}}

	_, stderr, err := e.run(t, p, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.asked) != 0 {
		t.Errorf("prompted without a terminal: %v", p.asked)
	}
	if !strings.Contains(stderr, "--create") || exists(filepath.Join(e.root, "b", ".fripouille.yml")) {
		t.Errorf("no-flag run: want a hint and no file:\n%s", stderr)
	}

	stdout, stderr, err := e.run(t, p, false, "--create")
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(e.root, "b", ".fripouille.yml")) {
		t.Error("--create did not create b's file")
	}
	if exists(filepath.Join(e.root, "c", ".fripouille.yml")) || !strings.Contains(stderr, "warning: c") {
		t.Errorf("dirty c: want no file and a warning naming c:\n%s", stderr)
	}
	if !strings.Contains(stdout, "status: created") {
		t.Errorf("b not reported created:\n%s", stdout)
	}

	if _, _, err := e.run(t, p, false, "--ignore"); err != nil {
		t.Fatal(err)
	}
	if !e.hub(t).IsIgnored(filepath.Join(e.root, "c")) {
		t.Error("--ignore did not ignore c")
	}
}

func TestRegister_conflictingFlags(t *testing.T) {
	e := newEnv(t)
	cleanRepo(t, filepath.Join(e.root, "b"))
	_, _, err := e.run(t, &scripted{}, false, "--create", "--ignore")
	if err == nil {
		t.Fatal("--create --ignore: want an error")
	}
	if len(e.hub(t).Instances) != 0 {
		t.Error("hub written despite the error")
	}
}

func TestRegister_missingInstance(t *testing.T) {
	e := newEnv(t)
	gone := filepath.Join(e.root, "..", "gone-repo")
	e.saveHub(t, hub.Hub{Instances: map[string]hub.Instance{"old": {Path: gone}}})
	_, stderr, err := e.run(t, &scripted{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "old") || !strings.Contains(stderr, gone) {
		t.Errorf("no warning for missing instance:\n%s", stderr)
	}
	if _, ok := e.hub(t).Instances["old"]; !ok {
		t.Error("missing instance was removed")
	}
}

func TestRegister_noGitIsNotCheckedForDirt(t *testing.T) {
	e := newEnv(t)
	writeFile(t, filepath.Join(e.root, "notes", "main", "go.mod"), "module x\n")
	writeConfigAt(t, "root_subpath: main\n")
	if _, _, err := e.run(t, &scripted{answers: []Choice{Create}}, true); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(e.root, "notes", "main", ".fripouille.yml")) {
		t.Error("project without git was not created")
	}
}

func TestRegister_corruptHubFailsFirst(t *testing.T) {
	e := newEnv(t)
	cleanRepo(t, filepath.Join(e.root, "b"))
	writeFile(t, e.hubPath, "nope: [\n")
	if _, _, err := e.run(t, &scripted{answers: []Choice{Create}}, true); err == nil || !strings.Contains(err.Error(), e.hubPath) {
		t.Fatalf("error = %v, want one naming the hub", err)
	}
	if exists(filepath.Join(e.root, "b", ".fripouille.yml")) {
		t.Error("file created despite a corrupt hub")
	}
}

func writeConfigAt(t *testing.T, content string) {
	t.Helper()
	writeFile(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "fripouille", "fripouille.yml"), content)
}

func TestTerminalPrompter(t *testing.T) {
	tests := []struct {
		input string
		want  Choice
		pr    bool
	}{
		{"c\n", Create, false}, {"create\n", Create, true}, {"i\n", Ignore, false}, {"s\n", Skip, false},
		{"\n", Skip, false}, {"", Skip, true}, {"what\nc\n", Create, false},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		p := newTerminalPrompter(strings.NewReader(tt.input), &out)
		got, err := p.Ask("b", []string{". (cli)"}, tt.pr)
		if err != nil || got != tt.want {
			t.Errorf("Ask(%q) = %v, %v; want %v", tt.input, got, err, tt.want)
		}
		if !strings.Contains(out.String(), "b") || !strings.Contains(out.String(), ". (cli)") {
			t.Errorf("prompt %q lacks the project or its components", out.String())
		}
		if strings.Contains(out.String(), "pull request") != tt.pr {
			t.Errorf("with --pr %v, the prompt is %q", tt.pr, out.String())
		}
	}
	for input, want := range map[string]Choice{"r\n": Retry, "retry\n": Retry, "s\n": Skip, "": Skip} {
		p := newTerminalPrompter(strings.NewReader(input), &bytes.Buffer{})
		if got, err := p.AskDirty("b"); err != nil || got != want {
			t.Errorf("AskDirty(%q) = %v, %v; want %v", input, got, err, want)
		}
	}
}

func TestIsTerminal(t *testing.T) {
	if isTerminal(&bytes.Buffer{}) {
		t.Error("a buffer is a terminal")
	}
	f, err := os.CreateTemp(t.TempDir(), "x")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // test cleanup
	if isTerminal(f) {
		t.Error("a regular file is a terminal")
	}
}

// tree maps every file under root to its content.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDiscover_readOnlyWithoutTerminalOrFlags(t *testing.T) {
	e := newEnv(t)
	cleanRepo(t, filepath.Join(e.root, "b"))
	writeFile(t, filepath.Join(e.root, "c", "Makefile"), "all:\n\ttouch made\n")
	gitIn(t, filepath.Join(e.root, "c"), "init", "-q")
	before := tree(t, e.root)
	if _, _, err := e.run(t, &scripted{answers: []Choice{Create, Create}}, false); err != nil {
		t.Fatal(err)
	}
	if after := tree(t, e.root); !reflect.DeepEqual(before, after) {
		t.Error("files under the root changed")
	}
}

func TestRegister_handEditedIgnoredList(t *testing.T) {
	e := newEnv(t)
	for _, n := range []string{"a", "b", "archive"} {
		cleanRepo(t, filepath.Join(e.root, n))
	}
	writeFile(t, filepath.Join(e.root, "a", ".fripouille.yml"), "components: {}\n")
	hand := filepath.ToSlash(filepath.Join(e.root, "archive"))
	e.editHub(t, "ignored:\n  - "+hand+"\n  - "+filepath.ToSlash(filepath.Join(e.root, "b"))+"\n")

	stdout, _, err := e.run(t, &scripted{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stdout, "  b:") || strings.Contains(stdout, "archive") {
		t.Errorf("hand-ignored projects reported:\n%s", stdout)
	}
	h := e.hub(t)
	if _, ok := h.Instances["a"]; !ok || !h.IsIgnored(hand) {
		t.Errorf("hub = %+v, want a registered and the hand entry kept", h)
	}

	// Undo: drop b from the list by hand.
	h.Ignored = []string{hand}
	e.saveHub(t, h)
	stdout, _, err = e.run(t, &scripted{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "status: new") || !strings.Contains(stdout, "  b:") {
		t.Errorf("b is not new again after the undo:\n%s", stdout)
	}
}

func TestRegister_hubLeftAloneWithoutChanges(t *testing.T) {
	e := newEnv(t)
	cleanRepo(t, filepath.Join(e.root, "b"))
	content := "# my notes\ninstances: {}\nignored: []\n"
	e.editHub(t, content)
	if _, _, err := e.run(t, &scripted{}, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(e.hubPath)
	if err != nil || string(data) != content {
		t.Errorf("hub rewritten without changes: %q, %v", data, err)
	}
}

func TestRegister_committedInStore(t *testing.T) {
	e := newEnv(t)
	cleanRepo(t, filepath.Join(e.root, "a"))
	if _, _, err := e.run(t, &scripted{answers: []Choice{Create}}, true); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.hub(t).Instances["a"]; !ok {
		t.Fatal("a not registered")
	}
	e.storeClean(t)
	out, err := exec.Command("git", "-C", e.store, "log", "-1", "--format=%s", "--", "hub.yml").Output()
	if err != nil || !strings.Contains(string(out), "a") {
		t.Errorf("last store commit = %q, %v; want one naming a", out, err)
	}
}

func TestRegister_dirtyStoreRefused(t *testing.T) {
	e := newEnv(t)
	cleanRepo(t, filepath.Join(e.root, "a"))
	writeFile(t, e.hubPath, "root: ~/x\n") // hand edit, not committed
	_, _, err := e.run(t, &scripted{answers: []Choice{Create}}, true)
	if err == nil || !strings.Contains(err.Error(), e.store) {
		t.Fatalf("error = %v, want one naming the store", err)
	}
	if data, _ := os.ReadFile(e.hubPath); string(data) != "root: ~/x\n" {
		t.Errorf("hand edit overwritten: %q", data)
	}
}

func TestDiscover_ignoredCurrentFolder(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "anklipper")
	cleanRepo(t, dir)
	entry := filepath.ToSlash(dir)

	// Keep ignoring.
	e.editHub(t, "ignored:\n  - "+entry+"\n")
	p := &scripted{}
	stdout, _, err := e.runIn(t, dir, p, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.asked) == 0 || p.asked[0] != "unignore:"+entry+":false" {
		t.Errorf("asked %v, want the un-ignore question naming %s", p.asked, entry)
	}
	if strings.Contains(stdout, "anklipper") || !e.hub(t).IsIgnored(entry) {
		t.Errorf("declined, yet anklipper is reported or no longer ignored:\n%s", stdout)
	}

	// Ignored by mistake.
	p = &scripted{unignore: true}
	stdout, _, err = e.runIn(t, dir, p, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.hub(t).IsIgnored(entry) || !strings.Contains(stdout, "anklipper") {
		t.Errorf("accepted, yet still ignored or not reported:\n%s", stdout)
	}
	if !reflect.DeepEqual(p.asked, []string{"unignore:" + entry + ":false", "anklipper"}) {
		t.Errorf("asked %v, want the un-ignore question then the new project", p.asked)
	}
	e.storeClean(t)
	logCmd := exec.Command("git", "-C", e.store, "log", "-1", "--format=%s")
	logCmd.Env = gitEnv()
	if log, _ := logCmd.Output(); !strings.Contains(string(log), "unignore "+entry) { //nolint:errcheck // an empty log fails the check below
		t.Errorf("store commit = %q", log)
	}
}

func TestDiscover_ignoredByWildcard(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "old-api")
	cleanRepo(t, dir)
	entry := filepath.ToSlash(filepath.Join(e.root, "old-*"))
	e.editHub(t, "ignored:\n  - "+entry+"\n")
	p := &scripted{}
	if _, _, err := e.runIn(t, dir, p, true); err != nil {
		t.Fatal(err)
	}
	if len(p.asked) == 0 || p.asked[0] != "unignore:"+entry+":true" {
		t.Errorf("asked %v, want a wildcard question about %s", p.asked, entry)
	}
}

func TestDiscover_ignoredCurrentFolderWithoutTerminal(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "anklipper")
	cleanRepo(t, dir)
	entry := filepath.ToSlash(dir)
	e.editHub(t, "ignored:\n  - "+entry+"\n")
	_, stderr, err := e.runIn(t, dir, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, entry) || !strings.Contains(stderr, "on a terminal") {
		t.Errorf("stderr = %q, want the entry and a hint", stderr)
	}
	if !e.hub(t).IsIgnored(entry) {
		t.Error("the hub changed without a terminal")
	}
}

func TestTerminalPrompter_unignore(t *testing.T) {
	for _, tt := range []struct {
		input    string
		wildcard bool
		want     bool
		says     string
	}{
		{"y\n", false, true, "Stop ignoring it?"},
		{"\n", false, false, "Stop ignoring it?"},
		{"n\n", true, false, "also stops ignoring every other folder it matches"},
	} {
		var out bytes.Buffer
		got, err := newTerminalPrompter(strings.NewReader(tt.input), &out).AskUnignore("/w/a", "/w/*", tt.wildcard)
		if err != nil || got != tt.want || !strings.Contains(out.String(), tt.says) {
			t.Errorf("AskUnignore(%q) = %v, %v, said %q", tt.input, got, err, out.String())
		}
	}
}

func TestDiscover_unignoreOutsideRoot(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(t.TempDir(), "elsewhere")
	cleanRepo(t, dir)
	entry := filepath.ToSlash(dir)
	e.editHub(t, "ignored:\n  - "+entry+"\n")
	_, stderr, err := e.runIn(t, dir, &scripted{unignore: true}, true)
	if err != nil {
		t.Fatal(err)
	}
	if e.hub(t).IsIgnored(entry) || !strings.Contains(stderr, "outside the root") {
		t.Errorf("entry kept or no note: %q", stderr)
	}
}

func TestDiscover_summaryNamesTags(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "yarkie")
	cleanRepo(t, dir)
	writeFile(t, filepath.Join(dir, ".fripouille.yml"), "components:\n  tools: { tags: [cli] }\n  ui: { tags: [htmx, cli] }\n  web: { tags: [] }\n  infra: {}\n")
	_, stderr, err := e.run(t, &scripted{}, false)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, stderr, "yarkie: tools (cli), ui (cli, htmx), web (no tags)\n")
}

func TestDiscover_ignoreForgetsInstance(t *testing.T) {
	for name, tt := range map[string]struct {
		p    *scripted
		args []string
	}{
		"answer": {p: &scripted{answers: []Choice{Ignore}}},
		"flag":   {args: []string{"--ignore"}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			docs := filepath.Join(e.root, "docs")
			cleanRepo(t, docs)
			e.saveHub(t, hub.Hub{Instances: map[string]hub.Instance{"docs": {Path: docs}}})
			if _, _, err := e.run(t, tt.p, tt.p != nil, tt.args...); err != nil {
				t.Fatal(err)
			}
			if h := e.hub(t); len(h.Instances) != 0 || !h.IsIgnored(docs) {
				t.Errorf("hub = %+v, want docs ignored and no instance", h)
			}
		})
	}
}
