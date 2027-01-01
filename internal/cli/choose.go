package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// row is a unit the user can tick, and what happens to it either way.
type row struct {
	name, ticked, unticked string
}

// group is a repository with its rows. text says what else happens to it. A
// group without a name has no heading.
type group struct {
	name, text string
	rows       []row
}

// Tick shows groups with a numbered checkbox for each row, ticked as in ticks,
// between the lines first and last. It returns which rows are ticked when the
// user goes on, and nil when the input ends before.
func (c *terminalConfirmer) Tick(groups []group, ticks []bool, first, last string) ([]bool, error) {
	message := first + list(groups, ticks)
	groups = slices.DeleteFunc(slices.Clone(groups), func(g group) bool { return len(g.rows) == 0 })
	help, names := "Numbers tick or untick", ""
	if groups[0].name != "" {
		help += ", the name of a repository all of its rows"
		names = ", the name of a repository"
	}
	for {
		if _, err := fmt.Fprint(c.out, message+help+", and all and none every one.\n"+last); err != nil {
			return nil, err
		}
		if !c.in.Scan() {
			return nil, c.in.Err()
		}
		words := strings.FieldsFunc(c.in.Text(), func(r rune) bool { return r == ' ' || r == ',' || r == '\t' })
		if len(words) == 0 {
			return ticks, nil
		}
		// A line with a mistake in it changes nothing.
		if changed, wrong := toggle(groups, ticks, words); wrong != "" {
			message = fmt.Sprintf("%q is not in the list: enter numbers from 1 to %d%s, all or none\n", wrong, len(ticks), names)
		} else {
			ticks = changed
			message = list(groups, ticks)
		}
	}
}

// toggle returns ticks as changed by what the user typed, or the first word
// that means nothing.
func toggle(groups []group, ticks []bool, words []string) (changed []bool, wrong string) {
	ticks = slices.Clone(ticks)
	for _, w := range words {
		if all := strings.EqualFold(w, "all"); all || strings.EqualFold(w, "none") {
			ticks = slices.Repeat([]bool{all}, len(ticks))
			continue
		}
		if n, err := strconv.Atoi(w); err == nil && n >= 1 && n <= len(ticks) {
			ticks[n-1] = !ticks[n-1]
			continue
		}
		at, found := 0, false
		for _, g := range groups {
			if strings.EqualFold(w, g.name) {
				of := ticks[at : at+len(g.rows)]
				copy(of, slices.Repeat([]bool{!slices.Contains(of, true)}, len(of)))
				found = true
			}
			at += len(g.rows)
		}
		if !found {
			return nil, w
		}
	}
	return ticks, ""
}

// list shows groups, their rows with their numbers and checkboxes.
func list(groups []group, ticks []bool) string {
	width := 0
	for _, g := range groups {
		for _, r := range g.rows {
			width = max(width, len(r.name))
		}
	}
	var b strings.Builder
	n := 0
	for _, g := range groups {
		if g.name != "" {
			b.WriteString(strings.TrimRight(g.name+": "+g.text, " ") + "\n")
		}
		for _, r := range g.rows {
			box, text := "[ ]", r.unticked
			if ticks[n] {
				box, text = "[x]", r.ticked
			}
			n++
			b.WriteString(strings.TrimRight(fmt.Sprintf("  %s %2d  %-*s  %s", box, n, width, r.name, text), " ") + "\n")
		}
	}
	return b.String()
}
