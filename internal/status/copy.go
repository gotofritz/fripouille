package status

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
)

// Copy compares what is checked out with the default branch on GitHub.
type Copy struct {
	State         string `yaml:"state" json:"state"`
	DefaultBranch string `yaml:"default_branch,omitempty" json:"default_branch,omitempty"`
	// Branch is the one checked out, "" when there is none.
	Branch string `yaml:"branch,omitempty" json:"branch,omitempty"`
}

// Copy states.
const (
	CopyCurrent   = "current"
	CopyBehind    = "behind"
	CopyUnchecked = "unchecked"
)

// Behind is the number of copies that are behind GitHub.
func (r Report) Behind() int {
	n := 0
	for _, in := range r.ByInstance {
		if in.Copy != nil && in.Copy.State == CopyBehind {
			n++
		}
	}
	return n
}

// issue says that the copy is behind GitHub, "" when it is not.
func (c *Copy) issue() string {
	if c == nil || c.State != CopyBehind {
		return ""
	}
	text := fmt.Sprintf("behind GitHub: %s has newer commits", c.DefaultBranch)
	switch c.Branch {
	case c.DefaultBranch:
		return text
	case "":
		return text + ", and no branch is checked out"
	}
	return fmt.Sprintf("%s, and %s is checked out", text, c.Branch)
}

// checkCopies sets Copy on every instance with an origin on GitHub, asking
// about all of them at the same time. branches are those checked out. It
// returns the instances that could not be checked, by reason.
func checkCopies(ctx context.Context, gh GitHub, git *gitx.Runner, insts map[string]Instance, branches map[string]string) map[string][]string {
	var wg sync.WaitGroup
	var mu sync.Mutex // guards the maps
	failed := map[string][]string{}
	for name, in := range maps.Clone(insts) {
		if in.GitHub == "" {
			continue
		}
		wg.Go(func() {
			c, err := checkCopy(ctx, gh, git, in)
			c.Branch = branches[name]
			in.Copy = &c
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed[err.Error()] = append(failed[err.Error()], name)
			}
			insts[name] = in
		})
	}
	wg.Wait()
	return failed
}

func checkCopy(ctx context.Context, gh GitHub, git *gitx.Runner, in Instance) (Copy, error) {
	out := Copy{State: CopyUnchecked}
	repo, err := gh.Repository(ctx, in.GitHub)
	if err != nil {
		return out, err
	}
	out.DefaultBranch = repo.DefaultBranch
	latest, err := gh.LatestCommit(ctx, in.GitHub, repo.DefaultBranch)
	if err != nil {
		return out, err
	}
	has, err := git.HeadIncludes(ctx, in.Path, latest)
	switch {
	case err != nil:
		return out, err
	case has:
		out.State = CopyCurrent
	default:
		out.State = CopyBehind
	}
	return out, nil
}

// uncheckedWarnings is one warning for each reason that kept copies or
// setups from being checked.
func uncheckedWarnings(copies, setups map[string][]string) []string {
	reasons := maps.Clone(setups)
	maps.Copy(reasons, copies)
	var out []string
	for _, reason := range sortedKeys(reasons) {
		text := "%s not checked with GitHub: %s"
		if len(copies[reason]) == 0 {
			text = "GitHub setup of %s not checked: %s"
		}
		names := slices.Concat(copies[reason], setups[reason])
		slices.Sort(names)
		out = append(out, fmt.Sprintf(text, strings.Join(slices.Compact(names), ", "), reason))
	}
	return out
}

// rememberRepository asks about each repository's settings once.
type rememberRepository struct {
	GitHub

	mu    sync.Mutex
	asked map[string]func() (ghx.Repository, error)
}

func (r *rememberRepository) Repository(ctx context.Context, repo string) (ghx.Repository, error) {
	r.mu.Lock()
	ask := r.asked[repo]
	if ask == nil {
		ask = sync.OnceValues(func() (ghx.Repository, error) { return r.GitHub.Repository(ctx, repo) })
		r.asked[repo] = ask
	}
	r.mu.Unlock()
	return ask()
}
