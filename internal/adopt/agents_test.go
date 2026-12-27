package adopt_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/gitx"
)

const (
	tddLink   = ".claude/skills/tdd"
	tddTarget = "../../.agents/skills/tdd"
)

// withTDD makes a committed instance at dir with agents/tdd, whose link for
// Claude leads to target.
func withTDD(t *testing.T, dir, target string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege on Windows")
	}
	write(t, filepath.Join(dir, ".agents", "rules", "tdd.md"), "rule\n")
	write(t, filepath.Join(dir, ".agents", "skills", "tdd", "SKILL.md"), "skill\n")
	if err := os.MkdirAll(filepath.Join(dir, ".claude", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, tddLink)); err != nil {
		t.Fatal(err)
	}
	goCLI(t, dir)
}

func TestAgents(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	withTDD(t, dir, tddTarget)
	if _, err := e.adoptFrom(t, "agents", filepath.Join(dir, "mk"), "tdd", ""); err != nil {
		t.Fatal(err)
	}
	want := map[string][]byte{
		".agents/rules/tdd.md": []byte("rule\n"), ".agents/skills/tdd/SKILL.md": []byte("skill\n"),
		tddLink: gitx.Link(tddTarget),
	}
	if got, err := e.store.Version("agents/tdd", 1); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("version = %q, %v", got, err)
	}
	if got := synced(t, dir, ".", "agents/tdd"); got.Version != 1 || got.Path != ".agents/rules/tdd.md" {
		t.Errorf("synced = %+v", got)
	}
}

func TestAgents_linkToHome(t *testing.T) {
	const home = "/Users/me/skills/tdd"
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	withTDD(t, dir, home)
	_, err := e.adoptFrom(t, "agents", dir, "tdd", "")
	if err == nil || !strings.Contains(err.Error(), tddLink+" is a link to "+home) {
		t.Errorf("error = %v, want one naming the link", err)
	}
	unchanged(t, e, dir)
}

// A file or folder deleted here, and not committed, stops adopt.
func TestAgents_skillOfAFamilyDeleted(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "api")
	write(t, filepath.Join(dir, ".agents", "rules", "openspec.md"), "rule\n")
	write(t, filepath.Join(dir, ".agents", "skills", "openspec-explore", "SKILL.md"), "skill\n")
	goCLI(t, dir)
	if err := os.RemoveAll(filepath.Join(dir, ".agents", "skills")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.adoptFrom(t, "agents", dir, "openspec", ""); err == nil || !strings.Contains(err.Error(), "not committed") {
		t.Errorf("error = %v, want one about the deleted skill", err)
	}
}

// The link here and the one on GitHub are compared by their targets.
func TestPull_agentsLink(t *testing.T) {
	e, g := newEnv(t), newGitHub(t)
	dir := filepath.Join(e.root, "api")
	withTDD(t, dir, tddTarget)
	g.publish(t, dir)
	if p, _ := openPull(t, e.prOptions(g, dir, "agents/tdd")); len(p.Units) != 1 || !p.Units[0].Created {
		t.Errorf("plan = %+v", p)
	}
}
