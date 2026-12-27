package scan_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/scan"
)

func TestLocate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "api")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, "ui", "package.json"), "{}\n")
	write(t, filepath.Join(dir, "ui", "src", "a.js"), "1\n")
	repo(t, dir, "git@github.com:me/api.git")
	ctx, cfg, git := context.Background(), config.Config{MaxDepth: 2}, gitx.NewRunner()

	in, err := scan.Locate(ctx, filepath.Join(dir, "ui", "src"), cfg, git, hub.Hub{Instances: map[string]hub.Instance{"mine": {Path: dir}}})
	if err != nil {
		t.Fatal(err)
	}
	if in.Dir != dir || in.Name != "mine" || in.GitHub != "me/api" {
		t.Errorf("Locate() = %+v", in)
	}
	if got, want := in.Owned("ui"), []string{"package.json", "src/a.js"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Owned(ui) = %v, want %v", got, want)
	}
	if got, want := in.Owned("."), []string{".fripouille.yml", "Makefile"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Owned(.) = %v, want %v", got, want)
	}
	for _, tc := range []struct{ named, cwd, want string }{
		{"", filepath.Join(dir, "ui", "src"), "ui"},
		{"", dir, "."},
		{"ui/", dir, "ui"},
		{".", filepath.Join(dir, "ui"), "."},
	} {
		if got, err := in.Component(tc.named, tc.cwd); got != tc.want || err != nil {
			t.Errorf("Component(%q, %s) = %q, %v; want %q", tc.named, tc.cwd, got, err, tc.want)
		}
	}
	if _, err := in.Component("nope", dir); err == nil {
		t.Error("an unknown component was accepted")
	}

	if in, err = scan.Locate(ctx, dir, cfg, git, hub.Hub{}); err != nil || in.Name != "api" {
		t.Errorf("without a hub entry: name %q, error %v", in.Name, err)
	}
	if _, err := scan.Locate(ctx, t.TempDir(), cfg, git, hub.Hub{}); err == nil || !strings.Contains(err.Error(), "not inside an instance") {
		t.Errorf("outside an instance: error = %v", err)
	}
}

func TestLocateAt(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "api")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components:\n  docs: { function: library }\n")
	write(t, filepath.Join(dir, ".github", "workflows", "ci.yml"), "x\n")
	write(t, filepath.Join(dir, ".hidden", "go.mod"), "module x\n")
	write(t, filepath.Join(dir, "ui", "package.json"), "{}\n")
	repo(t, dir, "git@github.com:me/api.git")
	ctx, cfg, git := context.Background(), config.Config{MaxDepth: 2}, gitx.NewRunner()
	rev, err := git.Run(ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev = strings.TrimSpace(rev)
	// Neither of these is in the commit.
	write(t, filepath.Join(dir, "web", "package.json"), "{}\n")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")

	in, err := scan.LocateAt(ctx, dir, rev, cfg, git, hub.Hub{Instances: map[string]hub.Instance{"mine": {Path: dir}}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".fripouille.yml", ".github/workflows/ci.yml", "Makefile", "ui/package.json"}; !reflect.DeepEqual(in.Files, want) {
		t.Errorf("Files = %v, want %v", in.Files, want)
	}
	if in.Dir != dir || in.Name != "mine" || in.GitHub != "me/api" {
		t.Errorf("LocateAt() = %+v", in)
	}
	var comps []string
	for c := range in.Components {
		comps = append(comps, c)
	}
	sort.Strings(comps)
	if want := []string{"docs", "ui"}; !reflect.DeepEqual(comps, want) {
		t.Errorf("components = %v, want %v", comps, want)
	}
}

func TestLocateAt_notRegistered(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "api")
	repo(t, dir, "git@github.com:me/api.git")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	in, err := scan.LocateAt(context.Background(), dir, "HEAD", config.Config{MaxDepth: 2}, gitx.NewRunner(), hub.Hub{})
	if !errors.Is(err, scan.ErrNoInstance) {
		t.Errorf("error = %v, want ErrNoInstance", err)
	}
	if len(in.Files) == 0 || in.Components == nil {
		t.Errorf("the rest is missing: %+v", in)
	}
}
