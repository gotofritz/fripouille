package cli

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestTerminalChoose(t *testing.T) {
	rows := []row{{name: "me/a"}, {name: "me/blog"}, {name: "me/c"}}
	for in, want := range map[string][]bool{
		"\n":              {true, true, true},
		"2\n\n":           {true, false, true},
		"2\n2\n\n":        {true, true, true},
		"1, 2\n\n":        {false, false, true},
		"none\n3\n\n":     {false, false, true},
		"None 3\n\n":      {false, false, true},
		"none\nall\n\n":   {true, true, true},
		"none\n\n":        {false, false, false},
		"99\nblgo\n0\n\n": {true, true, true},
		"1 99\n-3\n\n":    {true, true, true},
		"none\n":          nil, // the end of input
		"":                nil,
	} {
		got, err := newTerminalSetupAsker(strings.NewReader(in), io.Discard).Choose(rows, nil)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Choose(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}

func TestTerminalChoose_shows(t *testing.T) {
	rows := []row{{name: "me/a", ticked: "adds x", unticked: "records x as not needed"}, {name: "me/blog", ticked: "adds y", unticked: "left alone"}}
	var out bytes.Buffer
	if _, err := newTerminalSetupAsker(strings.NewReader("1\n2\n99\n\n"), &out).Choose(rows, []string{"me/d: nothing to add"}); err != nil {
		t.Fatal(err)
	}
	wantLines(t, out.String(),
		"  [x]  1  me/a     adds x\n  [x]  2  me/blog  adds y\n", "me/d: nothing to add\n",
		"  [ ]  1  me/a     records x as not needed\n  [x]  2", "  [ ]  2  me/blog  left alone\n",
		"(run with --all to skip this step)", `"99"`, "1 to 2")
	if n := strings.Count(out.String(), "]  2"); n != 3 {
		t.Errorf("the list is shown %d times, want 3: at first and after each change", n)
	}
	if n := strings.Count(out.String(), "me/d"); n != 1 {
		t.Errorf("the others are shown %d times", n)
	}
}
