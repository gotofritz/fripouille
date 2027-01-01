package setup

import (
	"fmt"
	"strings"

	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/strand"
)

// description is what a setup's pull request says it does.
type description struct {
	adds []placed
	// first are starters, and blocks are files that get one.
	first, blocks, replaced, removed []string
	// again are the computed blocks written again: no reason to leave it open.
	again string
	// leave is what the user has to add on the branch.
	leave []Manual
	// applies is true when merging it changes live settings.
	applies bool
}

// change is the pull request with f's files.
func (f *filesPlanner) change(branch, title string, d description) pulls.Change {
	return pulls.Change{
		Start: *f.from, Name: f.from.Repo, Dir: f.in.Dir, Files: f.files,
		Branch: branch, Title: title, Body: d.text(f.opts.Strand.Name()), LeaveOpen: d.leaveOpen(),
	}
}

// applies reports whether the files have a unit that a workflow puts into
// effect.
func (f *filesPlanner) applies() bool {
	n, ok := f.opts.Strand.(strand.Needer)
	if !ok {
		return false
	}
	for _, name := range f.uz.UnitNames(nil) {
		needs, _ := n.Needs(name)
		if _, adding := f.files[f.uz.Main(name)]; adding && needs.Workflow != "" {
			return true
		}
	}
	return false
}

func (d description) text(strandName string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "From `frip setup %s`:\n\n", strandName)
	for _, a := range d.adds {
		fmt.Fprintf(&b, "- adds %s\n", a)
	}
	if len(d.first) > 0 {
		fmt.Fprintf(&b, "- adds a first %s, which is yours to change\n", and(d.first))
	}
	if len(d.blocks) > 0 {
		fmt.Fprintf(&b, "- puts a block in %s, and changes no other line: take out of the rest what the block repeats\n", and(d.blocks))
	}
	if d.again != "" {
		fmt.Fprintf(&b, "- works out the block of %s again\n", d.again)
	}
	for _, c := range d.changes() {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	if len(d.leave) > 0 {
		b.WriteString("\nThis is left for you, on this branch, before you merge.\n")
	}
	for _, m := range d.leave {
		fmt.Fprintf(&b, "\n%s\n\n~~~~\n%s\n~~~~\n", m.Title, strings.TrimRight(m.Text, "\n"))
	}
	if d.applies {
		b.WriteString("\nMerging this applies the repository's settings on GitHub. Read the Terraform plan before you merge.\n")
	}
	return b.String()
}

// changes says what happens to files that are there.
func (d description) changes() []string {
	var out []string
	if len(d.replaced) > 0 {
		out = append(out, "replaces "+and(d.replaced))
	}
	if len(d.removed) > 0 {
		out = append(out, "removes "+and(d.removed))
	}
	return out
}

// leaveOpen is why the pull request may not merge by itself: anything but
// added units is for the user to look at.
func (d description) leaveOpen() string {
	var why []string
	if d.applies {
		why = append(why, "merging it applies the settings, so read its Terraform plan first")
	}
	if len(d.leave) > 0 {
		why = append(why, "its description says what is left for you to add")
	}
	if len(d.first) > 0 {
		why = append(why, "look at the first "+and(d.first))
	}
	if len(d.blocks) > 0 {
		why = append(why, "it puts a block in "+and(d.blocks)+", so take out what that repeats")
	}
	for _, c := range d.changes() {
		why = append(why, "it "+c)
	}
	return strings.Join(why, "; ")
}
