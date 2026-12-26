package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// mark is what the user wants for a repository in the list.
type mark int

const (
	unticked  mark = iota // not this time
	ticked                // set it up
	notNeeded             // record that it does without
)

// box is how the list shows m.
func (m mark) box() string {
	return [...]string{"[ ]", "[x]", "[-]"}[m]
}

// row is a repository the user can choose.
type row struct {
	name, text string
	// markable is true when it can be marked as not needing what it would get.
	markable bool
}

// Choose shows rows with checkboxes, all ticked, and others, which have none.
// It returns a mark for each row. The end of input unticks them all.
func (c *terminalConfirmer) Choose(rows []row, others []string) ([]mark, error) {
	marks := slices.Repeat([]mark{ticked}, len(rows))
	message := "Which repositories? [x] opens a pull request there, [ ] does nothing this time.\n" + list(rows, marks)
	for _, o := range others {
		message += o + "\n"
	}
	for {
		_, err := fmt.Fprint(c.out, message+"Numbers tick or untick, -1 records 1 as not needed for good, all and none work too.\n"+
			"Enter alone goes on (run with --all to skip this step): ")
		if err != nil {
			return nil, err
		}
		if !c.in.Scan() {
			return make([]mark, len(rows)), c.in.Err()
		}
		words := strings.FieldsFunc(strings.ToLower(c.in.Text()), func(r rune) bool { return r == ' ' || r == ',' || r == '\t' })
		if len(words) == 0 {
			return marks, nil
		}
		// A line with a mistake in it changes nothing.
		if changed, err := remark(rows, marks, words); err != nil {
			message = err.Error() + "\n"
		} else {
			marks = changed
			message = list(rows, marks)
		}
	}
}

// remark returns marks as changed by what the user typed.
func remark(rows []row, marks []mark, words []string) ([]mark, error) {
	marks = slices.Clone(marks)
	for _, w := range words {
		switch w {
		case "all":
			marks = slices.Repeat([]mark{ticked}, len(rows))
			continue
		case "none":
			marks = make([]mark, len(rows))
			continue
		}
		digits, without := strings.CutPrefix(w, "-")
		n, err := strconv.ParseUint(digits, 10, 31)
		i := int(n) - 1
		if err != nil || i < 0 || i >= len(rows) {
			return nil, fmt.Errorf("%q is not in the list: enter numbers from 1 to %d, with - in front for not needed, or all or none", w, len(rows))
		}
		to := ticked
		if without {
			to = notNeeded
			if !rows[i].markable {
				return nil, fmt.Errorf("%s would get no unit, so there is none to record as not needed", rows[i].name)
			}
		}
		if marks[i] == to {
			to = unticked
		}
		marks[i] = to
	}
	return marks, nil
}

// list shows rows with their numbers and marks.
func list(rows []row, marks []mark) string {
	width := 0
	for _, r := range rows {
		width = max(width, len(r.name))
	}
	var b strings.Builder
	for i, r := range rows {
		text := r.text
		if marks[i] == notNeeded {
			text += ": recorded as not needed instead"
		}
		fmt.Fprintf(&b, "  %s %2d  %-*s  %s\n", marks[i].box(), i+1, width, r.name, text)
	}
	return b.String()
}
