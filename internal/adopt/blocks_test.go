package adopt_test

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/adopt"
)

const (
	ignoreBegin = "# frip:begin tooling/gitignore\n"
	ignoreEnd   = "# frip:end tooling/gitignore\n"
)

func TestBlock(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "fripouille")
	server := filepath.Join(dir, "server")
	write(t, filepath.Join(server, "pyproject.toml"), "[project]\nname = \"x\"\n")
	write(t, filepath.Join(dir, ".gitignore"), ignoreBegin+".env\n"+ignoreEnd+"bin/\n")
	goCLI(t, dir)

	res, err := e.adoptFrom(t, "tooling", server, "gitignore", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Component != "." || res.Version != 1 {
		t.Errorf("Result = %+v, want component .", res)
	}
	want := map[string][]byte{".gitignore": []byte(".env\n")}
	if got, err := e.store.Version("tooling/gitignore", 1); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("version = %q, %v", got, err)
	}
	if got := synced(t, dir, ".", "tooling/gitignore"); got.Version != 1 || got.Path != ".gitignore" {
		t.Errorf("synced = %+v", got)
	}
	if _, err := e.adoptFrom(t, "tooling", dir, "gitignore", "server"); err == nil || !strings.Contains(err.Error(), "whole repository") {
		t.Errorf("with a component: %v", err)
	}
}

func TestBlock_notThere(t *testing.T) {
	for name, tt := range map[string]struct{ content, want string }{
		"no block": {".env\n", "no block tooling/gitignore in .gitignore"},
		"broken":   {ignoreBegin + ".env\n", "at line 1 has no # frip:end tooling/gitignore"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			dir := filepath.Join(e.root, "a")
			write(t, filepath.Join(dir, ".gitignore"), tt.content)
			goCLI(t, dir)
			if _, err := e.adoptFrom(t, "tooling", dir, "gitignore", ""); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestPull_block(t *testing.T) {
	e, g, dir := published(t)
	ignore := filepath.Join(dir, ".gitignore")
	write(t, ignore, ignoreBegin+".env\n"+ignoreEnd+"bin/\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "block")
	push(t, dir)

	write(t, ignore, ignoreBegin+".env\n"+ignoreEnd+"bin/\nmine/\n") // not in the block
	p, _ := openPull(t, e.prOptions(g, dir, "tooling/gitignore"))
	if got := string(p.Units[0].New[".gitignore"]); got != ".env\n" {
		t.Errorf("New = %q, want the block", got)
	}
	write(t, ignore, ignoreBegin+".envrc\n"+ignoreEnd)
	if _, err := adopt.Make(context.Background(), e.prOptions(g, dir, "tooling/gitignore")); err == nil || !strings.Contains(err.Error(), "not the same here") {
		t.Errorf("with an edit in the block: %v", err)
	}
}

// @openspec strand-tooling#adopting-it
func TestBlock_computed(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.root, "a")
	write(t, filepath.Join(dir, ".github", "dependabot.yml"), "updates:\n# frip:begin tooling/dependabot\n# frip:end tooling/dependabot\n")
	goCLI(t, dir)
	if _, err := e.adoptFrom(t, "tooling", dir, "dependabot", ""); err == nil || !strings.Contains(err.Error(), "frip works it out") {
		t.Errorf("error = %v", err)
	}
}
