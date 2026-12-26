package cli

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestTerminalChoose(t *testing.T) {
	rows := []row{
		{name: "me/a", text: "adds x", markable: true},
		{name: "me/blog", text: "adds x", markable: true},
		{name: "me/c", text: "adds a first y"},
	}
	for in, want := range map[string][]mark{
		"\n":                {ticked, ticked, ticked},
		"2\n\n":             {ticked, unticked, ticked},
		"2\n2\n\n":          {ticked, ticked, ticked},
		"1, 2\n\n":          {unticked, unticked, ticked},
		"none\n3\n\n":       {unticked, unticked, ticked},
		"None 3\n\n":        {unticked, unticked, ticked},
		"none\nall\n\n":     {ticked, ticked, ticked},
		"-2\n\n":            {ticked, notNeeded, ticked},
		"-2\n-2\n\n":        {ticked, unticked, ticked},
		"-2\n2\n\n":         {ticked, ticked, ticked},
		"none\n":            {unticked, unticked, unticked},
		"":                  {unticked, unticked, unticked}, // the end of input
		"99\nblgo\n0\n\n":   {ticked, ticked, ticked},
		"1 99\n-3\n--1\n\n": {ticked, ticked, ticked},
	} {
		got, err := newTerminalSetupAsker(strings.NewReader(in), io.Discard).Choose(rows, []string{"        me/d  nothing to add"})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Choose(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}

func TestTerminalChoose_shows(t *testing.T) {
	rows := []row{{name: "me/a", text: "adds x", markable: true}, {name: "me/blog", text: "adds y"}}
	var out bytes.Buffer
	if _, err := newTerminalSetupAsker(strings.NewReader("1\n-1\n-2\n99\n\n"), &out).Choose(rows, []string{"me/d: nothing to add"}); err != nil {
		t.Fatal(err)
	}
	wantLines(t, out.String(),
		"  [x]  1  me/a     adds x\n  [x]  2  me/blog  adds y\n", "me/d: nothing to add\n",
		"  [ ]  1  me/a     adds x\n", "  [-]  1  me/a     adds x: recorded as not needed instead\n",
		"(run with --all to skip this step)", "me/blog would get no unit", `"99"`, "1 to 2")
	if n := strings.Count(out.String(), "[x]  2"); n != 3 {
		t.Errorf("the list is shown %d times, want 3: at first and after each change", n)
	}
	if n := strings.Count(out.String(), "me/d"); n != 1 {
		t.Errorf("the others are shown %d times", n)
	}
}
