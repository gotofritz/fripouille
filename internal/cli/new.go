package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/newrepo"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// newAsker asks the user what frip new has to know. Each question says with
// false that the input ended.
type newAsker interface {
	// Ask repeats question until check accepts the answer.
	Ask(question string, check func(answer string) error) (string, bool, error)
	// Untick has the user say which of units to leave out.
	Untick(units []string) ([]string, bool, error)
}

func newTerminalNewAsker(in io.Reader, out io.Writer) newAsker {
	return &terminalConfirmer{in: bufio.NewScanner(in), out: out}
}

func (c *terminalConfirmer) Ask(question string, check func(answer string) error) (string, bool, error) {
	for {
		if _, err := fmt.Fprint(c.out, question+": "); err != nil {
			return "", false, err
		}
		if !c.in.Scan() {
			return "", false, c.in.Err()
		}
		answer := strings.TrimSpace(c.in.Text())
		wrong := check(answer)
		if wrong == nil {
			return answer, true, nil
		}
		if _, err := fmt.Fprintln(c.out, wrong); err != nil {
			return "", false, err
		}
	}
}

func (c *terminalConfirmer) Untick(units []string) ([]string, bool, error) {
	rows := make([]row, 0, len(units))
	for _, u := range units {
		rows = append(rows, row{name: u, unticked: "recorded as not needed"})
	}
	ticks, err := c.tick(rows, nil, "Which units?\n", "Enter alone goes on: ")
	var without []string
	for i, ticked := range ticks {
		if !ticked {
			without = append(without, units[i])
		}
	}
	return without, ticks != nil, err
}

// newDeps are what new takes from its surroundings.
type newDeps struct {
	asker    func(in io.Reader, out io.Writer) newAsker
	terminal func(in io.Reader, errOut io.Writer) bool
}

func newNewCmd(deps newDeps) *cobra.Command {
	var without []string
	var yes bool
	cmd := &cobra.Command{
		Use:   "new [<name> [<language> [<tag>...]]]",
		Short: "Make a new repository with the units it should have",
		Long: "New makes a git repository called <name> in the hub's root, with one commit on main:\n" +
			"the manifest of its language, such as go.mod, the units that a repository with that\n" +
			"language and those tags should have, their first files, and .fripouille.yml. It holds\n" +
			"no code: you, or an agent, put that in next.\n\n" +
			"  languages  " + strings.Join(newrepo.Languages(), ", ") + "\n" +
			"  tags       " + strings.Join(stack.Tags(), ", ") + "\n\n" +
			"On a terminal it asks for what you leave out, and lists the units for you to untick.\n" +
			"Without one, or with --yes, it asks nothing and adds them all. A unit left out is\n" +
			"recorded under not_needed, so that frip does not offer it again.\n\n" +
			"It uses no network and changes no other repository. It ends with what to do next,\n" +
			"such as how to put the repository on GitHub.",
		Example: "  frip new\n  frip new other-tool go cli\n  frip new shop python django htmx\n  frip new notes none\n  frip new other-tool go cli --without docs/license,github/release-go",
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := loadEnv()
			if err != nil {
				return err
			}
			o := newrepo.Options{Config: env.cfg, Store: env.store, Without: without}
			if len(args) > 0 {
				o.Name = args[0]
			}
			if len(args) > 1 {
				o.Language, o.Tags = args[1], args[2:]
			}
			var ask newAsker
			if !yes && deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
				ask = deps.asker(cmd.InOrStdin(), cmd.ErrOrStderr())
			}
			if ask == nil && o.Language == "" {
				name := "<name>"
				if o.Name != "" {
					name = o.Name
				}
				return fmt.Errorf("say what to make: frip new %s <language> [<tag>...]\nlanguages: %s\ntags: %s", name, strings.Join(newrepo.Languages(), ", "), strings.Join(stack.Tags(), ", "))
			}
			p, goOn, err := planNew(cmd, &o, ask)
			if err != nil {
				return err
			}
			if !goOn {
				_, err := fmt.Fprintln(cmd.ErrOrStderr(), "\nnothing made")
				return err
			}
			if err := newrepo.Apply(cmd.Context(), o, p); err != nil {
				return err
			}
			return renderNew(cmd.OutOrStdout(), o, p)
		},
	}
	cmd.Flags().StringSliceVar(&without, "without", nil, "units to leave out, such as docs/license,github/release-go")
	cmd.Flags().BoolVar(&yes, "yes", false, "ask nothing, and add every unit")
	return cmd
}

// planNew asks for what o lacks, unless ask is nil, and plans the repository. It
// is false when the user broke off.
func planNew(cmd *cobra.Command, o *newrepo.Options, ask newAsker) (newrepo.Plan, bool, error) {
	if ask != nil {
		if goOn, err := askNew(o, ask); err != nil || !goOn {
			return newrepo.Plan{}, false, err
		}
	}
	p, err := newrepo.Make(cmd.Context(), *o)
	if err != nil || ask == nil {
		return p, true, err
	}
	without, goOn, err := ask.Untick(p.Units)
	if err != nil || !goOn || len(without) == 0 {
		return p, goOn, err
	}
	o.Without = slices.Concat(o.Without, without)
	p, err = newrepo.Make(cmd.Context(), *o)
	return p, true, err
}

// askNew asks for the name, the language and, with it, the tags, if they are
// not there.
func askNew(o *newrepo.Options, ask newAsker) (goOn bool, err error) {
	if o.Name == "" {
		check := func(name string) error {
			// The language may still be the one that allows a dot.
			return newrepo.CheckName(name, newrepo.NoCode)
		}
		if o.Name, goOn, err = ask.Ask("Name", check); err != nil || !goOn {
			return false, err
		}
	}
	if o.Language != "" {
		return true, nil
	}
	check := func(language string) error {
		return errors.Join(newrepo.CheckLanguage(language), newrepo.CheckName(o.Name, language))
	}
	if o.Language, goOn, err = ask.Ask("Language ("+strings.Join(newrepo.Languages(), ", ")+")", check); err != nil || !goOn || o.Language == newrepo.NoCode {
		return goOn, err
	}
	words := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' || r == '\t' })
	}
	tags, goOn, err := ask.Ask("Tags, or Enter for none ("+strings.Join(stack.Tags(), ", ")+")", func(s string) error { return newrepo.CheckTags(o.Language, words(s)) })
	o.Tags = words(tags)
	return goOn, err
}

// renderNew says what was made and what to do next.
func renderNew(w io.Writer, o newrepo.Options, p newrepo.Plan) error {
	var b strings.Builder
	fmt.Fprintf(&b, "made %s, with one commit and these units:\n  %s\n", p.Dir, strings.Join(p.Units, ", "))
	for _, n := range p.Notes {
		fmt.Fprintf(&b, "note: %s\n", n)
	}
	for _, m := range p.Leave {
		fmt.Fprintf(&b, "\n%s\n\n%s", m.Title, m.Text)
	}
	what := "code"
	if o.Language == newrepo.NoCode {
		what = "files"
	}
	fmt.Fprintf(&b, "\nNext, in that folder:\n\n- put the first %s in, and commit it\n", what)
	for _, s := range strand.UnsetSettings(string(p.Files["Makefile"])) {
		fmt.Fprintf(&b, "  - set %s in the Makefile\n", s)
	}
	if p.NoGoVersion {
		b.WriteString("  - give go.mod the version of Go: go mod edit -go=<version>\n")
	}
	fmt.Fprintf(&b, "- create the repository on GitHub: gh repo create %s --public --source . --push\n", o.Name)
	if p.Settings {
		b.WriteString("- give it its settings there: frip setup github\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}
