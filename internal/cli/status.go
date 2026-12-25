package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/strand"
)

// newStatusCmd builds the status command; getwd gives the working folder.
func newStatusCmd(getwd func() (string, error)) *cobra.Command {
	var root, format string
	var verbose bool
	all := strand.All()
	selected := make([]bool, len(all))
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Report each instance's strand files and how they compare",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := report.ValidateFormat(format); err != nil {
				return err
			}
			su, err := loadSetup()
			if err != nil {
				return err
			}
			h, err := su.store.Hub()
			if err != nil {
				return err
			}
			cwd, err := getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			rootDir, err := pickRoot(root, h)
			if err != nil {
				return err
			}
			if rootDir == "." {
				rootDir = cwd
			}
			var strands []strand.Strand
			for i, s := range all {
				if selected[i] {
					strands = append(strands, s)
				}
			}
			res, err := status.Run(cmd.Context(), status.Options{
				Root:      rootDir,
				Cwd:       cwd,
				Config:    su.cfg,
				Git:       gitx.NewRunner(),
				GitHub:    ghx.NewRunner(),
				Ignored:   h.Ignored,
				Units:     h.Units,
				Instances: h.Instances,
				Strands:   strands,
			})
			if err != nil {
				return err
			}
			for _, w := range res.Warnings {
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "warning: "+w); err != nil {
					return err
				}
			}
			if verbose {
				return status.Write(cmd.OutOrStdout(), res.Report, format)
			}
			return status.Write(cmd.OutOrStdout(), status.Summarize(res.Report), format)
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "folder to look in (default: root from config, else the current folder)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "report every file and target, with dates, fingerprints and variants")
	for i, s := range all {
		cmd.Flags().BoolVar(&selected[i], s.Name(), false, "report the "+s.Name()+" strand (default: every strand)")
	}
	return cmd
}
