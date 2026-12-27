package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/refresh"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/status"
	"github.com/gotofritz/fripouille/internal/strand"
)

// newStatusCmd builds the status command; getwd gives the working folder.
func newStatusCmd(getwd func() (string, error)) *cobra.Command {
	var root, format string
	var verbose, pull bool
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
			su, err := loadEnv()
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
			git := gitx.NewRunner()
			opts := status.Options{
				Root:      rootDir,
				Cwd:       cwd,
				Config:    su.cfg,
				Git:       git,
				GitHub:    ghx.NewRunner(),
				Ignored:   h.Ignored,
				Units:     h.Units,
				Instances: h.Instances,
				Strands:   strands,
			}
			res, err := status.Run(cmd.Context(), opts)
			if err != nil {
				return err
			}
			var said []string
			if pull && res.Report.Behind() > 0 {
				for _, r := range refresh.Run(cmd.Context(), git, res.Report.ByInstance) {
					if r.Left != nil {
						said = append(said, fmt.Sprintf("warning: %s not pulled: %v", r.Name, r.Left))
						continue
					}
					said = append(said, "pulled "+r.Name)
				}
				if res, err = status.Run(cmd.Context(), opts); err != nil {
					return errors.Join(sayAll(cmd.ErrOrStderr(), said), err)
				}
			}
			for _, w := range res.Warnings {
				said = append(said, "warning: "+w)
			}
			if w := behindWarning(res.Report.Behind(), pull); w != "" {
				said = append(said, w)
			}
			if err := sayAll(cmd.ErrOrStderr(), said); err != nil {
				return err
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
	cmd.Flags().BoolVar(&pull, "pull", false, "first bring the copies that are behind GitHub up to date, but for those with unsaved changes")
	for i, s := range all {
		cmd.Flags().BoolVar(&selected[i], s.Name(), false, "report the "+s.Name()+" strand (default: every strand)")
	}
	return cmd
}

// behindWarning says how many copies are behind GitHub, "" for none.
func behindWarning(n int, pulled bool) string {
	if n == 0 {
		return ""
	}
	text := "warning: 1 copy is behind GitHub, and its issues may be solved there already"
	if n > 1 {
		text = fmt.Sprintf("warning: %d copies are behind GitHub, and their issues may be solved there already", n)
	}
	if !pulled {
		text += ": run frip status --pull"
	}
	return text
}

func sayAll(w io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
