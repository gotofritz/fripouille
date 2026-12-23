// Package gitx runs read-only git commands safely: never through a shell,
// always with a timeout, and with the repository config that could run a
// program (fsmonitor, the pager) turned off.
package gitx

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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

// Facts are what survey reports about a project's git state. A fact that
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
