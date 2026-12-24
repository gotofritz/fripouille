package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/adopt"
)

// newAdoptCmd builds the adopt command; getwd gives the working folder.
func newAdoptCmd(getwd func() (string, error)) *cobra.Command {
	var component string
	cmd := &cobra.Command{
		Use:   "adopt <target>",
		Short: "Make this repository's committed target the next canonical version of its unit",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			su, err := loadSetup()
			if err != nil {
				return err
			}
			cwd, err := getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			res, err := adopt.Run(cmd.Context(), adopt.Options{
				Cwd: cwd, Component: component, Target: args[0],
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
	cmd.Flags().StringVar(&component, "component", "", "component path in the repository (default: the component holding the current folder)")
	return cmd
}
