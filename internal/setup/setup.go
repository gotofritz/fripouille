// Package setup gives a repository a strand: it plans what is missing, as
// steps the user can agree to, and carries them out.
package setup

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// GitHub is what setup asks GitHub about a repository ("owner/name").
type GitHub interface {
	Repository(ctx context.Context, repo string) (ghx.Repository, error)
	BranchRulesets(ctx context.Context, repo string) ([]ghx.Ruleset, error)
	VariableValues(ctx context.Context, repo string) (map[string]string, error)
	Secrets(ctx context.Context, repo string) ([]string, error)
}

// GitHubWriter is what setup changes there.
type GitHubWriter interface {
	SetVariable(ctx context.Context, repo, name, value string) error
	SetSecret(ctx context.Context, repo, name, value string) error
	// AskSecret has the user give the secret, without frip seeing it.
	AskSecret(ctx context.Context, repo, name string) error
}

// HCP is what setup asks and changes in HCP Terraform.
type HCP interface {
	Organizations(ctx context.Context) ([]string, error)
	Workspace(ctx context.Context, org, name string) (*hcp.Workspace, error)
	CreateWorkspace(ctx context.Context, org, name string) error
	UseLocalMode(ctx context.Context, id string) error
	CreateToken(ctx context.Context, description string, expires time.Time) (id, token string, err error)
	DeleteToken(ctx context.Context, id string) error
}

// Options configures Make.
type Options struct {
	// Cwd is the working folder; it must be inside an instance.
	Cwd string
	// Component is the component's path; "" means the one holding Cwd.
	Component string
	Strand    strand.Strand
	Config    config.Config
	Git       *gitx.Runner
	Store     *store.Store
	// Outside is used only for a strand that needs something on GitHub.
	Outside Outside
}

// Outside is what reaches beyond the repository, and how the user wants it.
type Outside struct {
	GitHub GitHub
	Writer GitHubWriter
	// HCP logs in to HCP Terraform.
	HCP func() (HCP, error)
	// Org and Workspace are the names the user gave, or "".
	Org, Workspace string
	// Renew replaces the tokens that are there.
	Renew bool
	// Pick asks the user for one of names; nil when there is no one to ask.
	Pick func(question string, names []string) (string, error)
	// Open shows a page in the browser, if it can.
	Open func(url string)
	Now  func() time.Time
}

// Plan is what setup would do. Making it changes nothing.
type Plan struct {
	// Subject is the repository: "owner/name", or the instance's name.
	Subject string
	Steps   []Step
	// Leave are the things for the user to do by hand.
	Leave []Manual
	// Notes say what was left alone, and why.
	Notes []string
	// Asks is true when a step needs the user at the terminal.
	Asks bool
}

// Step is one change.
type Step struct {
	// Text says what it does: "set the variable X".
	Text string
	// Details are lines about it.
	Details []string
	// do makes the change, and returns what there is to say about it.
	do func(ctx context.Context, say func(string)) (string, error)
}

// Manual is text for the user to put somewhere, and where.
type Manual struct {
	Title, Text string
}

// Make plans the setup of opts.Strand.
func Make(ctx context.Context, opts Options) (Plan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	in, err := scan.Locate(ctx, opts.Cwd, opts.Config, opts.Git, h)
	if err != nil {
		return Plan{}, err
	}
	uz, ok := opts.Strand.(strand.Unitizer)
	if !ok {
		return Plan{}, fmt.Errorf("the %s strand has nothing to set up", opts.Strand.Name())
	}
	if clean, err := opts.Git.PathClean(ctx, in.Dir, instance.FileName); err != nil {
		return Plan{}, err
	} else if !clean {
		return Plan{}, fmt.Errorf("%s has changes that are not committed: commit it first", instance.FileName)
	}
	inst, _ := instance.Load(in.Dir)
	f := filesPlanner{opts: opts, uz: uz, hub: h, in: in, inst: inst, comp: "."}
	p := Plan{Subject: in.Name}
	if !strand.RepositoryWide(opts.Strand) {
		if f.comp, err = in.Component(opts.Component, opts.Cwd); err != nil {
			return Plan{}, err
		}
		err = f.plan(ctx, &p, nil)
		return p, err
	}

	if opts.Component != "" && path.Clean(filepath.ToSlash(opts.Component)) != "." {
		return Plan{}, fmt.Errorf("the %s strand belongs to the whole repository: leave --component out", opts.Strand.Name())
	}
	for _, name := range uz.UnitNames(stack.Languages()) {
		key := strand.UnitKey(opts.Strand, name)
		if slices.Contains(inst.NotNeeded["."], key) {
			return Plan{}, fmt.Errorf("%s is under not_needed in %s: take it out first", key, instance.FileName)
		}
		if h.Units[key].Latest() == 0 {
			return Plan{}, fmt.Errorf("the store has no %s: run %s in a repository that has it", key, adoptCommand(opts.Strand, name, "."))
		}
	}
	if in.GitHub == "" {
		return Plan{}, fmt.Errorf("%s has no origin on GitHub", in.Name)
	}
	p.Subject = in.GitHub
	settings, err := planOutside(ctx, opts, in.GitHub, &p)
	if err != nil {
		return Plan{}, err
	}
	err = f.plan(ctx, &p, settings)
	return p, err
}

func adoptCommand(s strand.Strand, unit, comp string) string {
	cmd := "frip adopt " + s.Name() + " " + unit
	if comp != "." {
		cmd += " --component " + comp
	}
	return cmd
}

// Apply carries p's steps out in order, telling say what each one did. It
// stops at the first that fails.
func Apply(ctx context.Context, p Plan, say func(string)) error {
	var done []string
	for _, s := range p.Steps {
		result, err := s.do(ctx, say)
		if err != nil {
			err = fmt.Errorf("could not %s: %w", s.Text, err)
			if len(done) > 0 {
				err = fmt.Errorf("%w\ndone before that: %s", err, strings.Join(done, "; "))
			}
			return errors.Join(err, errors.New("run the same command again to do the rest"))
		}
		done = append(done, s.Text)
		if result != "" {
			say(result)
		}
	}
	return nil
}
