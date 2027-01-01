package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Writer makes the few git writes frip does in a user's repository: new
// objects, a commit built without touching the checkout, a new branch here
// or on origin, a new worktree, a fetch of one branch, and a new repository.
// It has no way to run any other git command, and it never changes HEAD, the
// index or the working files of an existing checkout.
// Hooks are off and commits are made by a fixed frip identity.
type Writer struct {
	r *Runner
}

// NewWriter returns a Writer using r's git, timeout and safety flags.
func NewWriter(r *Runner) *Writer { return &Writer{r: r} }

// LineRange is a 1-based, inclusive range of lines.
type LineRange struct {
	Start, End int
}

func (w *Writer) run(ctx context.Context, dir string, env []string, stdin []byte, args ...string) (string, error) {
	return w.runFor(ctx, w.r.Timeout, dir, env, stdin, args...)
}

func (w *Writer) runFor(ctx context.Context, timeout time.Duration, dir string, env []string, stdin []byte, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	full := append([]string{
		"-c", "core.hooksPath=" + os.DevNull,
		"-c", "commit.gpgsign=false",
		"-c", "user.name=frip",
		"-c", "user.email=frip@localhost",
	}, args...)
	cmd := w.r.Command(ctx, dir, full...)
	cmd.Env = append(cmd.Env, env...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// MergeFile merges theirs into ours from their common base, line by line,
// as git merge-file does. A merge with conflicts returns their ranges in
// the merged text and no merged content.
func (w *Writer) MergeFile(ctx context.Context, base, ours, theirs []byte) ([]byte, []LineRange, error) {
	tmp, err := os.MkdirTemp("", "frip-merge")
	if err != nil {
		return nil, nil, fmt.Errorf("merge: %w", err)
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // best-effort cleanup of a temp folder
	names := []string{"ours", "base", "theirs"}
	for i, data := range [][]byte{ours, base, theirs} {
		if err := os.WriteFile(filepath.Join(tmp, names[i]), data, 0o600); err != nil {
			return nil, nil, fmt.Errorf("merge: %w", err)
		}
	}
	out, err := w.run(ctx, tmp, nil, nil, "merge-file", "-p", "--diff3", "ours", "base", "theirs")
	var exit *exec.ExitError
	switch {
	case err == nil:
		return []byte(out), nil, nil
	case errors.As(err, &exit) && exit.ExitCode() > 0 && exit.ExitCode() < 128:
		return nil, conflictRanges(out), nil
	default:
		return nil, nil, fmt.Errorf("merge: %w", err)
	}
}

// conflictRanges finds the conflicts in diff3 output, as line ranges of
// the merged text with each conflict replaced by our side, so the numbers
// point near the same lines in our file.
func conflictRanges(merged string) []LineRange {
	var ranges []LineRange
	line, section := 0, "" // section: "" outside a conflict, else ours, base or theirs
	var cur LineRange
	for _, l := range strings.Split(strings.TrimSuffix(merged, "\n"), "\n") {
		switch {
		case section == "" && strings.HasPrefix(l, "<<<<<<<"):
			section, cur = "ours", LineRange{Start: line + 1}
		case section == "ours" && strings.HasPrefix(l, "|||||||"):
			section = "base"
		case section != "" && strings.HasPrefix(l, "======="):
			section = "theirs"
		case section == "theirs" && strings.HasPrefix(l, ">>>>>>>"):
			cur.End = max(line, cur.Start)
			ranges = append(ranges, cur)
			section = ""
		case section == "" || section == "ours":
			line++
		}
	}
	return ranges
}

// Create makes dir, a folder that is there and is no repository yet, a
// repository whose branch main has one commit, with files as in CommitFiles,
// checked out.
func (w *Writer) Create(ctx context.Context, dir string, files map[string][]byte, msg string) error {
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
		return fmt.Errorf("%s is a repository already", dir)
	}
	if _, err := w.run(ctx, dir, nil, nil, "-c", "init.defaultBranch=main", "init", "-q"); err != nil {
		return err
	}
	commit, err := w.CommitFiles(ctx, dir, "", files, msg)
	if err != nil {
		return err
	}
	if err := w.CreateBranch(ctx, dir, "main", commit); err != nil {
		return err
	}
	_, err = w.run(ctx, dir, nil, nil, "reset", "-q", "--hard")
	return err
}

// CommitFiles commits, on top of parent (none when ""), files (slash-separated paths
// relative to dir; nil content deletes the path), and returns the new
// commit's id. It builds the tree in a temporary index, so the
// repository's own index and working files are not read or changed, and
// it moves no branch.
func (w *Writer) CommitFiles(ctx context.Context, dir, parent string, files map[string][]byte, msg string) (string, error) {
	tmp, err := os.MkdirTemp("", "frip-index")
	if err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // best-effort cleanup of a temp folder
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(tmp, "index")}
	from := []string{}
	if parent != "" {
		from = []string{"-p", parent}
		if _, err := w.run(ctx, dir, env, nil, "read-tree", parent); err != nil {
			return "", err
		}
	}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	// Removals come first: a link can take the place of a folder.
	sort.Slice(paths, func(i, j int) bool {
		if gone := files[paths[i]] == nil; gone != (files[paths[j]] == nil) {
			return gone
		}
		return paths[i] < paths[j]
	})
	for _, p := range paths {
		if files[p] == nil {
			if _, err := w.run(ctx, dir, env, nil, "update-index", "--force-remove", "--", p); err != nil {
				return "", err
			}
			continue
		}
		mode, content := "100644", files[p]
		if target, ok := LinkTarget(content); ok {
			mode, content = linkMode, []byte(target)
		}
		blob, err := w.run(ctx, dir, nil, content, "hash-object", "-w", "--stdin")
		if err != nil {
			return "", err
		}
		info := mode + "," + strings.TrimSpace(blob) + "," + p
		if _, err := w.run(ctx, dir, env, nil, "update-index", "--add", "--cacheinfo", info); err != nil {
			return "", err
		}
	}
	tree, err := w.run(ctx, dir, env, nil, "write-tree")
	if err != nil {
		return "", err
	}
	args := append([]string{"commit-tree", strings.TrimSpace(tree), "-m", msg}, from...)
	commit, err := w.run(ctx, dir, nil, nil, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(commit), nil
}

// CreateBranch makes branch name point at commit. It refuses a name that
// already exists.
func (w *Writer) CreateBranch(ctx context.Context, dir, name, commit string) error {
	_, err := w.run(ctx, dir, nil, nil, "update-ref", "refs/heads/"+name, commit, "")
	return err
}

// CommitBranch is CommitFiles, then CreateBranch, then AddWorktree unless
// worktree is "".
func (w *Writer) CommitBranch(ctx context.Context, dir, parent string, files map[string][]byte, msg, branch, worktree string) error {
	commit, err := w.CommitFiles(ctx, dir, parent, files, msg)
	if err != nil {
		return err
	}
	if err := w.CreateBranch(ctx, dir, branch, commit); err != nil {
		return err
	}
	if worktree == "" {
		return nil
	}
	return w.AddWorktree(ctx, dir, worktree, branch)
}

// AddWorktree checks out branch in a new worktree at path, which must not
// exist yet.
func (w *Writer) AddWorktree(ctx context.Context, dir, path, branch string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("worktree %s: already exists", path)
	}
	_, err := w.run(ctx, dir, nil, nil, "worktree", "add", "-q", path, branch)
	return err
}
