package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/adopt"
	"github.com/gotofritz/fripouille/internal/strand"
)

// newAdoptCmd builds the adopt command; getwd gives the working folder.
func newAdoptCmd(getwd func() (string, error)) *cobra.Command {
	var component string
	cmd := &cobra.Command{
		Use:     "adopt <strand> <name>",
		Short:   "Make this repository's committed unit, such as the shared include mk/go.mk, its next canonical version",
		Example: "  frip adopt make go\n  frip adopt github settings",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := findStrand(args[0])
			if err != nil {
				return err
			}
			su, err := loadSetup()
			if err != nil {
				return err
			}
			cwd, err := getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			res, err := adopt.Run(cmd.Context(), adopt.Options{
				Cwd: cwd, Component: component, Strand: s, Name: args[1],
				Config: su.cfg, Git: su.store.Git(), Store: su.store,
			})
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("adopted %s from %s/%s as version %d", res.Unit, res.Instance, res.Component, res.Version)
			if !res.Created {
				msg = fmt.Sprintf("%s/%s already has version %d of %s: recorded it", res.Instance, res.Component, res.Version, res.Unit)
			}
			_, err = fmt.Fprintf(cmd.ErrOrStderr(), "%s\n.fripouille.yml updated, uncommitted: review and commit it\n", msg)
			return err
		},
	}
	cmd.Flags().StringVar(&component, "component", "", "component path in the repository (default: the component holding the current folder; github settings belongs to the whole repository)")
	return cmd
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
