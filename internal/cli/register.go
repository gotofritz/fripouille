package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/scan"
)

// Choice is an answer about a new repository.
type Choice int

// The answers a prompter gives.
const (
	Skip Choice = iota
	Create
	Ignore
	Retry
)

// Prompter asks the user what to do with a new repository.
type Prompter interface {
	// Ask offers create, ignore or skip for a new project; pr says that
	// create opens a pull request.
	Ask(project string, components []string, pr bool) (Choice, error)
	// AskDirty offers retry or skip for a project with uncommitted changes.
	AskDirty(project string) (Choice, error)
	// AskUnignore asks whether to remove the ignored entry that matches
	// path; wildcard says the entry matches other folders too.
	AskUnignore(path, entry string, wildcard bool) (bool, error)
}

// terminalPrompter reads one answer per line; anything unclear is asked
// again, and end of input means skip.
type terminalPrompter struct {
	in  *bufio.Scanner
	out io.Writer
}

func newTerminalPrompter(in io.Reader, out io.Writer) Prompter {
	return &terminalPrompter{in: bufio.NewScanner(in), out: out}
}

func (p *terminalPrompter) Ask(project string, components []string, pr bool) (Choice, error) {
	list := "none"
	if len(components) > 0 {
		list = strings.Join(components, ", ")
	}
	where := ""
	if pr {
		where = " in a pull request"
	}
	q := fmt.Sprintf("%s is new (components: %s). [c]reate .fripouille.yml%s, [i]gnore, [s]kip? ", project, list, where)
	return p.ask(q, map[string]Choice{"c": Create, "create": Create, "i": Ignore, "ignore": Ignore})
}

func (p *terminalPrompter) AskDirty(project string) (Choice, error) {
	q := fmt.Sprintf("%s has uncommitted changes. Deal with them, then [r]etry, or [s]kip? ", project)
	return p.ask(q, map[string]Choice{"r": Retry, "retry": Retry})
}

func (p *terminalPrompter) AskUnignore(path, entry string, wildcard bool) (bool, error) {
	q := fmt.Sprintf("%s is ignored by %q in the hub. Stop ignoring it? [y/N] ", path, entry)
	if wildcard {
		q = fmt.Sprintf("%s is ignored by %q in the hub. Removing that entry also stops ignoring every other folder it matches. Stop ignoring it? [y/N] ", path, entry)
	}
	c, err := p.ask(q, map[string]Choice{"y": Create, "yes": Create})
	return c == Create, err
}

func (p *terminalPrompter) ask(question string, answers map[string]Choice) (Choice, error) {
	for {
		if _, err := fmt.Fprint(p.out, question); err != nil {
			return Skip, err
		}
		if !p.in.Scan() {
			return Skip, p.in.Err()
		}
		a := strings.ToLower(strings.TrimSpace(p.in.Text()))
		if c, ok := answers[a]; ok {
			return c, nil
		}
		if a == "" || a == "s" || a == "skip" {
			return Skip, nil
		}
	}
}

// isTerminal reports whether v is a character device, such as a terminal.
func isTerminal(v any) bool {
	f, ok := v.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&fs.ModeCharDevice != 0
}

// registration decides about new projects, records projects in the hub, and
// collects what to tell the user.
type registration struct {
	git      *gitx.Runner
	prompter Prompter // nil without a terminal
	mode     Choice   // Create, Ignore or Skip, from the flags, without a terminal
	hub      *hub.Hub
	warnings []string
	hints    []string
	created  []string // "name (path)"
	// gh is where to open pull requests; nil without --pr.
	gh *onGitHub
	// waits has the pull request each waiting project waits for, by name.
	waits map[string]string
	// pullIt are the projects whose file is on GitHub's default branch.
	pullIt map[string]bool
	failed []string
}

// unregistered returns the names of new projects and, with waiting, of those
// that wait for their pull request, sorted.
func unregistered(r report.Report, waiting bool) []string {
	var names []string
	for name, p := range r.ByProject {
		if p.Status == scan.StatusNew || waiting && p.Status == scan.StatusWaiting {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func (g *registration) run(ctx context.Context, r *report.Report) error {
	g.waits, g.pullIt = map[string]string{}, map[string]bool{}
	for name, p := range r.ByProject {
		if url := g.hub.PullOf(p.Path); url != "" && p.Status == scan.StatusNew {
			p.Status, g.waits[name] = scan.StatusWaiting, url
			r.ByProject[name] = p
		}
	}
	for _, name := range unregistered(*r, g.gh != nil) {
		p := r.ByProject[name]
		var start pulls.Start
		flags := "--create"
		if g.gh != nil {
			flags = "--create --pr"
			s, offer, err := g.lookUp(ctx, name, &p)
			if err != nil {
				return err
			}
			r.ByProject[name] = p
			if !offer {
				continue
			}
			start = s
		}
		choice := g.mode
		if g.prompter != nil {
			c, err := g.prompter.Ask(name, describe(p.Components, false), g.gh != nil)
			if err != nil {
				return err
			}
			choice = c
		} else if choice == Skip {
			g.hints = append(g.hints, fmt.Sprintf("new: %s (%s): register with frip discover %s, or leave out with frip discover --ignore", name, p.Path, flags))
		}
		switch choice {
		case Create:
			if g.gh != nil {
				if err := g.open(ctx, name, &p, start); err != nil {
					return err
				}
				r.ByProject[name] = p
				continue
			}
			ok, err := g.create(ctx, name, p)
			if err != nil {
				return err
			}
			if ok {
				p.Status = scan.StatusCreated
				r.ByProject[name] = p
				g.created = append(g.created, fmt.Sprintf("%s (%s)", name, p.Path))
			}
		case Ignore:
			g.hub.Ignore(p.Path)
			delete(r.ByProject, name)
		}
	}
	for name, p := range r.ByProject {
		if p.Status != scan.StatusNew {
			if p.Status != scan.StatusWaiting && g.hub.PullOf(p.Path) != "" {
				g.hub.Forget(p.Path) // under any name, with its pull request
			}
			g.hub.Instances[name] = hub.Instance{Path: p.Path, GitHub: p.GitHub, Pull: g.waits[name]}
		}
	}
	return nil
}

// create writes a project's .fripouille.yml unless it has uncommitted
// changes; it reports whether the file was written.
func (g *registration) create(ctx context.Context, name string, p report.Project) (bool, error) {
	if _, err := os.Stat(filepath.Join(p.Path, ".git")); err == nil && g.git.Available() {
		for {
			dirty, err := g.git.Dirty(ctx, p.Path)
			if err != nil {
				g.warnings = append(g.warnings, fmt.Sprintf("%s: cannot check for uncommitted changes, not created: %v", name, err))
				return false, nil
			}
			if !dirty {
				break
			}
			if g.prompter == nil {
				g.warnings = append(g.warnings, fmt.Sprintf("%s has uncommitted changes: .fripouille.yml not created", name))
				return false, nil
			}
			c, err := g.prompter.AskDirty(name)
			if err != nil {
				return false, err
			}
			if c != Retry {
				return false, nil
			}
		}
	}
	if err := instance.Write(p.Path, tagsOf(p)); err != nil {
		g.warnings = append(g.warnings, fmt.Sprintf("%s: %v", name, err))
		return false, nil
	}
	return true, nil
}

// tagsOf gives the tags of each of p's components.
func tagsOf(p report.Project) map[string][]string {
	out := map[string][]string{}
	for path, c := range p.Components {
		out[path] = c.Tags
	}
	return out
}

// missingInstances warns about hub instances whose path is gone.
func missingInstances(h hub.Hub) []string {
	var out []string
	for name, in := range h.Instances {
		if _, err := os.Stat(in.Path); errors.Is(err, fs.ErrNotExist) {
			out = append(out, fmt.Sprintf("hub instance %s is missing: %s no longer exists", name, in.Path))
		}
	}
	sort.Strings(out)
	return out
}

// describe lists components as "path (tag, tag)", sorted; declaredOnly
// keeps only those with declared tags.
func describe(comps map[string]report.Component, declaredOnly bool) []string {
	var out []string
	for path, c := range comps {
		if declaredOnly && c.TagsDeclared == nil {
			continue
		}
		out = append(out, fmt.Sprintf("%s (%s)", path, tagList(c)))
	}
	sort.Strings(out)
	return out
}

// tagList is what people read of c's tags.
func tagList(c report.Component) string {
	if len(c.Tags) == 0 {
		return "no tags"
	}
	return strings.Join(c.Tags, ", ")
}

// summaries gives one line per known project with its declared components.
func summaries(r report.Report) []string {
	var out []string
	for name, p := range r.ByProject {
		if p.Status != scan.StatusKnown {
			continue
		}
		list := describe(p.Components, true)
		if len(list) == 0 {
			list = []string{"no components declared"}
		}
		out = append(out, fmt.Sprintf("known: %s: %s", name, strings.Join(list, ", ")))
	}
	sort.Strings(out)
	return out
}
