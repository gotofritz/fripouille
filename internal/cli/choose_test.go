package cli

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestTerminalTick(t *testing.T) {
	groups := []group{{name: "a", rows: make([]row, 2)}, {name: "idle"}, {name: "Blog", rows: make([]row, 1)}}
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
		"a\n\n":           {false, false, true},
		"a\na\n\n":        {true, true, true},
		"1\na\n\n":        {false, false, true},
		"blog\n\n":        {true, true, false},
		"none\n":          nil, // the end of input
		"":                nil,
	} {
		got, err := newTerminalConfirmer(strings.NewReader(in), io.Discard).Tick(groups, []bool{true, true, true}, "", "")
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Tick(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}

// @openspec update#not-in-the-list
func TestTerminalTick_shows(t *testing.T) {
	groups := []group{
		{name: "a", text: "updates make/go 1 -> 2", rows: []row{{name: "x", ticked: "adds x"}, {name: "longer", ticked: "adds y"}}},
		{name: "idle", text: "nothing to do"},
		{name: "b", rows: []row{{name: "z", unticked: "recorded"}}},
	}
	var out bytes.Buffer
	if _, err := newTerminalConfirmer(strings.NewReader("3\n99\n\n"), &out).Tick(groups, []bool{true, false, true}, "first\n", "last: "); err != nil {
		t.Fatal(err)
	}
	wantLines(t, out.String(),
		"first\na: updates make/go 1 -> 2\n  [x]  1  x       adds x\n  [ ]  2  longer\nidle: nothing to do\nb:\n  [x]  3  z\n",
		"last: a: updates make/go 1 -> 2\n  [x]  1  x       adds x\n  [ ]  2  longer\nb:\n  [ ]  3  z       recorded\n",
		`"99" is not in the list: enter numbers from 1 to 3, the name of a repository, all or none`)
	if n := strings.Count(out.String(), "]  3"); n != 2 {
		t.Errorf("the list is shown %d times, want 2: at first and after the change", n)
	}
	if n := strings.Count(out.String(), "idle"); n != 1 {
		t.Errorf("the one without rows is shown %d times", n)
	}
}
