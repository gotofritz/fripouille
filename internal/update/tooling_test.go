package update_test

import (
	"testing"

	"github.com/gotofritz/fripouille/internal/instance"
)

func TestUpdate_toolingComponent(t *testing.T) {
	const file = "server/ruff.shared.toml"
	e := newEnv(t)
	e.versionOf(t, "tooling/ruff", "ruff.shared.toml", 1, map[string]string{"ruff.shared.toml": "line-length = 100\n"})
	e.versionOf(t, "tooling/ruff", "ruff.shared.toml", 2, map[string]string{"ruff.shared.toml": "line-length = 120\n"})
	dir := e.instance(t, "nutrisho", map[string]string{
		"server/pyproject.toml": "[project]\nname = \"x\"\n", file: "line-length = 100\n", "server/.ruff.toml": "extend = \"ruff.shared.toml\"\n",
		instance.FileName: "components:\n  server: { function: django-app }\nsynced:\n  server:\n    tooling/ruff: {version: 1, path: " + file + "}\n",
	}, "")
	ip := only(t, plan(t, e, dir))
	if got := string(ip.Files[file]); got != "line-length = 120\n" || len(ip.Files) != 2 {
		t.Errorf("files = %q", ip.Files)
	}
	f, _ := instance.Parse(ip.Files[instance.FileName])
	if got := f.Synced["server"]["tooling/ruff"].Version; got != 2 {
		t.Errorf("synced version = %d, want 2", got)
	}
}
