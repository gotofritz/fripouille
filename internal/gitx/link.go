package gitx

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// linkMode is the mode git gives a symbolic link.
const linkMode = "120000"

// linkMark starts the content that stands for a link. No text file has it.
var linkMark = []byte("\x00link\x00")

// Link is the content that stands for a symbolic link to target, among the
// contents of files.
func Link(target string) []byte { return append(bytes.Clone(linkMark), target...) }

// LinkTarget is the target of the link that data stands for; false when it is
// the content of a file.
func LinkTarget(data []byte) (string, bool) {
	target, ok := bytes.CutPrefix(data, linkMark)
	return string(target), ok
}

// LinkLeaves reports whether a link at p, slash separated and relative to the
// repository, points outside it.
func LinkLeaves(p, target string) bool {
	to := path.Join(path.Dir(p), target)
	return target == "" || path.IsAbs(target) || strings.ContainsAny(target, `\:`) || to == "." || to == ".." || strings.HasPrefix(to, "../")
}

// ReadFile is os.ReadFile, but does not follow a link: it returns its Link.
func ReadFile(name string) ([]byte, error) {
	info, err := os.Lstat(name)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(name)
		if err != nil {
			return nil, fmt.Errorf("link %s: %w", name, err)
		}
		return Link(filepath.ToSlash(target)), nil
	}
	return os.ReadFile(name)
}

// WriteFile writes a new file, or a link for the content of one, and the
// folders above it.
func WriteFile(name string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	if target, ok := LinkTarget(data); ok {
		return os.Symlink(filepath.FromSlash(target), name)
	}
	return os.WriteFile(name, data, 0o600)
}
