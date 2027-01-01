package add

import (
	"fmt"
	"strings"
)

// InWords lists units by component: "a and b, and c in server".
func InWords(units []Item) string {
	var parts []string
	for i := 0; i < len(units); {
		comp := units[i].Component
		var names []string
		for ; i < len(units) && units[i].Component == comp; i++ {
			names = append(names, Item{Component: ".", Key: units[i].Key, Version: units[i].Version}.String())
		}
		parts = append(parts, And(names)+in(comp))
	}
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	last := len(parts) - 1
	return strings.Join(parts[:last], ", ") + ", and " + parts[last]
}

// And joins names as in "a, b and c".
func And(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// Lines says what p does, one thing on each line.
func (p Plan) Lines() []string {
	var out []string
	for _, u := range p.Units {
		out = append(out, "adds "+u.String())
	}
	if len(p.First) > 0 {
		out = append(out, "adds a first "+And(p.First)+", for you to change")
	}
	if len(p.Blocks) > 0 {
		out = append(out, "puts a block in "+And(p.Blocks)+", and changes no other line")
	}
	return append(out, p.changes()...)
}

// changes says what happens to files that are there.
func (p Plan) changes() []string {
	var out []string
	if len(p.Replaced) > 0 {
		out = append(out, "replaces "+And(p.Replaced))
	}
	if len(p.Removed) > 0 {
		out = append(out, "removes "+And(p.Removed))
	}
	return out
}

// LeaveOpen is why a pull request with p may not merge by itself, "" when it
// may: anything but shared files is for the user to look at.
func (p Plan) LeaveOpen() string {
	var why []string
	if len(p.Leave) > 0 {
		why = append(why, "its description says what is left for you to add")
	}
	if len(p.First) > 0 {
		why = append(why, "look at the first "+And(p.First))
	}
	if len(p.Blocks) > 0 {
		why = append(why, "it puts a block in "+And(p.Blocks)+", so take out what that repeats")
	}
	for _, c := range p.changes() {
		why = append(why, "it "+c)
	}
	return strings.Join(why, "; ")
}

// Left is the part of a pull request's description with what the user has to
// do on its branch.
func (p Plan) Left() string {
	if len(p.Leave) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nThis is left for you, on this branch, before you merge.\n")
	for _, m := range p.Leave {
		fmt.Fprintf(&b, "\n%s\n\n~~~~\n%s\n~~~~\n", m.Title, strings.TrimRight(m.Text, "\n"))
	}
	return b.String()
}
