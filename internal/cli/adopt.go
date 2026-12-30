package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/adopt"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/strand"
)

// newAdoptCmd builds the adopt command, which takes the same from its
// surroundings as update.
func newAdoptCmd(deps updateDeps) *cobra.Command {
	var component string
	var pr, yes bool
	cmd := &cobra.Command{
		Use:   "adopt <strand> <name> | <strand>/<name>...",
		Short: "Make this repository's committed unit, such as the shared include mk/go.mk, its next canonical version",
		Long: "Adopt saves this repository's committed unit in the store as its next version,\n" +
			"and records that in .fripouille.yml, which it leaves for you to commit.\n" +
			"Of a unit that is a block in a file, such as tooling gitignore, it takes the lines\n" +
			"between the markers only.\n\n" +
			"With --pr it takes the unit from the default branch on GitHub instead, changes\n" +
			"nothing in this folder, and opens a pull request that records the version.\n" +
			"GitHub merges it once its required checks pass. It needs gh, signed in.",
		Example: "  frip adopt make go\n  frip adopt github settings --pr\n  frip adopt make/go github/audit-go --pr",
		Args: func(_ *cobra.Command, args []string) error {
			_, err := unitKeys(args)
			return err
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			refs, err := findUnits(args)
			if err != nil {
				return err
			}
			su, err := loadEnv()
			if err != nil {
				return err
			}
			cwd, err := deps.getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			opts := adopt.Options{
				Cwd: cwd, Component: component, Units: refs,
				Config: su.cfg, Git: su.store.Git(), Store: su.store,
			}
			if pr {
				opts.Pulls = &pulls.Options{Git: opts.Git, GitHub: deps.github(), Now: deps.now, Sleep: deps.sleep}
			}
			p, err := adopt.Make(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if pr {
				var ask confirmer
				if !yes && deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
					ask = deps.confirmer(cmd.InOrStdin(), cmd.ErrOrStderr())
				}
				return adoptPull(cmd, opts, p, ask, yes)
			}
			if err := adopt.Apply(cmd.Context(), opts, p); err != nil {
				return err
			}
			var b strings.Builder
			for _, u := range p.Units {
				if u.Created {
					fmt.Fprintf(&b, "adopted %s from %s/%s as version %d\n", u.Unit, u.Instance, u.Component, u.Version)
				} else {
					fmt.Fprintf(&b, "%s/%s already has version %d of %s: recorded it\n", u.Instance, u.Component, u.Version, u.Unit)
				}
			}
			_, err = fmt.Fprint(cmd.ErrOrStderr(), b.String(), ".fripouille.yml updated, uncommitted: review and commit it\n")
			return err
		},
	}
	cmd.Flags().StringVar(&component, "component", "", "component path in the repository (default: the component holding the current folder; github settings belongs to the whole repository)")
	cmd.Flags().BoolVar(&pr, "pr", false, "adopt from the default branch on GitHub, and open a pull request that records the version")
	cmd.Flags().BoolVar(&yes, "yes", false, "with --pr, go ahead without asking")
	return cmd
}

// adoptPull shows the plan, asks once (ask is nil without a terminal), then
// saves the versions and opens the pull request.
func adoptPull(cmd *cobra.Command, opts adopt.Options, p adopt.Plan, ask confirmer, yes bool) error {
	out := cmd.OutOrStdout()
	if len(p.Files) == 0 {
		_, err := fmt.Fprintf(out, "%s: nothing to adopt, the latest version is recorded already\n", p.Repo)
		return err
	}
	var names []string
	for _, u := range p.Units {
		if err := renderAdopted(cmd, opts.Git, u); err != nil {
			return err
		}
		names = append(names, u.Unit)
	}
	if !yes {
		if ask == nil {
			return sayPlanOnly(cmd)
		}
		ok, err := ask.Confirm(fmt.Sprintf("\nAdopt %s and open a pull request in %s? It merges by itself when its checks pass. [y/N] ", strings.Join(names, ", "), p.Repo))
		if err != nil || !ok {
			return err
		}
	}
	pull, err := adopt.Open(cmd.Context(), opts, p)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, "opened "+pull.URL); err != nil {
		return err
	}
	report := &pullReport{out: out, opts: *opts.Pulls}
	if err := report.opened(cmd.Context(), pull); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "once it is merged, run git pull here: until then this folder has the old .fripouille.yml")
	return err
}

// renderAdopted shows a unit's version and what is new in it.
func renderAdopted(cmd *cobra.Command, git *gitx.Runner, u adopt.UnitPlan) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s/%s: %s: version %d", u.Instance, u.Component, u.Unit, u.Version)
	switch {
	case !u.Created:
		b.WriteString(", which the store has already\n")
	case len(u.Old) == 0:
		b.WriteString(", the first, with:\n")
		for _, f := range sortedPaths(u.New) {
			b.WriteString("  " + f + "\n")
		}
	default:
		b.WriteString("\n")
		both := map[string][]byte{}
		for _, files := range []map[string][]byte{u.Old, u.New} {
			for f := range files {
				both[f] = nil
			}
		}
		for _, f := range sortedPaths(both) {
			d, err := git.Diff(cmd.Context(), f, u.Old[f], u.New[f])
			if err != nil {
				return err
			}
			b.WriteString(d)
		}
	}
	_, err := fmt.Fprint(cmd.OutOrStdout(), b.String())
	return err
}

// unitKeys are the units that args name: a strand and a name, or keys.
func unitKeys(args []string) ([]string, error) {
	keys := 0
	for _, a := range args {
		if strings.Contains(a, "/") {
			keys++
		}
	}
	switch {
	case keys > 0 && keys == len(args):
		return args, nil
	case keys == 0 && len(args) == 2:
		return []string{args[0] + "/" + args[1]}, nil
	}
	return nil, errors.New("name one unit as in \"frip adopt make go\", or any number as in \"frip adopt make/go github/audit-go\"")
}

func findUnits(args []string) ([]adopt.Ref, error) {
	keys, err := unitKeys(args)
	if err != nil {
		return nil, err
	}
	refs := make([]adopt.Ref, 0, len(keys))
	for _, k := range keys {
		name, unit, _ := strings.Cut(k, "/")
		s, err := findStrand(name)
		if err != nil {
			return nil, err
		}
		refs = append(refs, adopt.Ref{Strand: s, Name: unit})
	}
	return refs, nil
}

// findStrand returns the strand called name.
func findStrand(name string) (strand.Strand, error) {
	var names []string
	for _, s := range strand.All() {
		if s.Name() == name {
			return s, nil
		}
		names = append(names, s.Name())
	}
	return nil, fmt.Errorf("unknown strand %q: frip has %s", name, strings.Join(names, ", "))
}
