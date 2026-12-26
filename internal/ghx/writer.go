package ghx

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// Writer sets a repository's Actions variables and secrets, opens pull
// requests and lets them merge, and can do nothing else.
type Writer struct {
	r *Runner
}

// NewWriter returns a Writer using r's gh and timeout.
func NewWriter(r *Runner) *Writer { return &Writer{r: r} }

// errNotSaved is all frip knows when gh, talking to the user itself, fails.
var errNotSaved = errors.New("gh did not save it")

// SetVariable creates or changes a variable of repo ("owner/name").
func (w *Writer) SetVariable(ctx context.Context, repo, name, value string) error {
	return w.set(ctx, "", "variable", "set", name, "--repo", "github.com/"+repo, "--body="+value)
}

// SetSecret creates or changes a secret. gh gets value on its standard
// input, so it is in no argument and no error.
func (w *Writer) SetSecret(ctx context.Context, repo, name, value string) error {
	return w.set(ctx, value, "secret", "set", name, "--repo", "github.com/"+repo)
}

func (w *Writer) set(ctx context.Context, stdin string, args ...string) error {
	if _, err := w.call(ctx, stdin, args...); err != nil {
		return cause(err)
	}
	return nil
}

func (w *Writer) call(ctx context.Context, stdin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, w.r.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, w.r.Bin, args...)
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1", "GH_FORCE_TTY=", "CLICOLOR_FORCE=")
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

// AskSecret lets gh itself ask the user for a secret on the terminal, so
// that it never passes through frip. It waits as long as the user does.
func (w *Writer) AskSecret(ctx context.Context, repo, name string, in io.Reader, out io.Writer) error {
	cmd := exec.CommandContext(ctx, w.r.Bin, "secret", "set", name, "--repo", "github.com/"+repo)
	cmd.Env = append(os.Environ(), "GH_NO_UPDATE_NOTIFIER=1")
	cmd.Env = slices.DeleteFunc(cmd.Env, func(v string) bool { return strings.HasPrefix(v, "GH_PROMPT_DISABLED=") })
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, out
	switch err := cmd.Run(); {
	case errors.Is(err, exec.ErrNotFound):
		return errMissing
	case err != nil:
		return errNotSaved
	}
	return nil
}
