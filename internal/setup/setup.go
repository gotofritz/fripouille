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
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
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
	// Cwd is the working folder. For Make it must be inside an instance.
	Cwd string
	// Component is the component's path; "" means the one holding Cwd.
	Component string
	Strand    strand.Strand
	Config    config.Config
	Git       *gitx.Runner
	Store     *store.Store
	// Outside is used only for a strand that needs something on GitHub.
	Outside Outside
	// Pulls opens a pull request that starts from the default branch on
	// GitHub, instead of making a local branch. Nil without pull requests.
	Pulls *pulls.Options
	// Root is the folder whose instances MakeAll covers.
	Root string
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

	// Skipped is why nothing is planned here although something may be
	// missing, and Err why MakeAll could not plan. Both only with pull
	// requests.
	Skipped string
	Err     error
}

// Step is one change.
type Step struct {
	// Text says what it does: "set the variable X".
	Text string
	// Details are lines about it.
	Details []string
	// do makes the change, and returns what there is to say about it.
	do func(ctx context.Context, say func(string)) (string, error)
	// open does it instead for the step that opens a pull request.
	open func(ctx context.Context) (pulls.Pull, error)
}

// Manual is text for the user to put somewhere, and where.
type Manual struct {
	Title, Text string
}

// Make plans the setup of opts.Strand in the instance holding opts.Cwd.
func Make(ctx context.Context, opts Options) (Plan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	if opts.Pulls != nil {
		dir, ok := instance.Find(opts.Cwd)
		if !ok {
			return Plan{}, scan.NotInside(opts.Cwd)
		}
		if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
			return Plan{}, err
		}
		return fromGitHub(ctx, opts, h, dir)
	}
	in, err := scan.Locate(ctx, opts.Cwd, opts.Config, opts.Git, h)
	if err != nil {
		return Plan{}, err
	}
	if clean, err := opts.Git.PathClean(ctx, in.Dir, instance.FileName); err != nil {
		return Plan{}, err
	} else if !clean {
		return Plan{}, fmt.Errorf("%s has changes that are not committed: commit it first", instance.FileName)
	}
	return makeIn(ctx, opts, h, in, nil)
}

// MakeAll plans the setup of a strand that belongs to the whole repository in
// every instance under opts.Root, with pull requests. It skips an instance
// that needs the user for more than an answer to the plan.
func MakeAll(ctx context.Context, opts Options) ([]Plan, error) {
	name := opts.Strand.Name()
	switch {
	case !strand.RepositoryWide(opts.Strand):
		return nil, fmt.Errorf("the %s strand is set up in one repository at a time: run frip setup %s --pr in it", name, name)
	case opts.Component != "":
		return nil, wholeRepository(opts.Strand)
	}
	h, err := opts.Store.Hub()
	if err != nil {
		return nil, err
	}
	// What would stop every instance stops here instead.
	if err := inStore(opts.Strand, h); err != nil {
		return nil, err
	}
	if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
		return nil, err
	}
	client, err := opts.Outside.HCP()
	if err != nil {
		return nil, err
	}
	opts.Outside.HCP = func() (HCP, error) { return client, nil }
	opts.Outside.Pick = nil

	var plans []Plan
	for _, name := range h.Under(opts.Root) {
		dir := filepath.Clean(h.Instances[name].Path)
		p, err := fromGitHub(ctx, opts, h, dir)
		if p.Subject == "" {
			p.Subject = name
		}
		there := fmt.Sprintf("run frip setup %s --pr in %s", opts.Strand.Name(), dir)
		var no refusal
		switch {
		case errors.As(err, &no) && no.choice:
			p.Skipped = no.Error() + ": " + there
		case errors.As(err, &no):
			p.Skipped = no.Error()
		case err != nil:
			p.Err = err
		case slices.ContainsFunc(p.Steps, func(s Step) bool { return s.open == nil }):
			p.Skipped = "it lacks something outside the repository, such as a token: " + there
		}
		if p.Skipped != "" || p.Err != nil {
			p = Plan{Subject: p.Subject, Skipped: p.Skipped, Err: p.Err}
		}
		plans = append(plans, p)
	}
	return plans, ctx.Err()
}

// refusal is an error that is about one instance, and not a failure. choice
// is true when the user can settle it by running setup there.
type refusal struct {
	error
	choice bool
}

func refuse(format string, args ...any) error {
	return refusal{error: fmt.Errorf(format, args...)}
}

// fromGitHub plans for the instance at dir from its default branch on GitHub.
// The plan has the repository's name also when there is an error.
func fromGitHub(ctx context.Context, opts Options, h hub.Hub, dir string) (Plan, error) {
	start, err := pulls.Find(ctx, *opts.Pulls, dir)
	p := Plan{Subject: start.Repo}
	switch {
	case errors.Is(err, pulls.ErrNoOrigin):
		return p, refuse("%s: %w", h.NameOf(dir), err)
	case err != nil:
		return p, err
	case start.Open != "":
		p.Skipped = "a pull request from frip is still open: " + start.Open
		return p, nil
	}
	in, err := scan.LocateAt(ctx, dir, start.Head, opts.Config, opts.Git, h)
	if errors.Is(err, scan.ErrNoInstance) {
		return p, refuse("%s of %s on GitHub has no %s: commit and push it first", start.Base, start.Repo, instance.FileName)
	} else if err != nil {
		return p, err
	}
	in.GitHub = start.Repo // the origin may still have an older name
	planned, err := makeIn(ctx, opts, h, in, &start)
	planned.Subject = start.Repo
	return planned, err
}

// makeIn plans for the instance in. start is where its pull request starts
// from, nil for a local branch.
func makeIn(ctx context.Context, opts Options, h hub.Hub, in scan.Located, start *pulls.Start) (Plan, error) {
	uz, ok := opts.Strand.(strand.Unitizer)
	if !ok {
		return Plan{}, fmt.Errorf("the %s strand has nothing to set up", opts.Strand.Name())
	}
	f := filesPlanner{opts: opts, uz: uz, hub: h, in: in, from: start, comp: "."}
	f.inst, _ = instance.Parse([]byte(f.read(ctx, instance.FileName)))
	p := Plan{Subject: in.Name}
	if !strand.RepositoryWide(opts.Strand) {
		var err error
		if f.comp, err = in.Component(opts.Component, opts.Cwd); err != nil {
			return Plan{}, err
		}
		err = f.plan(ctx, &p, nil)
		return p, err
	}

	if opts.Component != "" && path.Clean(filepath.ToSlash(opts.Component)) != "." {
		return Plan{}, wholeRepository(opts.Strand)
	}
	for _, name := range uz.UnitNames(stack.Languages()) {
		if key := strand.UnitKey(opts.Strand, name); slices.Contains(f.inst.NotNeeded["."], key) {
			return Plan{}, refuse("%s is under not_needed in %s: take it out first", key, instance.FileName)
		}
	}
	if err := inStore(opts.Strand, h); err != nil {
		return Plan{}, err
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

func wholeRepository(s strand.Strand) error {
	return fmt.Errorf("the %s strand belongs to the whole repository: leave --component out", s.Name())
}

// inStore returns why the store cannot give a repository all of s.
func inStore(s strand.Strand, h hub.Hub) error {
	uz, ok := s.(strand.Unitizer)
	if !ok {
		return nil
	}
	for _, name := range uz.UnitNames(stack.Languages()) {
		if key := strand.UnitKey(s, name); h.Units[key].Latest() == 0 {
			return fmt.Errorf("the store has no %s: run %s in a repository that has it", key, adoptCommand(s, name, "."))
		}
	}
	return nil
}

func adoptCommand(s strand.Strand, unit, comp string) string {
	cmd := "frip adopt " + s.Name() + " " + unit
	if comp != "." {
		cmd += " --component " + comp
	}
	return cmd
}

// Apply carries p's steps out in order, telling say what each one did. It
// stops at the first that fails. It returns the pull request it opened, if any.
func Apply(ctx context.Context, p Plan, say func(string)) (*pulls.Pull, error) {
	var done []string
	var opened *pulls.Pull
	for _, s := range p.Steps {
		var result string
		var err error
		if s.open != nil {
			var pull pulls.Pull
			if pull, err = s.open(ctx); err == nil {
				opened, result = &pull, "opened "+pull.URL
			}
		} else {
			result, err = s.do(ctx, say)
		}
		if err != nil {
			err = fmt.Errorf("could not %s: %w", s.Text, err)
			if len(done) > 0 {
				err = fmt.Errorf("%w\ndone before that: %s", err, strings.Join(done, "; "))
			}
			if s.open == nil { // a pushed branch may only lack its pull request
				err = errors.Join(err, errors.New("run the same command again to do the rest"))
			}
			return nil, err
		}
		done = append(done, s.Text)
		if result != "" {
			say(result)
		}
	}
	return opened, nil
}
