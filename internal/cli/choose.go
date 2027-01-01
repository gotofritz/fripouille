package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// row is a repository the user can tick, and what happens to it either way.
type row struct {
	name, ticked, unticked string
}

// Choose shows rows with checkboxes, all ticked, and others, which have none.
// It says for each row whether it is ticked, or returns nil when the input
// ends before the user goes on.
func (c *terminalConfirmer) Choose(rows []row, others []string) ([]bool, error) {
	return c.tick(rows, others, "Which repositories? [x] gets the units, [ ] is recorded as not needing them.\n",
		"Enter alone goes on (run with --all to skip this step): ")
}

// tick is Choose with its first and last lines.
func (c *terminalConfirmer) tick(rows []row, others []string, first, last string) ([]bool, error) {
	ticks := slices.Repeat([]bool{true}, len(rows))
	message := first + list(rows, ticks)
	for _, o := range others {
		message += o + "\n"
	}
	for {
		_, err := fmt.Fprint(c.out, message+"Numbers tick or untick, all and none work too.\n"+last)
		if err != nil {
			return nil, err
		}
		if !c.in.Scan() {
			return nil, c.in.Err()
		}
		words := strings.FieldsFunc(strings.ToLower(c.in.Text()), func(r rune) bool { return r == ' ' || r == ',' || r == '\t' })
		if len(words) == 0 {
			return ticks, nil
		}
		// A line with a mistake in it changes nothing.
		if changed, err := toggle(ticks, words); err != nil {
			message = err.Error() + "\n"
		} else {
			ticks = changed
			message = list(rows, ticks)
		}
	}
}

// toggle returns ticks as changed by what the user typed.
func toggle(ticks []bool, words []string) ([]bool, error) {
	ticks = slices.Clone(ticks)
	for _, w := range words {
		if w == "all" || w == "none" {
			ticks = slices.Repeat([]bool{w == "all"}, len(ticks))
			continue
		}
		n, err := strconv.Atoi(w)
		if err != nil || n < 1 || n > len(ticks) {
			return nil, fmt.Errorf("%q is not in the list: enter numbers from 1 to %d, all or none", w, len(ticks))
		}
		ticks[n-1] = !ticks[n-1]
	}
	return ticks, nil
}

// list shows rows with their numbers and checkboxes.
func list(rows []row, ticks []bool) string {
	width := 0
	for _, r := range rows {
		width = max(width, len(r.name))
	}
	var b strings.Builder
	for i, r := range rows {
		box, text := "[ ]", r.unticked
		if ticks[i] {
			box, text = "[x]", r.ticked
		}
		b.WriteString(strings.TrimRight(fmt.Sprintf("  %s %2d  %-*s  %s", box, i+1, width, r.name, text), " ") + "\n")
	}
	return b.String()
}
