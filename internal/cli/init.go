package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/store"
)

// pathAsker asks for a folder, offering one; an empty answer takes it.
type pathAsker interface {
	AskPath(question, offered string) (string, error)
}

// initDeps are what init takes from its surroundings, so tests can script
// the terminal.
type initDeps struct {
	asker    func(in io.Reader, out io.Writer) pathAsker
	terminal func(in io.Reader, errOut io.Writer) bool
	getwd    func() (string, error)
}

type terminalAsker struct {
	in  *bufio.Scanner
	out io.Writer
}

func newTerminalAsker(in io.Reader, out io.Writer) pathAsker {
	return &terminalAsker{in: bufio.NewScanner(in), out: out}
}

func (a *terminalAsker) AskPath(question, offered string) (string, error) {
	if _, err := fmt.Fprintf(a.out, "%s [%s]: ", question, offered); err != nil {
		return "", err
	}
	if !a.in.Scan() {
		return "", a.in.Err()
	}
	return strings.TrimSpace(a.in.Text()), nil
}

func newInitCmd(deps initDeps) *cobra.Command {
	var storeFlag, rootFlag string
	var yes bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Set frip up on this machine: create the store and record the root",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("find home folder: %w", err)
			}
			cwd, err := deps.getwd()
			if err != nil {
				return fmt.Errorf("working folder: %w", err)
			}
			path, err := configPath()
			if err != nil {
				return err
			}
			_, statErr := os.Stat(path)
			hasConfig := statErr == nil
			cfg, err := config.Load(path)
			if err != nil && !errors.Is(err, config.ErrOldRoot) {
				return err
			}
			defaultStore, err := storeDir("", path)
			if err != nil {
				return err
			}

			in := initInput{home: home, cwd: cwd}
			var asker pathAsker
			if deps.terminal(cmd.InOrStdin(), cmd.ErrOrStderr()) {
				asker = deps.asker(cmd.InOrStdin(), cmd.ErrOrStderr())
			} else if !yes && (storeFlag == "" || rootFlag == "") {
				return errors.New("no terminal to ask on: give --store and --root, or --yes to take the suggestions")
			}

			offeredStore := tidy(defaultStore, home)
			if cfg.Store != "" {
				offeredStore = tidy(cfg.Store, home)
			}
			storeAnswer, err := in.answer(asker, "Store folder", offeredStore, storeFlag)
			if err != nil {
				return err
			}
			dir, err := store.Dir(in.expand(storeAnswer), os.Getenv, home, path)
			if err != nil {
				return err
			}
			s := store.Open(dir, gitx.NewRunner())

			offeredRoot := tidy(cwd, home)
			if old := config.OldRoot(path); old != "" {
				offeredRoot = old
			}
			if h, err := s.Hub(); err == nil && s.Exists() && h.Root != "" {
				offeredRoot = h.Root
			}
			rootAnswer, err := in.answer(asker, "Root folder (where your repositories live)", offeredRoot, rootFlag)
			if err != nil {
				return err
			}
			root := tidy(in.expand(rootAnswer), home)

			var lines []string
			if s.Exists() {
				h, err := s.Hub()
				if err != nil {
					return err
				}
				if h.Root != root {
					h.Root = root
					if err := s.Commit(cmd.Context(), "init: set root to "+root, h, nil); err != nil {
						return err
					}
				}
				lines = append(lines, "using the store at "+dir)
			} else {
				oldHubPath := filepath.Join(filepath.Dir(path), hub.FileName)
				h, err := hub.Load(oldHubPath)
				if err != nil {
					return err
				}
				h.Root = root
				if err := s.Create(cmd.Context(), h); err != nil {
					return err
				}
				lines = append(lines, "created the store at "+dir)
				if err := os.Remove(oldHubPath); err == nil {
					lines = append(lines, fmt.Sprintf("moved %s into the store", oldHubPath))
				} else if !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("remove the old hub: %w", err)
				}
			}
			lines = append(lines, "root: "+root)

			switch {
			case !hasConfig && dir != defaultStore:
				if err := writeConfigFile(path, "store: "+storeAnswerAsTyped(storeAnswer, offeredStore)+"\n"); err != nil {
					return err
				}
				lines = append(lines, "wrote "+path)
			case hasConfig:
				if dir != effectiveStore(cfg.Store, defaultStore) {
					lines = append(lines, fmt.Sprintf("to use this store, set in %s:\n  store: %s", path, tidy(dir, home)))
				}
				if config.OldRoot(path) != "" {
					lines = append(lines, fmt.Sprintf("the root is now in the hub: delete the root: line from %s", path))
				}
			}
			for _, l := range lines {
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), l); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&storeFlag, "store", "", "store folder (default: the config's store, else ~/.local/share/fripouille)")
	cmd.Flags().StringVar(&rootFlag, "root", "", "root folder where your repositories live (default: the hub's root, else the current folder)")
	cmd.Flags().BoolVar(&yes, "yes", false, "without a terminal, take the suggested folders")
	return cmd
}

// initInput turns answers into folders.
type initInput struct{ home, cwd string }

// answer is the flag when given, else the terminal's answer (empty takes
// the offer), else the offer.
func (in initInput) answer(a pathAsker, question, offered, flag string) (string, error) {
	if flag != "" {
		return flag, nil
	}
	if a == nil {
		return offered, nil
	}
	got, err := a.AskPath(question, offered)
	if err != nil {
		return "", err
	}
	if got == "" {
		return offered, nil
	}
	return got, nil
}

// expand makes a typed folder absolute: "~/" is the home folder and a
// relative path is relative to the working folder.
func (in initInput) expand(p string) string {
	switch {
	case p == "~" || strings.HasPrefix(p, "~/"):
		return filepath.Join(in.home, filepath.FromSlash(strings.TrimPrefix(p, "~")))
	case filepath.IsAbs(p):
		return filepath.Clean(p)
	default:
		return filepath.Join(in.cwd, p)
	}
}

// tidy writes an absolute folder under home as "~/...", slash-separated.
func tidy(abs, home string) string {
	rel, err := filepath.Rel(home, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(abs)
	}
	if rel == "." {
		return "~"
	}
	return "~/" + filepath.ToSlash(rel)
}

func storeAnswerAsTyped(answer, offered string) string {
	if answer == "" {
		return offered
	}
	return answer
}

func effectiveStore(configured, def string) string {
	if configured != "" {
		return configured
	}
	return def
}

func writeConfigFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}
