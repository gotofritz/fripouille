package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/strand"
)

// newStatusCmd builds the status command; getwd gives the working folder.
func newStatusCmd(getwd func() (string, error)) *cobra.Command {
	var root, format string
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
			path, err := configPath()
			if err != nil {
				return err
			}
			cfg, err := config.Load(path)
			if err != nil {
				return err
			}
			h, err := hub.Load(hub.Path(path))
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
				Root:    rootDir,
				Cwd:     cwd,
				Config:  cfg,
				Git:     gitx.NewRunner(),
				Ignored: h.Ignored,
				Strands: strands,
			})
			if err != nil {
				return err
			}
			for _, w := range res.Warnings {
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "warning: "+w); err != nil {
					return err
				}
			}
			return status.Write(cmd.OutOrStdout(), res.Report, format)
		},
	}
	cmd.Flags().StringVar(&root, "root", "", "folder to look in (default: root from config, else the current folder)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	for i, s := range all {
		cmd.Flags().BoolVar(&selected[i], s.Name(), false, "report the "+s.Name()+" strand (default: every strand)")
	}
	return cmd
}
