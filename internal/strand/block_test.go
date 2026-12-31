package strand_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/strand"
)

const (
	gitignoreFile = ".gitignore"
	preCommitFile = ".pre-commit-config.yaml"
	ignoreBegin   = "# frip:begin tooling/gitignore\n"
	ignoreEnd     = "# frip:end tooling/gitignore\n"
	hooksBegin    = "# frip:begin tooling/pre-commit\n"
	hooksEnd      = "# frip:end tooling/pre-commit\n"
	hooks         = "- repo: https://example.com/hooks\n  hooks:\n    - id: check-yaml\n"
)

func blockUnit(t *testing.T, file string) strand.Unit {
	t.Helper()
	units := toolingUnits(t).Units([]string{file}, known)
	if len(units) != 1 || units[0].Block == "" {
		t.Fatalf("Units(%s) = %+v, want a block", file, units)
	}
	return units[0]
}

func block(t *testing.T, name string) strand.Block {
	t.Helper()
	for _, b := range strand.Blocks(byName(t, "tooling")) {
		if b.Name == name {
			return b
		}
	}
	t.Fatalf("no block %s", name)
	return strand.Block{}
}

// @openspec strand-tooling#edit-inside-the-block
func TestBlock_of(t *testing.T) {
	for name, tt := range map[string]struct{ file, content, want, err string }{
		"alone":            {gitignoreFile, ignoreBegin + ".env\n" + ignoreEnd, ".env\n", ""},
		"own lines":        {gitignoreFile, "a\n" + ignoreBegin + ".env\n\n*.pyc\n" + ignoreEnd + "output/\n", ".env\n\n*.pyc\n", ""},
		"empty":            {gitignoreFile, ignoreBegin + ignoreEnd, "", ""},
		"CRLF":             {gitignoreFile, strings.ReplaceAll(ignoreBegin+".env\n"+ignoreEnd, "\n", "\r\n"), ".env\n", ""},
		"no last line end": {gitignoreFile, ignoreBegin + ".env\n" + strings.TrimSpace(ignoreEnd), ".env\n", ""},
		"indented":         {preCommitFile, "repos:\n  " + hooksBegin + "  - repo: a\n\n    rev: b\n  " + hooksEnd, "- repo: a\n\n  rev: b\n", ""},
		"marker in a line": {gitignoreFile, "x " + ignoreBegin + ".env\n" + ignoreEnd, "", "line 3 has no # frip:begin tooling/gitignore"},
		"another unit's":   {gitignoreFile, hooksBegin + "x\n" + hooksEnd, "", "no block"},
		"no block":         {gitignoreFile, ".env\n", "", "no block"},
		"no end":           {gitignoreFile, "a\n" + ignoreBegin + ".env\n", "", "line 2 has no # frip:end tooling/gitignore"},
		"end before begin": {gitignoreFile, ignoreEnd + ignoreBegin + ".env\n", "", "has no # frip:"},
		"two blocks":       {gitignoreFile, ignoreBegin + ignoreEnd + ignoreBegin + ignoreEnd, "", "more than one block, at lines 1 and 3"},
		"begin in begin":   {gitignoreFile, ignoreBegin + ignoreBegin + ignoreEnd, "", "more than one block, at lines 1 and 2"},
		"two ends":         {gitignoreFile, ignoreBegin + ignoreEnd + ignoreEnd, "", "line 3 has no # frip:begin tooling/gitignore"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := blockUnit(t, tt.file).Of([]byte(tt.content))
			if tt.err == "" && (err != nil || string(got) != tt.want) {
				t.Errorf("Of() = %q, %v, want %q", got, err, tt.want)
			}
			if tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("Of() = %q, %v, want an error with %q", got, err, tt.err)
			}
		})
	}
	ruff := toolingUnits(t).Units([]string{"ruff.shared.toml"}, known)[0]
	if got, err := ruff.Of([]byte("x")); err != nil || string(got) != "x" {
		t.Errorf("Of() for a whole file = %q, %v", got, err)
	}
	if got := ruff.In([]byte("x"), []byte("y")); string(got) != "y" {
		t.Errorf("In() for a whole file = %q", got)
	}
}

func TestBlock_in(t *testing.T) {
	ignore, pre := blockUnit(t, gitignoreFile), blockUnit(t, preCommitFile)
	for name, tt := range map[string]struct {
		unit                strand.Unit
		content, part, want string
	}{
		"own lines":    {ignore, "a \n\n" + ignoreBegin + ".env\n" + ignoreEnd + "output/", "b\nc\n", "a \n\n" + ignoreBegin + "b\nc\n" + ignoreEnd + "output/"},
		"CRLF":         {ignore, "a\r\n# frip:begin tooling/gitignore\r\n.env\r\n# frip:end tooling/gitignore\r\nb\n", "c\n", "a\r\n# frip:begin tooling/gitignore\r\nc\r\n# frip:end tooling/gitignore\r\nb\n"},
		"indented":     {pre, "repos:\n    " + hooksBegin + "    - repo: a\n    " + hooksEnd, "- repo: b\n\n  rev: c\n", "repos:\n    " + hooksBegin + "    - repo: b\n\n      rev: c\n    " + hooksEnd},
		"was empty":    {pre, "repos:\n  " + hooksBegin + "  " + hooksEnd, "- repo: b\n", "repos:\n  " + hooksBegin + "  - repo: b\n  " + hooksEnd},
		"becomes none": {ignore, ignoreBegin + ".env\n" + ignoreEnd, "", ignoreBegin + ignoreEnd},
	} {
		t.Run(name, func(t *testing.T) {
			got := tt.unit.In([]byte(tt.content), []byte(tt.part))
			if string(got) != tt.want {
				t.Errorf("In() = %q, want %q", got, tt.want)
			}
			if back, err := tt.unit.Of(got); err != nil || string(back) != tt.part {
				t.Errorf("Of(In()) = %q, %v, want %q", back, err, tt.part)
			}
		})
	}
	if got := ignore.Line([]byte("a\nb\n" + ignoreBegin + ".env\n" + ignoreEnd)); got != 3 {
		t.Errorf("Line() = %d, want the 3 lines above the block's first", got)
	}
}

func TestBlock_put(t *testing.T) {
	for name, tt := range map[string]struct{ unit, content, text, want string }{
		"gitignore, own lines":  {"gitignore", "output/", ".env\n", ignoreBegin + ".env\n" + ignoreEnd + "\noutput/"},
		"gitignore, new":        {"gitignore", "", ".env\n", ignoreBegin + ".env\n" + ignoreEnd},
		"gitignore, CRLF":       {"gitignore", "a\r\n", ".env\n", strings.ReplaceAll(ignoreBegin+".env\n"+ignoreEnd+"\na\n", "\n", "\r\n")},
		"pre-commit, new":       {"pre-commit", "", hooks, "repos:\n  " + hooksBegin + "  - repo: https://example.com/hooks\n    hooks:\n      - id: check-yaml\n  " + hooksEnd},
		"pre-commit, own hooks": {"pre-commit", "fail_fast: true\nrepos:  # ours\n\n    # local\n    - repo: local\n", "- repo: a\n", "fail_fast: true\nrepos:  # ours\n    " + hooksBegin + "    - repo: a\n    " + hooksEnd + "\n    # local\n    - repo: local\n"},
		"pre-commit, margin":    {"pre-commit", "repos:\n- repo: local\n  hooks: []\n", "- repo: a\n", "repos:\n" + hooksBegin + "- repo: a\n" + hooksEnd + "- repo: local\n  hooks: []\n"},
		"pre-commit, no items":  {"pre-commit", "repos:", "- repo: a\n", "repos:\n  " + hooksBegin + "  - repo: a\n  " + hooksEnd},
		"pre-commit, key below": {"pre-commit", "repos:\nci:\n    - x\n", "- repo: a\n", "repos:\n  " + hooksBegin + "  - repo: a\n  " + hooksEnd + "ci:\n    - x\n"},
	} {
		t.Run(name, func(t *testing.T) {
			b := block(t, tt.unit)
			got, ok := b.Put(tt.content, tt.text)
			if !ok || got != tt.want {
				t.Fatalf("Put() = %q, %v, want %q", got, ok, tt.want)
			}
			if part, err := blockUnit(t, b.File).Of([]byte(got)); err != nil || string(part) != tt.text {
				t.Errorf("Of() = %q, %v, want %q", part, err, tt.text)
			}
		})
	}
	for _, content := range []string{"repos: []\n", "  repos:\n", "fail_fast: true\n"} {
		if got, ok := block(t, "pre-commit").Put(content, hooks); ok {
			t.Errorf("Put(%q) = %q, want no place", content, got)
		}
	}
}

// Git reads the last line that matches, so the repository's own come below.
func TestBlock_ownExceptionWins(t *testing.T) {
	dir := t.TempDir()
	content, _ := block(t, "gitignore").Put("!.env\n", ".env\n.venv/\n")
	if err := os.WriteFile(filepath.Join(dir, gitignoreFile), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for file, ignored := range map[string]bool{".env": false, ".venv/x": true} {
		err := exec.CommandContext(t.Context(), "git", "-C", dir, "check-ignore", "-q", "--no-index", file).Run() //nolint:gosec // fixed names
		if (err == nil) != ignored {
			t.Errorf("%s ignored: %v, want %v", file, err == nil, ignored)
		}
	}
}

func TestBlock_repeats(t *testing.T) {
	ignore, _ := block(t, "gitignore").Put("# ours\n.env\n/node_modules\noutput/\n.env\n", "# ours\n.env\nnode_modules/\n*.pyc\n")
	if got := block(t, "gitignore").Repeats(ignore); !slices.Equal(got, []string{".env", "/node_modules"}) {
		t.Errorf("gitignore repeats %v", got)
	}
	pre, _ := block(t, "pre-commit").Put("repos:\n  - repo: a\n    hooks:\n      - id: check-yaml # ours\n      - {id: x}\n      - id: ruff\n", hooks)
	if got := block(t, "pre-commit").Repeats(pre); !slices.Equal(got, []string{"check-yaml"}) {
		t.Errorf("pre-commit repeats %v", got)
	}
}

func TestBlock_heldAndBroken(t *testing.T) {
	s := byName(t, "tooling")
	content := map[string]string{gitignoreFile: "a\n", preCommitFile: hooksBegin}
	read := func(f string) string { return content[f] }
	files := []string{gitignoreFile, preCommitFile, "ruff.shared.toml"}
	if got := strand.Held(s, ".", files, read); !slices.Equal(got, []string{preCommitFile, "ruff.shared.toml"}) {
		t.Errorf("Held() = %v, want the broken block, and no file without one", got)
	}
	content[gitignoreFile] = ignoreBegin + ignoreEnd
	if got := strand.Held(s, ".", files, read); !slices.Equal(got, files) {
		t.Errorf("Held() = %v", got)
	}
	if got := strand.Held(s, "server", files, read); !slices.Equal(got, []string{"ruff.shared.toml"}) {
		t.Errorf("Held() in a component = %v", got)
	}
	if got := strand.Broken(s, files, read); !reflect.DeepEqual(got, map[string]string{preCommitFile: "# frip:begin tooling/pre-commit at line 1 has no # frip:end tooling/pre-commit"}) {
		t.Errorf("Broken() = %v", got)
	}
	if got := strand.Held(byName(t, "make"), "server", files, read); !slices.Equal(got, files) {
		t.Errorf("Held() for a strand without blocks = %v", got)
	}
}

func TestTooling_repositoryUnits(t *testing.T) {
	s := byName(t, "tooling")
	for path, want := range map[string]bool{gitignoreFile: true, preCommitFile: true, dependabotYml: true, ".github/dependabot.yaml": true, "infra/.gitignore": false, "server/" + preCommitFile: false} {
		if got := s.Includes(path); got != want {
			t.Errorf("Includes(%q) = %v, want %v", path, got, want)
		}
	}
	places := map[string]strand.Place{".": {}, "server": {Languages: []string{"python"}}}
	got := strand.Missing(s, places, known, func(string) bool { return true })
	if want := (map[string][]string{".": {"dependabot", "gitignore", "pre-commit"}, "server": {"ruff"}}); !reflect.DeepEqual(got, want) {
		t.Errorf("Missing() = %v, want %v", got, want)
	}
	for name, want := range map[string]bool{"gitignore": true, "ruff": false} {
		if got := strand.OfRepository(s, name); got != want {
			t.Errorf("OfRepository(%s) = %v, want %v", name, got, want)
		}
	}
	if !strand.OfRepository(byName(t, "github"), "settings") || strand.OfRepository(byName(t, "make"), "go") {
		t.Error("want every unit of github, and none of make")
	}
}
