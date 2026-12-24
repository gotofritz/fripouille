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
	"github.com/gotofritz/fripouille/internal/strand"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestMain(m *testing.M) {
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_COUNT": "0"} {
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
	if got := run(t, status.Options{Root: root}).Report.Strands; !reflect.DeepEqual(got, []string{"make"}) {
		t.Errorf("no selection: strands = %v, want every strand", got)
	}
	sel := []strand.Strand{strand.All()[0]}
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

func TestRun_targets(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	write(t, filepath.Join(dir, "mk", "go.mk"), "test:\n\tgo test ./...\nlint:\n\tgolangci-lint run\n")
	goCLI(t, dir, "include mk/go.mk\n\nhelp:\n\t@echo help\n\ntest:\n\techo shadow\n\nseed-db:\n\tgo run ./seed\n")

	res := run(t, status.Options{Root: root})
	c := res.Report.ByInstance["api"].Strands["make"].Components["."]
	want := map[string]status.Target{}
	for name, tg := range c.Targets {
		want[name] = status.Target{File: tg.File, Kind: tg.Kind}
	}
	if !reflect.DeepEqual(want, map[string]status.Target{
		"help":    {File: "Makefile", Kind: "required"},
		"test":    {File: "Makefile", Kind: "required"},
		"lint":    {File: "mk/go.mk", Kind: "required"},
		"seed-db": {File: "Makefile", Kind: "local"},
	}) {
		t.Errorf("targets = %+v", want)
	}
	if !reflect.DeepEqual(c.Missing, []string{"install", "qa"}) {
		t.Errorf("missing = %v, want [install qa]", c.Missing)
	}
	if !hasWarning(res.Warnings, "test", "Makefile", "mk/go.mk") {
		t.Errorf("no warning for test defined twice: %q", res.Warnings)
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
	goCLI(t, filepath.Join(root, "worker"), goMakefile)
	before := snapshot(t, root)

	for _, format := range []string{"yaml", "json"} {
		res := run(t, status.Options{Root: root})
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
		golden(t, "testdata/status."+format, out.Bytes())
	}
	if after := snapshot(t, root); !reflect.DeepEqual(before, after) {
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
	root := t.TempDir()
	mf := "help:\n\t@echo help\n\nlint:\n\tgolangci-lint run\n\ntest:\n\tgo test ./...\n\nqa: lint test\n\ninstall:\n\tgo install .\n\nseed-db:\n\tgo run ./seed\n"
	dir := filepath.Join(root, "api")
	goCLI(t, dir, mf)
	syncedYAML := "components: {}\nsynced:\n  .:\n" +
		"    make/go/cli/test: { version: 3, path: Makefile }\n" +
		"    make/go/cli/lint: { version: 4, path: Makefile }\n" +
		"    make/go/cli/help: { version: 2, path: Makefile }\n"
	write(t, filepath.Join(dir, ".fripouille.yml"), syncedYAML)

	items := map[string]string{}
	for _, it := range strand.All()[0].(strand.Itemizer).Items(mf) {
		items[it.Name] = fingerprint.Of(it.Text)
	}
	v := func(fp string) hub.Version { return hub.Version{Fingerprint: fp} }
	units := map[string]hub.Unit{
		// test: synced to 3, unchanged since, latest 4 -> behind
		"make/go/cli/test": {Versions: map[int]hub.Version{3: v(items["test"]), 4: v("sha256:other")}},
		// lint: synced to 4, changed since -> modified
		"make/go/cli/lint": {Versions: map[int]hub.Version{4: v("sha256:older")}},
		// help: synced to the latest, unchanged -> current
		"make/go/cli/help": {Versions: map[int]hub.Version{1: v("x"), 2: v(items["help"])}},
		// qa: versions, no synced entry -> unsynced
		"make/go/cli/qa": {Versions: map[int]hub.Version{1: v("x")}},
	}
	res := run(t, status.Options{Root: root, Units: units})
	targets := res.Report.ByInstance["api"].Strands["make"].Components["."].Targets
	want := map[string]*status.Version{
		"test":    {State: "behind", Synced: 3, Latest: 4},
		"lint":    {State: "modified", Synced: 4, Latest: 4},
		"help":    {State: "current", Synced: 2, Latest: 2},
		"qa":      {State: "unsynced", Latest: 1},
		"install": {State: "untracked"},
	}
	for name, w := range want {
		got := targets[name]
		if got.Unit != "make/go/cli/"+name || !reflect.DeepEqual(got.Version, w) {
			t.Errorf("%s: unit %q, version %+v; want %+v", name, got.Unit, got.Version, w)
		}
	}
	if got := targets["seed-db"]; got.Unit != "" || got.Version != nil {
		t.Errorf("local target seed-db has unit %q, version %+v", got.Unit, got.Version)
	}
}
