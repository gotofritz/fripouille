package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

var errDoctor = errors.New("doctor found a problem, see the lines above")

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Show where frip's config, store and root are",
		Long: "Doctor prints the config file, the store folder, the root recorded in the\n" +
			"store's hub and the strands frip supports. It writes nothing, and exits\n" +
			"with a non-zero status when the store is missing or the config is bad.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return doctor(cmd.OutOrStdout())
		},
	}
}

func doctor(w io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home folder: %w", err)
	}
	ok := true
	line := func(name, value string) {
		fmt.Fprintf(w, "%-9s%s\n", name+":", value) //nolint:errcheck // nothing useful to do if stdout fails
	}

	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := config.Load(path)
	switch {
	case err != nil:
		ok = false
		line("config", err.Error())
	case fileExists(path):
		line("config", tidy(path, home))
	default:
		line("config", "none (defaults)")
	}

	dir, err := storeDir(cfg.Store, path)
	var s *store.Store
	switch {
	case err != nil:
		ok = false
		line("store", err.Error())
	default:
		s = store.Open(dir, gitx.NewRunner())
		if s.Exists() {
			line("store", tidy(dir, home))
		} else {
			ok = false
			line("store", "no store at "+tidy(dir, home)+": run frip init")
		}
	}

	switch {
	case s == nil || !s.Exists():
		line("root", "unknown (no store)")
	default:
		h, err := s.Hub()
		switch {
		case err != nil:
			ok = false
			line("root", err.Error())
		case h.Root == "":
			ok = false
			line("root", "not recorded: run frip init")
		default:
			line("root", h.Root)
		}
	}

	names := make([]string, 0, len(strand.All()))
	for _, st := range strand.All() {
		names = append(names, st.Name())
	}
	line("strands", strings.Join(names, ", "))

	if !ok {
		return errDoctor
	}
	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
