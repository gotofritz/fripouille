package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/store"
)

// setup is what every command starts from: the config and the store.
type setup struct {
	configPath string
	cfg        config.Config
	store      *store.Store
}

// loadSetup reads the config (a missing one gives defaults) and finds the
// store. It writes nothing.
func loadSetup() (setup, error) {
	path, err := configPath()
	if err != nil {
		return setup{}, err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return setup{}, err
	}
	dir, err := storeDir(cfg.Store, path)
	if err != nil {
		return setup{}, err
	}
	return setup{configPath: path, cfg: cfg, store: store.Open(dir, gitx.NewRunner())}, nil
}

func storeDir(configured, configPath string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find store: %w", err)
	}
	return store.Dir(configured, os.Getenv, home, configPath)
}

// needsStore reports whether cmd may only run once frip init has made the
// store.
func needsStore(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "init", "doctor", "version", "help", "completion":
			return false
		}
	}
	return cmd.HasParent()
}

// requireStore fails, naming the store folder, when there is no store yet.
func requireStore() error {
	s, err := loadSetup()
	if err != nil {
		return err
	}
	if !s.store.Exists() {
		return fmt.Errorf("no frip store at %s: run frip init", s.store.Dir())
	}
	return nil
}
