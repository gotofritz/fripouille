// Package gitx runs read-only git commands safely: never through a shell,
// always with a timeout, and with the repository config that could run a
// program (fsmonitor, the pager) turned off.
package gitx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// DefaultTimeout bounds each git call.
const DefaultTimeout = 10 * time.Second

// Runner runs git commands.
type Runner struct {
	Bin     string
	Timeout time.Duration

	checked   bool
	available bool

	// read holds the files of commits that FileAt has read: a plan asks for the
	// same ones many times.
	read map[string][]byte
}

// NewRunner returns a Runner for the git on PATH.
func NewRunner() *Runner {
	return &Runner{Bin: "git", Timeout: DefaultTimeout}
}

// Available reports whether the git executable can be found. The answer is
// looked up once per Runner.
func (r *Runner) Available() bool {
	if !r.checked {
		_, err := exec.LookPath(r.Bin)
		r.available = err == nil
		r.checked = true
	}
	return r.available
}

// Command builds the exec.Cmd for `git <args>` run against dir.
func (r *Runner) Command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	full := append([]string{
		"--no-pager",
		"-c", "core.fsmonitor=false",
		"-c", "core.quotepath=off",
		"-C", dir,
	}, args...)
	cmd := exec.CommandContext(ctx, r.Bin, full...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
	return cmd
}

// Run runs `git <args>` against dir and returns its standard output.
func (r *Runner) Run(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	out, err := r.Command(ctx, dir, args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

// Facts are what discover reports about a project's git state. A fact that
// cannot be found is empty.
type Facts struct {
	Branch string
	Head   string
	Origin string
	GitHub string
}

// Facts collects branch, short head commit and origin for dir.
func (r *Runner) Facts(ctx context.Context, dir string) Facts {
	var f Facts
	// symbolic-ref names the branch even before the first commit, and fails
	// (leaving it empty) on a detached head.
	f.Branch = r.line(ctx, dir, "symbolic-ref", "-q", "--short", "HEAD")
	f.Head = r.line(ctx, dir, "rev-parse", "--short", "HEAD")
	f.Origin = r.line(ctx, dir, "remote", "get-url", "origin")
	f.GitHub = GitHubRepo(f.Origin)
	return f
}

func (r *Runner) line(ctx context.Context, dir string, args ...string) string {
	out, err := r.Run(ctx, dir, args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// stagedEntry matches a `git ls-files --stage` record: mode, object id,
// stage, tab, path.
var stagedEntry = regexp.MustCompile(`^([0-7]{6}) [0-9a-f]{40,64} [0-3]\t(.*)$`)

// gitlinkMode is the mode of a submodule entry.
const gitlinkMode = "160000"

// Files lists the files git reports for the repository at dir: tracked
// files plus untracked files that are not ignored, as slash-separated paths
// relative to dir, sorted. Submodules and untracked nested repositories are
// left out.
func (r *Runner) Files(ctx context.Context, dir string) ([]string, error) {
	out, err := r.Run(ctx, dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--stage")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, rec := range strings.Split(out, "\x00") {
		if rec == "" {
			continue
		}
		if m := stagedEntry.FindStringSubmatch(rec); m != nil {
			if m[1] != gitlinkMode {
				seen[m[2]] = true
			}
			continue
		}
		if !strings.HasSuffix(rec, "/") { // "lib/" is an untracked nested repository
			seen[rec] = true
		}
	}
	files := make([]string, 0, len(seen))
	for f := range seen {
		files = append(files, f)
	}
	sort.Strings(files)
	return files, nil
}

// Dirty reports whether the repository at dir has uncommitted changes:
// modified or staged files, or untracked files that are not ignored.
func (r *Runner) Dirty(ctx context.Context, dir string) (bool, error) {
	out, err := r.Run(ctx, dir, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// TrackedChanges reports whether the repository at dir has modified or
// staged files. Untracked files do not count.
func (r *Runner) TrackedChanges(ctx context.Context, dir string) (bool, error) {
	out, err := r.Run(ctx, dir, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// lastCommitChunk bounds the paths passed to one git log call.
const lastCommitChunk = 200

// LastCommits returns the committer date (YYYY-MM-DD) of the last commit
// that changed each path, by slash-separated path relative to dir. Paths
// never committed are left out.
func (r *Runner) LastCommits(ctx context.Context, dir string, paths []string) (map[string]string, error) {
	dates := map[string]string{}
	for start := 0; start < len(paths); start += lastCommitChunk {
		chunk := paths[start:min(start+lastCommitChunk, len(paths))]
		args := append([]string{"log", "--no-renames", "--format=%x01%cs", "--name-only", "-z", "--"}, chunk...)
		out, err := r.Run(ctx, dir, args...)
		if err != nil {
			return nil, err
		}
		for _, commit := range strings.Split(out, "\x01") {
			fields := strings.Split(commit, "\x00")
			if len(fields) < 2 {
				continue
			}
			for _, name := range fields[1:] {
				name = strings.TrimPrefix(name, "\n")
				if _, seen := dates[name]; name != "" && !seen {
					dates[name] = fields[0] // newest first: the first date seen wins
				}
			}
		}
	}
	return dates, nil
}

// GitHubRepo returns "owner/repo" for a github.com remote URL in HTTPS,
// SCP-style SSH or ssh:// form, and "" for anything else.
func GitHubRepo(url string) string {
	var rest string
	switch {
	case strings.HasPrefix(url, "https://github.com/"):
		rest = strings.TrimPrefix(url, "https://github.com/")
	case strings.HasPrefix(url, "ssh://git@github.com/"):
		rest = strings.TrimPrefix(url, "ssh://git@github.com/")
	case strings.HasPrefix(url, "git@github.com:"):
		rest = strings.TrimPrefix(url, "git@github.com:")
	default:
		return ""
	}
	rest = strings.TrimSuffix(strings.TrimSuffix(rest, "/"), ".git")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

// Committed returns path's content at HEAD (slash-separated, relative to
// dir), whatever the working copy holds.
func (r *Runner) Committed(ctx context.Context, dir, path string) ([]byte, error) {
	return r.FileAt(ctx, dir, "HEAD", path)
}

// fullCommit matches a commit's whole id, whose files never change.
var fullCommit = regexp.MustCompile(`^[0-9a-f]{40,64}$`)

// FileAt is Committed at the commit rev. For a link it is its Link.
func (r *Runner) FileAt(ctx context.Context, dir, rev, path string) ([]byte, error) {
	if !fullCommit.MatchString(rev) {
		return r.fileAt(ctx, dir, rev, path)
	}
	key := dir + "\x00" + rev + "\x00" + path
	data, ok := r.read[key]
	if !ok {
		var err error
		if data, err = r.fileAt(ctx, dir, rev, path); err != nil {
			return nil, err
		}
		if r.read == nil {
			r.read = map[string][]byte{}
		}
		r.read[key] = data
	}
	return append([]byte{}, data...), nil
}

func (r *Runner) fileAt(ctx context.Context, dir, rev, path string) ([]byte, error) {
	out, err := r.Run(ctx, dir, "cat-file", "blob", rev+":"+path)
	if err != nil {
		return nil, err
	}
	// Git keeps a link's target as if it were the content of a file. Only
	// what can be one costs a second question.
	if out != "" && !strings.ContainsAny(out, "\x00\n") {
		entry, err := r.Run(ctx, dir, "ls-tree", rev, "--", path)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(entry, linkMode+" ") {
			return Link(out), nil
		}
	}
	return []byte(out), nil
}

// PathClean reports whether path is unchanged since HEAD and not untracked.
func (r *Runner) PathClean(ctx context.Context, dir, path string) (bool, error) {
	out, err := r.Run(ctx, dir, "status", "--porcelain", "--untracked-files=normal", "--", path)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "", nil
}

// Head returns the short id of the commit HEAD points at.
func (r *Runner) Head(ctx context.Context, dir string) (string, error) {
	out, err := r.Run(ctx, dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// HeadIncludes reports whether the checked out commit is commit or comes after
// it. A commit that the repository has never seen is not included.
func (r *Runner) HeadIncludes(ctx context.Context, dir, commit string) (bool, error) {
	if _, err := r.Run(ctx, dir, "rev-parse", "--verify", "HEAD"); err != nil {
		return false, err
	}
	for _, args := range [][]string{{"cat-file", "-e", commit + "^{commit}"}, {"merge-base", "--is-ancestor", commit, "HEAD"}} {
		_, err := r.Run(ctx, dir, args...)
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() > 0 { // -1 when it was stopped
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
	return true, nil
}

// CommittedFiles lists the files under dir's folder prefix at HEAD
// (slash-separated, relative to dir), sorted.
func (r *Runner) CommittedFiles(ctx context.Context, dir, prefix string) ([]string, error) {
	return r.FilesAt(ctx, dir, "HEAD", prefix)
}

// FilesAt is CommittedFiles at the commit rev.
func (r *Runner) FilesAt(ctx context.Context, dir, rev, prefix string) ([]string, error) {
	out, err := r.Run(ctx, dir, "ls-tree", "-r", "-z", "--name-only", rev, "--", prefix)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	return files, nil
}

// Diff returns a unified diff from old to new, labelled with path; nil
// content means the file does not exist on that side. Equal content gives
// "". It runs git diff --no-index on temporary files, outside every
// repository.
func (r *Runner) Diff(ctx context.Context, path string, old, new []byte) (string, error) {
	tmp, err := os.MkdirTemp("", "frip-diff")
	if err != nil {
		return "", fmt.Errorf("diff: %w", err)
	}
	defer os.RemoveAll(tmp) //nolint:errcheck // best-effort cleanup of a temp folder
	// A missing side is an empty file, relabelled /dev/null below, so no
	// platform's null device has to work with git diff.
	names := [2]string{"old", "new"}
	for i, data := range [][]byte{old, new} {
		if target, ok := LinkTarget(data); ok {
			data = []byte("link to " + target + "\n")
		}
		if err := os.WriteFile(filepath.Join(tmp, names[i]), data, 0o600); err != nil {
			return "", fmt.Errorf("diff: %w", err)
		}
	}
	from, to := "a/"+path, "b/"+path
	if old == nil {
		from = "/dev/null"
	}
	if new == nil {
		to = "/dev/null"
	}
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	out, err := r.Command(ctx, tmp, "diff", "--no-index", "--no-color", "--no-ext-diff", "--", names[0], names[1]).Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return "", fmt.Errorf("diff %s: %w", path, err)
	}
	var b strings.Builder
	header := true // only the lines before the first hunk are relabelled
	for _, line := range strings.SplitAfter(string(out), "\n") {
		switch {
		case !header:
		case strings.HasPrefix(line, "@@"):
			header = false
		case strings.HasPrefix(line, "diff --git "):
			line = "diff --git a/" + path + " b/" + path + "\n"
		case strings.HasPrefix(line, "--- "):
			line = "--- " + from + "\n"
		case strings.HasPrefix(line, "+++ "):
			line = "+++ " + to + "\n"
		}
		b.WriteString(line)
	}
	return b.String(), nil
}
