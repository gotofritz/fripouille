package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
)

// onGitHub is what registration needs to open pull requests.
type onGitHub struct {
	opts pulls.Options
	cfg  config.Config
	// out gets a line for each pull request, as soon as it is there.
	out io.Writer
}

// lookUp finds out what GitHub has for p, a new or waiting project, and sets
// its status and its pull request. It returns false when p is not to be
// offered; else p has the components of the default branch.
func (g *registration) lookUp(ctx context.Context, name string, p *report.Project) (pulls.Start, bool, error) {
	if p.GitHub == "" {
		g.warnings = append(g.warnings, fmt.Sprintf("%s: %v, so it cannot have a pull request", name, pulls.ErrNoOrigin))
		return pulls.Start{}, false, nil
	}
	start, err := pulls.Find(ctx, g.gh.opts, p.Path)
	if err != nil {
		return start, false, g.fail(ctx, name, err)
	}
	if start.Open != "" {
		p.Status, g.waits[name] = scan.StatusWaiting, start.Open
		return start, false, nil
	}
	in, err := scan.LocateAt(ctx, p.Path, start.Head, g.gh.cfg, g.git, *g.hub)
	if err == nil {
		g.pullIt[name] = true
		g.hints = append(g.hints, fmt.Sprintf("%s: %s on GitHub has %s: run git pull in %s", name, start.Base, instance.FileName, p.Path))
		return start, false, nil
	}
	if !errors.Is(err, scan.ErrNoInstance) {
		return start, false, g.fail(ctx, name, err)
	}
	if p.Status == scan.StatusWaiting { // closed without merging
		p.Status = scan.StatusNew
		delete(g.waits, name)
		g.hub.Forget(p.Path)
	}
	p.Components = in.Components
	return start, true, nil
}

// open opens the pull request that registers p.
func (g *registration) open(ctx context.Context, name string, p *report.Project, start pulls.Start) error {
	pull, err := pulls.Open(ctx, g.gh.opts, pulls.Change{
		Start: start, Name: name, Dir: p.Path,
		Files:  map[string][]byte{instance.FileName: instance.New(functions(*p))},
		Branch: pulls.DiscoverPrefix,
		Title:  "chore: register this repository with frip",
		Body:   registrationBody(p.Components),
	})
	if err != nil {
		return g.fail(ctx, name, err)
	}
	p.Status, g.waits[name] = scan.StatusWaiting, pull.URL
	_, err = fmt.Fprintf(g.gh.out, "%s: opened %s, for you to merge\n", name, pull.URL)
	return err
}

// fail reports why a project is left as it is; the others go on, unless the
// user stopped frip.
func (g *registration) fail(ctx context.Context, name string, reason error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.failed = append(g.failed, name)
	_, err := fmt.Fprintf(g.gh.out, "%s: failed: %v\n", name, reason)
	return err
}

// waitingLines says what each waiting project waits for.
func (g *registration) waitingLines() []string {
	var out []string
	for name, url := range g.waits {
		if !g.pullIt[name] {
			out = append(out, fmt.Sprintf("waiting: %s: merge %s, then run git pull; if you closed it, run frip discover --pr", name, url))
		}
	}
	sort.Strings(out)
	return out
}

func registrationBody(comps map[string]report.Component) string {
	paths := make([]string, 0, len(comps))
	for p := range comps {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var list strings.Builder
	var unknown []string
	for _, p := range paths {
		fmt.Fprintf(&list, "- `%s`: %s\n", p, comps[p].Function)
		if comps[p].Function == stack.Unknown {
			unknown = append(unknown, "`"+p+"`")
		}
	}
	if len(paths) == 0 {
		return "Adds `" + instance.FileName + "`, so that frip manages this repository. frip found no components in it.\n"
	}
	body := "Adds `" + instance.FileName + "`, so that frip manages this repository. " +
		"It says what each component is for:\n\n" + list.String() +
		"\nfrip worked these out from file names, so check them before you merge.\n"
	if len(unknown) > 0 {
		body += "\nfrip could not work out " + strings.Join(unknown, ", ") + ": fill in the function on this branch. " +
			"It is one of " + strings.Join(stack.Functions(), ", ") + ".\n"
	}
	return body
}
