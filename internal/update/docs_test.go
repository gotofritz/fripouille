package update_test

import (
	"testing"

	"github.com/gotofritz/fripouille/internal/instance"
)

// The shared text is updated, and a licence that is not recorded is left alone.
func TestUpdate_docs(t *testing.T) {
	e := newEnv(t)
	e.versionOf(t, "docs/contributing", "CONTRIBUTING.md", 1, map[string]string{"CONTRIBUTING.md": "one\n"})
	e.versionOf(t, "docs/contributing", "CONTRIBUTING.md", 2, map[string]string{"CONTRIBUTING.md": "two\n"})
	e.versionOf(t, "docs/license", "LICENSE", 1, map[string]string{"LICENSE": "MIT\n"})
	dir := e.instance(t, "blog", map[string]string{
		"CONTRIBUTING.md": "one\n", "LICENSE": "theirs\n", "README.md": "# blog\n",
		instance.FileName: "components: {}\nsynced:\n  .:\n    docs/contributing: {version: 1, path: CONTRIBUTING.md}\n",
	}, "")
	ip := only(t, plan(t, e, dir))
	if got := string(ip.Files["CONTRIBUTING.md"]); got != "two\n" || len(ip.Files) != 2 {
		t.Errorf("files = %q", ip.Files)
	}
}
