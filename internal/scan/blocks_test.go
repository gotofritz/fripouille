package scan_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/strand"
)

func TestRework(t *testing.T) {
	const (
		file  = ".github/dependabot.yml"
		begin = "  # frip:begin tooling/dependabot\n"
		end   = "  # frip:end tooling/dependabot\n"
		own   = "  - package-ecosystem: npm\n    directory: /ui\n"
	)
	wrong := "# mine\nupdates:\n" + begin + "  - x\n" + end + own
	run := func(text string, err error) ([]scan.Reworked, bool, error) {
		asked := false
		read := func(f string) string { return map[string]string{file: text, "go.mod": "module x\n"}[f] }
		out, got := scan.Rework(read, func() (strand.Repository, error) {
			asked = true
			return strand.Repository{
				Files: []string{file, "go.mod"}, Components: []string{"."}, Read: read,
				Received: func(string) bool { return false }, Started: func(string) bool { return false },
			}, err
		})
		return out, asked, got
	}

	out, _, err := run(wrong, nil)
	if err != nil || len(out) != 1 || out[0].Key != "tooling/dependabot" || out[0].File != file || out[0].Err != nil {
		t.Fatalf("Rework = %+v, %v", out, err)
	}
	right := string(out[0].Content)
	if !strings.HasPrefix(right, "# mine\nupdates:\n"+begin+"  - package-ecosystem: gomod\n") || !strings.HasSuffix(right, end+own) {
		t.Errorf("content = %s", right)
	}
	if out, _, err := run(right, nil); err != nil || len(out) != 0 {
		t.Errorf("again: %+v, %v", out, err)
	}
	for _, text := range []string{"", "updates:\n" + own} {
		if out, asked, err := run(text, nil); err != nil || len(out) != 0 || asked {
			t.Errorf("without a block: %+v, asked %v, %v", out, asked, err)
		}
	}
	if out, _, err := run("updates:\n"+begin, nil); err != nil || len(out) != 1 || out[0].Err == nil || out[0].Content != nil {
		t.Errorf("broken: %+v, %v", out, err)
	}
	failed := errors.New("no commit")
	if _, _, err := run(wrong, failed); !errors.Is(err, failed) {
		t.Errorf("err = %v", err)
	}
}
