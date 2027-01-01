package update_test

import (
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/update"
)

const (
	ignoreBegin = "# frip:begin tooling/gitignore\n"
	ignoreEnd   = "# frip:end tooling/gitignore\n"
	ignoreV1    = "a\nb\nc\nd\n.env\n"
	ignoreV2    = "a\nb\nc\nd\n.env\n.envrc\n"
)

func updateIgnore(t *testing.T, content string) update.InstancePlan {
	t.Helper()
	e := newEnv(t)
	e.versionOf(t, "tooling/gitignore", ".gitignore", 1, map[string]string{".gitignore": ignoreV1})
	e.versionOf(t, "tooling/gitignore", ".gitignore", 2, map[string]string{".gitignore": ignoreV2})
	dir := e.instance(t, "a", map[string]string{
		".gitignore": content, instance.FileName: "components: {}\nsynced:\n  .:\n    tooling/gitignore: {version: 1, path: .gitignore}\n",
	}, "")
	return only(t, plan(t, e, dir))
}

func TestUpdate_block(t *testing.T) {
	const above, below = "# mine \r\n", "output/\n\n  # no line end"
	ip := updateIgnore(t, above+ignoreBegin+ignoreV1+ignoreEnd+below)
	got := string(ip.Files[".gitignore"])
	if want := above + ignoreBegin + ignoreV2 + ignoreEnd + below; got != want {
		t.Errorf(".gitignore = %q, want %q", got, want)
	}
	if got := string(updateIgnore(t, ignoreBegin+"mine\n"+ignoreV1+ignoreEnd).Files[".gitignore"]); got != ignoreBegin+"mine\n"+ignoreV2+ignoreEnd {
		t.Errorf("with an edit in the block: %q", got)
	}
}

func TestUpdate_blockConflict(t *testing.T) {
	ip := updateIgnore(t, "x\ny\n"+ignoreBegin+ignoreV1+"mine\n"+ignoreEnd)
	if len(ip.Files) != 0 || len(ip.Units) != 1 || len(ip.Units[0].Conflicts) != 1 {
		t.Fatalf("plan = %+v", ip)
	}
	c := ip.Units[0].Conflicts[0]
	if c.Path != ".gitignore" || len(c.Lines) != 1 || c.Lines[0].Start != 9 {
		t.Errorf("conflict = %+v, want line 9 of the file", c)
	}
}

func TestUpdate_blockNotThere(t *testing.T) {
	for content, want := range map[string]string{
		ignoreBegin + "x\n":   "at line 1 has no # frip:end",
		ignoreEnd + "output/": "at line 1 has no # frip:begin",
	} {
		ip := updateIgnore(t, content)
		if len(ip.Files) != 0 || len(ip.Warnings) != 1 || !strings.Contains(ip.Warnings[0], want) {
			t.Errorf("%q: files %q, warnings %q, want %q", content, ip.Files, ip.Warnings, want)
		}
	}
	// One that is gone is put back.
	ip := updateIgnore(t, ".env\n")
	if got := string(ip.Files[".gitignore"]); got != ignoreBegin+ignoreV2+ignoreEnd+"\n.env\n" || ip.LeaveOpen() == "" {
		t.Errorf("without the block: %q, left open %q", got, ip.LeaveOpen())
	}
}
