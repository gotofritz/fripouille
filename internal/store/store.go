// Package store is the git repository frip owns on this machine. It holds
// the hub and the content of every unit version. It is the only code that
// runs git commands that write, only inside the store, and only init, add,
// reset and commit.
package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
)

// ErrInUse means a folder cannot become a store: it is not empty.
var ErrInUse = errors.New("folder is not empty")

// Dir returns the store folder: configured (an absolute path from the
// config) when set, else $XDG_DATA_HOME/fripouille, else
// <home>/.local/share/fripouille. A store that is or holds the config
// file's folder is refused.
func Dir(configured string, getenv func(string) string, home, configPath string) (string, error) {
	dir := configured
	if dir == "" {
		base := getenv("XDG_DATA_HOME")
		if base == "" {
			base = filepath.Join(home, ".local", "share")
		}
		dir = filepath.Join(base, "fripouille")
	}
	dir = filepath.Clean(dir)
	rel, err := filepath.Rel(dir, filepath.Dir(configPath))
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("store %s holds the config folder: set store in the config to another folder", dir)
	}
	return dir, nil
}

// Store is a store folder. Open writes nothing.
type Store struct {
	dir string
	git *gitx.Runner
}

// Open returns the store at dir.
func Open(dir string, git *gitx.Runner) *Store {
	return &Store{dir: dir, git: git}
}

// Git is the runner the store uses.
func (s *Store) Git() *gitx.Runner { return s.git }

// Dir is the store folder.
func (s *Store) Dir() string { return s.dir }

// HubPath is the hub's file in the store.
func (s *Store) HubPath() string { return filepath.Join(s.dir, hub.FileName) }

// Exists reports whether the store holds a hub.
func (s *Store) Exists() bool {
	info, err := os.Stat(s.HubPath())
	return err == nil && !info.IsDir()
}

// Hub loads the store's hub; a missing one is empty.
func (s *Store) Hub() (hub.Hub, error) {
	return hub.Load(s.HubPath())
}

// Version returns the files of version n of unit key, keyed by their
// slash-separated path in the version.
func (s *Store) Version(key string, n int) (map[string][]byte, error) {
	files := map[string][]byte{}
	top := os.DirFS(filepath.Join(s.dir, versionPath(key, n)))
	err := fs.WalkDir(top, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[p], err = fs.ReadFile(top, p)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("store: version %d of %s: %w", n, key, err)
	}
	return files, nil
}

// Verified is Version, checked against the fingerprint h has for it.
func (s *Store) Verified(h hub.Hub, key string, n int) (map[string][]byte, error) {
	files, err := s.Version(key, n)
	if err != nil {
		return nil, fmt.Errorf("version %d is missing from the store: %w", n, err)
	}
	if fingerprint.OfFiles(files) != h.Units[key].Versions[n].Fingerprint {
		return nil, fmt.Errorf("version %d in the store does not match its fingerprint in the hub", n)
	}
	return files, nil
}

// VersionPath is the folder of version n of unit key, relative to the
// store.
func VersionPath(key string, n int) string {
	return filepath.ToSlash(versionPath(key, n))
}

func versionPath(key string, n int) string {
	return filepath.Join("units", filepath.FromSlash(key), strconv.Itoa(n))
}

// Create makes the store: a git repository holding h as hub.yml, in one
// commit. The folder may be missing or empty; anything else is ErrInUse.
func (s *Store) Create(ctx context.Context, h hub.Hub) error {
	entries, err := os.ReadDir(s.dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("store %s: %w", s.dir, err)
	case len(entries) > 0:
		return fmt.Errorf("store %s: %w", s.dir, ErrInUse)
	}
	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return fmt.Errorf("store %s: %w", s.dir, err)
	}
	if _, err := s.git.Run(ctx, s.dir, "-c", "init.defaultBranch=main", "init", "-q"); err != nil {
		return fmt.Errorf("store %s: %w", s.dir, err)
	}
	return s.Commit(ctx, "init", h, nil)
}

// Commit writes h as hub.yml and files (paths relative to the store) and
// commits them with msg. It refuses a store with uncommitted changes, and
// a failure leaves the store as it was. Nothing is committed when nothing
// changed.
func (s *Store) Commit(ctx context.Context, msg string, h hub.Hub, files map[string][]byte) error {
	if err := s.CheckClean(ctx); err != nil {
		return err
	}
	oldHub, hadHub := readFile(s.HubPath())
	var created []string
	restore := func() {
		for _, p := range created {
			full := filepath.Join(s.dir, filepath.FromSlash(p))
			_ = os.Remove(full) //nolint:errcheck // best effort; the first error is reported
			for dir := filepath.Dir(full); dir != s.dir && os.Remove(dir) == nil; dir = filepath.Dir(dir) {
				continue // Remove stops at the first folder still in use
			}
		}
		if hadHub {
			_ = os.WriteFile(s.HubPath(), oldHub, 0o600) //nolint:errcheck // as above
		} else {
			_ = os.Remove(s.HubPath()) //nolint:errcheck // as above
		}
		_, _ = s.git.Run(ctx, s.dir, "reset", "-q") //nolint:errcheck // as above
	}
	fail := func(err error) error {
		restore()
		return fmt.Errorf("store %s: %w", s.dir, err)
	}

	paths := []string{hub.FileName}
	for p, data := range files {
		full := filepath.Join(s.dir, filepath.FromSlash(p))
		created = append(created, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			return fail(err)
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			return fail(err)
		}
		paths = append(paths, p)
	}
	if err := hub.Save(s.HubPath(), h); err != nil {
		return fail(err)
	}
	// -f: a unit can hold a .gitignore, which must not apply in the store.
	if _, err := s.git.Run(ctx, s.dir, append([]string{"add", "-f", "--"}, paths...)...); err != nil {
		return fail(err)
	}
	staged, err := s.git.Run(ctx, s.dir, "diff", "--cached", "--name-only")
	if err != nil {
		return fail(err)
	}
	if staged == "" && hadHub {
		return nil
	}
	if _, err := s.git.Run(ctx, s.dir,
		"-c", "user.name=frip", "-c", "user.email=frip@localhost",
		"-c", "commit.gpgsign=false", "-c", "core.hooksPath="+os.DevNull,
		"commit", "-q", "-m", msg); err != nil {
		return fail(err)
	}
	return nil
}

// CheckClean fails, naming the store, when it has uncommitted changes.
func (s *Store) CheckClean(ctx context.Context) error {
	dirty, err := s.git.Run(ctx, s.dir, "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("store %s: %w", s.dir, err)
	}
	if strings.TrimSpace(dirty) != "" {
		return fmt.Errorf("store %s has uncommitted changes: commit or discard them first", s.dir)
	}
	return nil
}

func readFile(path string) ([]byte, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	return bytes.Clone(data), true
}
