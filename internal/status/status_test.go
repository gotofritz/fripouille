package status_test

import (
	"bytes"
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/status"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "2",
		// No background maintenance after a commit: it could write under
		// .git while a test compares the tree before and after.
		"GIT_CONFIG_KEY_0": "maintenance.auto", "GIT_CONFIG_VALUE_0": "false",
		"GIT_CONFIG_KEY_1": "gc.auto", "GIT_CONFIG_VALUE_1": "0"} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "init.defaultBranch=main", "-C", dir}, args...)
	cmd := exec.Command("git", full...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2026-11-28T10:00:00Z", "GIT_COMMITTER_DATE=2026-11-28T10:00:00Z")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// commit turns dir into a repository holding everything in it.
func commit(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "init")
}

const goMakefile = `help: ## List targets
	@grep -E '^[a-z]+:' Makefile

lint:
	golangci-lint run

test:
	go test ./...

qa: lint test

install:
	go install .
`

// goCLI makes a known go cli instance at dir with the given Makefile.
func goCLI(t *testing.T, dir, makefile string) {
	t.Helper()
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, "go.mod"), "module x\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n")
	write(t, filepath.Join(dir, "Makefile"), makefile)
	commit(t, dir)
}

func fixedNow() time.Time { return time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC) }

func run(t *testing.T, opts status.Options) status.Result {
	t.Helper()
	if opts.Git == nil {
		opts.Git = gitx.NewRunner()
	}
	if opts.Config.MaxDepth == 0 {
		opts.Config.MaxDepth = 2
	}
	opts.Now = fixedNow
	if gh, ok := opts.GitHub.(*fakeGitHub); ok {
		gh.root = opts.Root
	}
	res, err := status.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return res
}

func TestRun_scope(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "a"), goMakefile)
	goCLI(t, filepath.Join(root, "c"), goMakefile)
	write(t, filepath.Join(root, "b", "Makefile"), "all:\n")
	commit(t, filepath.Join(root, "b"))

	res := run(t, status.Options{Root: root})
	if got := keys(res.Report.ByInstance); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Errorf("instances = %v, want [a c] (b has no .fripouille.yml)", got)
	}

	res = run(t, status.Options{Root: root, Cwd: filepath.Join(root, "a", "sub")})
	if got := keys(res.Report.ByInstance); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("inside a: instances = %v, want [a]", got)
	}
}

func TestRun_strandSelection(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "a"), goMakefile)
	if got := run(t, status.Options{Root: root}).Report.Strands; !reflect.DeepEqual(got, []string{"agents", "docs", "github", "make", "tooling"}) {
		t.Errorf("no selection: strands = %v, want every strand", got)
	}
	sel := strandsNamed("make")
	if got := run(t, status.Options{Root: root, Strands: sel}).Report.Strands; !reflect.DeepEqual(got, []string{"make"}) {
		t.Errorf("--make: strands = %v", got)
	}
}

func TestRun_filesByComponent(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nutrisho")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, ".gitignore"), "node_modules/\n")
	write(t, filepath.Join(dir, "Makefile"), goMakefile)
	write(t, filepath.Join(dir, "extension", "package.json"), "{}")
	write(t, filepath.Join(dir, "extension", "tsconfig.json"), "{}")
	write(t, filepath.Join(dir, "extension", "wxt.config.ts"), "")
	write(t, filepath.Join(dir, "extension", "Makefile"), "test:\n\tpnpm test\n")
	write(t, filepath.Join(dir, "extension", "node_modules", "pkg", "Makefile"), "x:\n")
	write(t, filepath.Join(dir, "third_party", "lib", "Makefile"), "x:\n")
	commit(t, filepath.Join(dir, "third_party", "lib"))
	commit(t, dir)
	write(t, filepath.Join(dir, "mk", "new.mk"), "new:\n\techo\n") // untracked

	res := run(t, status.Options{Root: root})
	mk := res.Report.ByInstance["nutrisho"].Strands["make"]
	if mk == nil {
		t.Fatal("make strand is absent")
	}
	root0, ext := mk.Components["."], mk.Components["extension"]
	if f, ok := root0.Files["Makefile"]; !ok || f.LastCommit != "2026-11-28" || !strings.HasPrefix(f.Fingerprint, "sha256:") {
		t.Errorf(". Makefile = %+v", f)
	}
	if f, ok := root0.Files["mk/new.mk"]; !ok || f.LastCommit != "" {
		t.Errorf("untracked mk/new.mk = %+v, %v; want listed with no date", f, ok)
	}
	if _, ok := ext.Files["Makefile"]; !ok || len(ext.Files) != 1 {
		t.Errorf("extension files = %v, want only Makefile (no node_modules)", ext.Files)
	}
	for name, c := range mk.Components {
		for f := range c.Files {
			if strings.Contains(f, "third_party") || strings.Contains(f, "node_modules") {
				t.Errorf("%s lists %s", name, f)
			}
		}
	}
	if mk.LastCommit != "2026-11-28" {
		t.Errorf("strand last_commit = %q", mk.LastCommit)
	}
	if got := ext.Missing; !reflect.DeepEqual(got, []string{"help", "lint", "qa"}) {
		t.Errorf("extension missing = %v, want [help lint qa] (no install for typescript)", got)
	}
}

func TestRun_noGit(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "a"), goMakefile)
	res := run(t, status.Options{Root: root, Git: &gitx.Runner{Bin: filepath.Join(root, "no-git"), Timeout: time.Second}})
	f := res.Report.ByInstance["a"].Strands["make"].Components["."].Files["Makefile"]
	if f.LastCommit != "" || f.Fingerprint == "" {
		t.Errorf("Makefile without git = %+v, want a fingerprint and no date", f)
	}
}

func TestRun_strandAbsent(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "api"), goMakefile)
	dir := filepath.Join(root, "docs")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, "README.md"), "x")
	commit(t, dir)
	res := run(t, status.Options{Root: root})
	if mk, ok := res.Report.ByInstance["docs"].Strands["make"]; !ok || mk != nil {
		t.Errorf("docs make strand = %v, %v; want present and empty", mk, ok)
	}
	if got := res.Report.ByInstance["docs"].Components; len(got) != 0 {
		t.Errorf("docs components = %v, want none", got)
	}
	if got := res.Report.ByStrand["make"].Without; !reflect.DeepEqual(got, []string{"docs"}) {
		t.Errorf("without = %v, want [docs]", got)
	}
}

func TestRun_includeOfMissingFile(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "api"), "include does-not-exist.mk\n"+goMakefile)
	res := run(t, status.Options{Root: root})
	if _, ok := res.Report.ByInstance["api"].Strands["make"].Components["."].Files["Makefile"]; !ok {
		t.Error("Makefile is not listed")
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestRun_componentsWithoutStrandFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "yarkie")
	write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(dir, "tools", "pyproject.toml"), "[project]\n")
	write(t, filepath.Join(dir, "ui", "package.json"), "{}")
	write(t, filepath.Join(dir, "ui", "tsconfig.json"), "{}")
	write(t, filepath.Join(dir, "ui", "vite.config.ts"), "")
	write(t, filepath.Join(dir, "ui", "index.html"), "")
	commit(t, dir)
	in := run(t, status.Options{Root: root}).Report.ByInstance["yarkie"]
	if mk := in.Strands["make"]; mk != nil {
		t.Errorf("make strand = %+v, want empty", mk)
	}
	want := map[string]status.ComponentInfo{
		"tools": {Languages: []string{"python"}, Function: "unknown"},
		"ui":    {Languages: []string{"typescript"}, Function: "spa"},
	}
	if !reflect.DeepEqual(in.Components, want) {
		t.Errorf("components = %+v, want %+v", in.Components, want)
	}
}

func component(t *testing.T, res status.Result, inst, comp string) status.Component {
	t.Helper()
	mk := res.Report.ByInstance[inst].Strands["make"]
	if mk == nil {
		t.Fatalf("%s has no make strand", inst)
	}
	return mk.Components[comp]
}

func TestRun_targets(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	write(t, filepath.Join(dir, "mk", "go.mk"), "qa: lint test\ntest:\n\tgo test ./...\nlint:\n\tgolangci-lint run\nvet:\n\tgo vet\n")
	write(t, filepath.Join(dir, "mk", "release.mk"), "release:\n\tgoreleaser\n")
	goCLI(t, dir, "include mk/go.mk\n\nhelp:\n\t@echo help\n\nlint: vet\n\techo own\n\nqa: scenarios\n\nseed-db:\n\tgo run ./seed\n\nrelease:\n\techo\n")

	res := run(t, status.Options{Root: root})
	c := component(t, res, "api", ".")
	got := map[string]status.Target{}
	for name, tg := range c.Targets {
		got[name] = status.Target{File: tg.File, Kind: tg.Kind}
	}
	if !reflect.DeepEqual(got, map[string]status.Target{
		"help":    {File: "Makefile", Kind: "required"},
		"lint":    {File: "Makefile", Kind: "required"},
		"qa":      {File: "mk/go.mk", Kind: "shared"},
		"test":    {File: "mk/go.mk", Kind: "shared"},
		"vet":     {File: "mk/go.mk", Kind: "shared"},
		"seed-db": {File: "Makefile", Kind: "local"},
		"release": {File: "Makefile", Kind: "local"},
	}) {
		t.Errorf("targets = %+v", got)
	}
	if !reflect.DeepEqual(c.Missing, []string{"install"}) {
		t.Errorf("missing = %v, want [install]", c.Missing)
	}
	if !reflect.DeepEqual(c.Overrides, map[string]string{"lint": "go"}) {
		t.Errorf("overrides = %v, want lint: go", c.Overrides)
	}
	if len(res.Warnings) != 1 || !hasWarning(res.Warnings, "release", "Makefile", "mk/release.mk") {
		t.Errorf("warnings = %q, want only release defined twice", res.Warnings)
	}
}

func TestRun_sameTargetInTwoIncludes(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	write(t, filepath.Join(dir, "mk", "common.mk"), "help:\n\techo a\n")
	write(t, filepath.Join(dir, "mk", "go.mk"), "help:\n\techo b\n")
	goCLI(t, dir, "include mk/common.mk mk/go.mk\n")
	res := run(t, status.Options{Root: root})
	if got := component(t, res, "api", ".").Targets["help"]; got.File != "mk/common.mk" || got.Kind != "shared" {
		t.Errorf("help = %+v, want it from mk/common.mk", got)
	}
	if !hasWarning(res.Warnings, "help", "mk/common.mk", "mk/go.mk") {
		t.Errorf("warnings = %q, want help defined twice", res.Warnings)
	}
}

func TestRun_missingIncludes(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "podcast-creator"), goMakefile)

	luthor := filepath.Join(root, "luthor")
	write(t, filepath.Join(luthor, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(luthor, "Package.swift"), "")
	write(t, filepath.Join(luthor, "Makefile"), goMakefile)
	write(t, filepath.Join(luthor, "infra", "main.tf"), "")
	commit(t, luthor)

	nutrisho := filepath.Join(root, "nutrisho")
	write(t, filepath.Join(nutrisho, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(nutrisho, "Makefile"), goMakefile)
	write(t, filepath.Join(nutrisho, "mk", "python.mk"), "test:\n\tpytest\n")
	write(t, filepath.Join(nutrisho, "server", "pyproject.toml"), "")
	write(t, filepath.Join(nutrisho, "tools", "go.mod"), "")
	commit(t, nutrisho)

	one := hub.Unit{Versions: map[int]hub.Version{1: {Fingerprint: "x"}}}
	missing := func(units map[string]hub.Unit, name string) map[string][]string {
		return run(t, status.Options{Root: root, Units: units}).Report.ByInstance[name].Strands["make"].MissingUnits
	}
	units := map[string]hub.Unit{"make/common": one, "make/go": one, "make/python": one}
	for name, want := range map[string]map[string][]string{
		"podcast-creator": {".": {"common", "go"}},
		"luthor":          {".": {"common"}}, // nobody has written terraform or swift
		"nutrisho":        {".": {"common"}, "tools": {"go"}},
	} {
		if got := missing(units, name); !reflect.DeepEqual(got, want) {
			t.Errorf("%s missing units = %v, want %v", name, got, want)
		}
	}
	if got := missing(nil, "podcast-creator"); len(got) != 0 {
		t.Errorf("empty hub: missing units = %v, want none", got)
	}
}

func TestRun_byStrand(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "api"), goMakefile)
	goCLI(t, filepath.Join(root, "worker"), goMakefile)
	goCLI(t, filepath.Join(root, "web"), strings.Replace(goMakefile, "go test ./...", "go test -race ./...", 1))
	ext := filepath.Join(root, "anklipper")
	write(t, filepath.Join(ext, ".fripouille.yml"), "components: {}\n")
	write(t, filepath.Join(ext, "package.json"), "{}")
	write(t, filepath.Join(ext, "tsconfig.json"), "{}")
	write(t, filepath.Join(ext, "wxt.config.ts"), "")
	write(t, filepath.Join(ext, "Makefile"), goMakefile)
	commit(t, ext)

	res := run(t, status.Options{Root: root})
	groups := res.Report.ByStrand["make"].Groups
	goCli, ok := groups["go/cli"]
	if !ok {
		t.Fatalf("groups = %v, want go/cli", keys(groups))
	}
	if files := goCli.Files["Makefile"]; len(files) != 2 || !reflect.DeepEqual(files[0].In, []string{"api/.", "worker/."}) || !reflect.DeepEqual(files[1].In, []string{"web/."}) {
		t.Errorf("go/cli Makefile variants = %+v, want 2", files)
	}
	tests := goCli.Targets["test"]
	if len(tests) != 2 || !reflect.DeepEqual(tests[0].In, []string{"api/.", "worker/."}) || !reflect.DeepEqual(tests[1].In, []string{"web/."}) {
		t.Errorf("go/cli test variants = %+v", tests)
	}
	if lint := goCli.Targets["lint"]; len(lint) != 1 || len(lint[0].In) != 3 {
		t.Errorf("go/cli lint variants = %+v, want one with all three", lint)
	}
	te, ok := groups["typescript/browser-extension"]
	if !ok || !reflect.DeepEqual(te.Targets["test"][0].In, []string{"anklipper/."}) {
		t.Errorf("typescript/browser-extension = %+v", te)
	}
	if _, ok := te.Targets["install"]; ok {
		t.Error("install compared for a typescript component, where it is local")
	}
}

func TestRun_missingByStrand(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "api"), "help:\n\techo\nlint:\n\techo\ntest:\n\techo\n")
	res := run(t, status.Options{Root: root})
	if got := res.Report.ByStrand["make"].Groups["go/cli"].Missing; !reflect.DeepEqual(got, map[string][]string{"install": {"api/."}, "qa": {"api/."}}) {
		t.Errorf("missing = %v", got)
	}
}

func TestRun_noContentAndStable(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "api"), "TOKEN := abc123\n"+goMakefile+"deploy:\n\tcurl -H 'Authorization: abc123'\n")
	worker := filepath.Join(root, "worker")
	write(t, filepath.Join(worker, "mk", "go.mk"), "test:\n\tgo test ./...\nlint:\n\tgolangci-lint run\n")
	goCLI(t, worker, "include mk/go.mk\nlint:\n\techo own\n")
	units := map[string]hub.Unit{"make/go": {Versions: map[int]hub.Version{1: {Fingerprint: "sha256:other"}}}}
	before := snapshot(t, root)

	for _, format := range []string{"yaml", "json"} {
		res := run(t, status.Options{Root: root, Units: units})
		res.Report.Root = "/home/me/work"
		for name, in := range res.Report.ByInstance {
			in.Path = "/home/me/work/" + name
			res.Report.ByInstance[name] = in
		}
		var out bytes.Buffer
		if err := status.Write(&out, res.Report, format); err != nil {
			t.Fatal(err)
		}
		all := out.String() + strings.Join(res.Warnings, "\n")
		if strings.Contains(all, "abc123") {
			t.Errorf("%s output holds file content", format)
		}
		golden(t, "testdata/verbose."+format, out.Bytes())
	}
	if after := snapshot(t, root); !reflect.DeepEqual(before, after) {
		for p := range after {
			if before[p] != after[p] {
				t.Errorf("changed: %s", p)
			}
		}
		t.Error("status changed files under the root")
	}
	if err := status.Write(&bytes.Buffer{}, status.Report{}, "xml"); err == nil {
		t.Error("xml format: want an error")
	}
}

func golden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		write(t, path, string(got))
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs:\n%s", path, got)
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		out[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func hasWarning(warnings []string, parts ...string) bool {
	for _, w := range warnings {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(w, p)
		}
		if ok {
			return true
		}
	}
	return false
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sortStrings(out)
	return out
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func TestRun_versionStates(t *testing.T) {
	const mk, cover = "test:\n\tgo test ./...\n", "echo 85\n"
	fp := fingerprint.OfFiles(map[string][]byte{"go.mk": []byte(mk), "go/cover.sh": []byte(cover)})
	versions := func(fps ...string) map[string]hub.Unit {
		u := hub.Unit{Versions: map[int]hub.Version{}}
		for i, f := range fps {
			u.Versions[i+1] = hub.Version{Fingerprint: f}
		}
		return map[string]hub.Unit{"make/go": u}
	}
	tests := []struct {
		name   string
		synced string
		units  map[string]hub.Unit
		want   status.Version
	}{
		{"current", "2", versions("x", fp), status.Version{State: "current", Synced: 2, Latest: 2}},
		{"behind", "1", versions(fp, "x"), status.Version{State: "behind", Synced: 1, Latest: 2}},
		{"modified", "2", versions(fp, "x"), status.Version{State: "modified", Synced: 2, Latest: 2}},
		{"unsynced", "", versions("x"), status.Version{State: "unsynced", Latest: 1}},
		{"untracked", "", nil, status.Version{State: "untracked"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "api")
			write(t, filepath.Join(dir, "mk", "go.mk"), mk)
			write(t, filepath.Join(dir, "mk", "go", "cover.sh"), cover)
			goCLI(t, dir, "include mk/go.mk\n")
			if tt.synced != "" {
				write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\nsynced:\n  .:\n    make/go: { version: "+tt.synced+", path: mk/go.mk }\n")
			}
			c := component(t, run(t, status.Options{Root: root, Units: tt.units}), "api", ".")
			want := map[string]status.Unit{"go": {Key: "make/go", Fingerprint: fp, Version: tt.want}}
			if !reflect.DeepEqual(c.Units, want) {
				t.Errorf("units = %+v, want %+v", c.Units, want)
			}
		})
	}
}

func TestRun_deletedHelperFile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	write(t, filepath.Join(dir, "mk", "go.mk"), "test:\n\tgo test\n")
	write(t, filepath.Join(dir, "mk", "go", "cover.sh"), "echo\n")
	goCLI(t, dir, "include mk/go.mk\n")
	if err := os.Remove(filepath.Join(dir, "mk", "go", "cover.sh")); err != nil {
		t.Fatal(err)
	}
	res := run(t, status.Options{Root: root})
	want := fingerprint.OfFiles(map[string][]byte{"go.mk": []byte("test:\n\tgo test\n")})
	if got := component(t, res, "api", ".").Units["go"].Fingerprint; got != want {
		t.Errorf("fingerprint = %q, want the one without the helper file, %q", got, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
}

func TestRun_newAndMissing(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "a"), goMakefile)
	write(t, filepath.Join(root, "b", "Makefile"), "all:\n")
	commit(t, filepath.Join(root, "b"))
	known := map[string]hub.Instance{
		"a":       {Path: filepath.Join(root, "a")},
		"old":     {Path: filepath.Join(root, "old")},
		"outside": {Path: filepath.Join(t.TempDir(), "gone")},
	}
	res := run(t, status.Options{Root: root, Instances: known})
	if want := map[string]string{"b": filepath.Join(root, "b")}; !reflect.DeepEqual(res.Report.New, want) {
		t.Errorf("new = %v, want %v", res.Report.New, want)
	}
	if want := map[string]string{"old": filepath.Join(root, "old")}; !reflect.DeepEqual(res.Report.Missing, want) {
		t.Errorf("missing = %v, want %v", res.Report.Missing, want)
	}
	if _, ok := res.Report.ByInstance["b"]; ok {
		t.Error("b is in by_instance")
	}
	res = run(t, status.Options{Root: root, Instances: known, Cwd: filepath.Join(root, "a")})
	if len(res.Report.New) != 0 || len(res.Report.Missing) != 0 {
		t.Errorf("inside a: new %v, missing %v, want none", res.Report.New, res.Report.Missing)
	}
}

func TestSummarize(t *testing.T) {
	root := t.TempDir()
	goCLI(t, filepath.Join(root, "api"), goMakefile)
	worker := filepath.Join(root, "worker")
	write(t, filepath.Join(worker, "mk", "go.mk"), "test:\n\tgo test ./...\nlint:\n\tgolangci-lint run\n")
	goCLI(t, worker, "include mk/go.mk\nlint:\n\techo own\n")
	units := map[string]hub.Unit{"make/go": {Versions: map[int]hub.Version{1: {Fingerprint: "sha256:other"}}}}
	res := run(t, status.Options{Root: root, Units: units})
	s := status.Summarize(res.Report)

	api := s.ByInstance["api"]
	if c := api.Components["."]; !reflect.DeepEqual(c.Languages, []string{"go"}) || c.Function != "cli" || !reflect.DeepEqual(c.Strands, []string{"make"}) {
		t.Errorf("api component = %+v", c)
	}
	if want := []string{"docs .: missing documents developer-guide, readme, user-guide", "make .: missing unit go", "tooling .: missing unit dependabot"}; !reflect.DeepEqual(api.Issues, want) {
		t.Errorf("api issues = %q, want %q", api.Issues, want)
	}
	if want := []string{"docs .: missing documents developer-guide, readme, user-guide", "make .: unit go is unsynced (latest 1)", "make .: missing targets help, install, qa", "tooling .: missing unit dependabot"}; !reflect.DeepEqual(s.ByInstance["worker"].Issues, want) {
		t.Errorf("worker issues = %q, want %q", s.ByInstance["worker"].Issues, want)
	}
	if got := s.ByStrand["make"].Files["Makefile"]; !reflect.DeepEqual(got, []string{"api/.", "worker/."}) {
		t.Errorf("by_strand Makefile = %v", got)
	}
	if got := s.ByStrand["make"].Targets["lint"]; !reflect.DeepEqual(got, []string{"api/.", "worker/."}) {
		t.Errorf("by_strand lint = %v", got)
	}

	for _, format := range []string{"yaml", "json"} {
		s.Root = "/home/me/work"
		for name, in := range s.ByInstance {
			in.Path = "/home/me/work/" + name
			s.ByInstance[name] = in
		}
		var out bytes.Buffer
		if err := status.Write(&out, s, format); err != nil {
			t.Fatal(err)
		}
		if format == "yaml" && !strings.Contains(out.String(), "languages: [go]\n        function: cli\n        strands: [make]\n") {
			t.Errorf("languages and strands are not one line each:\n%s", out.String())
		}
		if strings.Contains(out.String(), "sha256") || strings.Contains(out.String(), "2026-11-28") {
			t.Errorf("%s summary holds fingerprints or dates:\n%s", format, out.String())
		}
		golden(t, "testdata/summary."+format, out.Bytes())
	}
}

func TestSummarize_behindAndModified(t *testing.T) {
	rep := status.Report{ByInstance: map[string]status.Instance{"a": {
		Components: map[string]status.ComponentInfo{"ui": {Languages: []string{"typescript"}, Function: "spa"}},
		Strands: map[string]*status.InstanceStrand{"make": {Components: map[string]status.Component{
			"ui": {Units: map[string]status.Unit{
				"common":     {Version: status.Version{State: status.StateBehind, Synced: 3, Latest: 4}},
				"go":         {Version: status.Version{State: status.StateModified, Synced: 1, Latest: 2}},
				"typescript": {Version: status.Version{State: status.StateModified, Synced: 2, Latest: 2}},
				"x":          {Version: status.Version{State: status.StateCurrent, Synced: 1, Latest: 1}},
			}},
		}}},
	}}}
	want := []string{"make ui: unit common is behind (synced 3, latest 4)", "make ui: unit go is modified (synced 1, latest 2)", "make ui: unit typescript is modified (synced 2, latest 2)"}
	if got := status.Summarize(rep).ByInstance["a"].Issues; !reflect.DeepEqual(got, want) {
		t.Errorf("issues = %q, want %q", got, want)
	}
}

// parts makes the known instance name, with the given files.
func parts(t *testing.T, root, name string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if files[".fripouille.yml"] == "" {
		write(t, filepath.Join(dir, ".fripouille.yml"), "components: {}\n")
	}
	for file, content := range files {
		write(t, filepath.Join(dir, filepath.FromSlash(file)), content)
	}
	commit(t, dir)
}

func TestRun_includeFromAFolderAbove(t *testing.T) {
	const others = "lint:\n\techo\ntest:\n\techo\nqa: lint\n"
	root := t.TempDir()
	parts(t, root, "a", map[string]string{
		"Makefile":              "include mk/common.mk\n" + others,
		"mk/common.mk":          "help:\n\techo shared\nhooks:\n\techo\n",
		"mk/other.mk":           "deploy:\n\techo\n",
		"server/pyproject.toml": "",
		"server/Makefile":       "include ../mk/common.mk ../mk/other.mk\nhooks: lint\n" + others,
		"own/pyproject.toml":    "",
		"own/Makefile":          "include ../mk/common.mk\nhelp:\n\techo own\n" + others,
		"none/pyproject.toml":   "",
		"none/Makefile":         others,
	})
	res := run(t, status.Options{Root: root})
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}

	server := component(t, res, "a", "server")
	help := server.Targets["help"]
	if help.File != "../mk/common.mk" || help.Kind != "shared" || help.Fingerprint != component(t, res, "a", ".").Targets["help"].Fingerprint {
		t.Errorf("server: help = %+v, want the shared one from ../mk/common.mk", help)
	}
	if got := server.Targets["hooks"]; got.File != "../mk/common.mk" {
		t.Errorf("server: hooks = %+v, want the shared one, with an addition", got)
	}
	if _, ok := server.Targets["deploy"]; ok {
		t.Error("server has a target of ../mk/other.mk, which is not a shared include")
	}
	if len(server.Missing) != 0 || len(server.Overrides) != 0 {
		t.Errorf("server: missing = %v, overrides = %v, want none", server.Missing, server.Overrides)
	}
	if got := keys(server.Files); !reflect.DeepEqual(got, []string{"Makefile"}) || len(server.Units) != 0 {
		t.Errorf("server: files = %v, units = %v, want its Makefile only", got, server.Units)
	}
	for _, v := range res.Report.ByStrand["make"].Groups["python/unknown"].Targets["help"] {
		if v.LastCommit == "" {
			t.Errorf("help variant %+v has no commit date", v)
		}
	}

	own := component(t, res, "a", "own")
	if own.Targets["help"].File != "Makefile" || !reflect.DeepEqual(own.Overrides, map[string]string{"help": "common"}) {
		t.Errorf("own: help = %+v, overrides = %v, want its own, over common", own.Targets["help"], own.Overrides)
	}
	if got := component(t, res, "a", "none").Missing; !reflect.DeepEqual(got, []string{"help"}) {
		t.Errorf("none: missing = %v, want [help]: it does not include the file", got)
	}
}

func TestRun_requiredTargetNotNeeded(t *testing.T) {
	root := t.TempDir()
	parts(t, root, "blog", map[string]string{
		".fripouille.yml":      "components: {}\nnot_needed:\n  .: [make/test]\n",
		"Makefile":             "help:\n\techo\nqa:\n\techo\n",
		"tools/pyproject.toml": "",
		"tools/Makefile":       "help:\n\techo\nqa:\n\techo\nlint:\n\techo\n",
	})
	res := run(t, status.Options{Root: root})
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", res.Warnings)
	}
	if want, got := []string{"docs .: missing documents developer-guide, readme, user-guide", "make .: missing target lint", "make tools: missing target test"}, status.Summarize(res.Report).ByInstance["blog"].Issues; !reflect.DeepEqual(got, want) {
		t.Errorf("issues = %q, want %q", got, want)
	}
	if got := res.Report.ByInstance["blog"].Strands["make"].NotNeeded; !reflect.DeepEqual(got, map[string][]string{".": {"test"}}) {
		t.Errorf("not needed = %v, want test for .", got)
	}
	for key, g := range res.Report.ByStrand["make"].Groups {
		for _, in := range g.Missing["test"] {
			if in == "blog/." {
				t.Errorf("group %s lists blog/. as missing test", key)
			}
		}
	}
}

func TestRun_requiredTargetNotNeededButThere(t *testing.T) {
	root := t.TempDir()
	parts(t, root, "api", map[string]string{
		".fripouille.yml": "components: {}\nnot_needed:\n  .: [make/test]\n",
		"Makefile":        goMakefile,
	})
	res := run(t, status.Options{Root: root})
	if len(res.Warnings) != 1 || !hasWarning(res.Warnings, "api/.", "make/test is declared as not needed but is there") {
		t.Errorf("warnings = %q, want one about make/test", res.Warnings)
	}
	if got := component(t, res, "api", ".").Targets["test"].Kind; got != "required" {
		t.Errorf("test kind = %q, want required", got)
	}
	if got := res.Report.ByInstance["api"].Strands["make"].NotNeeded; len(got) != 0 {
		t.Errorf("not needed = %v, want none", got)
	}
}
