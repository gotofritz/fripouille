package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	codeSpan    = regexp.MustCompile("`([^`]+)`")
	fripCommand = regexp.MustCompile(`(?:^|&& )frip ([a-z].*)`)
)

// fripCommands are the arguments of each frip command that a Markdown text
// shows as code.
func fripCommands(text string) []string {
	var out []string
	fenced := false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		var code []string
		if fenced && !strings.Contains(line, "`") {
			code = append(code, line)
		}
		for _, m := range codeSpan.FindAllStringSubmatch(line, -1) {
			code = append(code, m[1])
		}
		for _, c := range code {
			if m := fripCommand.FindStringSubmatch(c); m != nil {
				out = append(out, m[1])
			}
		}
	}
	return out
}

// unknownTo says what frip does not have of a command, "" when it has it all.
func unknownTo(command string) string {
	args := strings.Fields(command)
	cmd, _, err := New().Find(args)
	if err != nil || !cmd.HasParent() {
		return args[0]
	}
	for _, a := range args {
		name, isFlag := strings.CutPrefix(a, "--")
		if isFlag && cmd.Flags().Lookup(name) == nil {
			return a
		}
	}
	return ""
}

// The agents of every repository read these texts, and most of them have no
// frip to try a command with.
func TestSharedTexts_nameCommandsThatExist(t *testing.T) {
	found := 0
	for _, dir := range []string{"rules", "skills"} {
		err := filepath.WalkDir(filepath.Join("..", "..", ".agents", dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
				return err
			}
			text, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, command := range fripCommands(string(text)) {
				found++
				if missing := unknownTo(command); missing != "" {
					t.Errorf("%s: frip has no %s, in `frip %s`", path, missing, command)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found == 0 {
		t.Error("found no command: has the way they are written changed?")
	}
}

func TestSharedTexts_findsWhatIsGone(t *testing.T) {
	const text = "frip copies files. Run `git pull && frip setup make --pr`, or:\n\n```bash\nfrip update agents --all-of-it\nfrip update --pr\n```\n"
	var got []string
	for _, c := range fripCommands(text) {
		got = append(got, unknownTo(c))
	}
	if strings.Join(got, ",") != "setup,--all-of-it," {
		t.Errorf("unknown = %q", got)
	}
}
