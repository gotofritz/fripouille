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
	// Component is the path of the only component to set up; "" means all.
	Component string
	// Strand is the strand to set up; nil means every one, without the units
	// that need something outside the repository.
	Strand strand.Strand
	// Unit is the only unit to set up; "" means all of the strand's.
	Unit   string
	Config config.Config
	Git    *gitx.Runner
	Store  *store.Store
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
	// Brief is what the pull request would do, in a few words.
	Brief string
	Steps []Step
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

	// NotNeeded is true for a plan that DoWithout made.
	NotNeeded bool

	// without does without the units instead; nil when there is none to add.
	without      *Step
	withoutBrief string
}

// DoWithout is the plan to record, in a pull request, that the repository does
// without the units p would add. It is false when p would add none.
func (p Plan) DoWithout() (Plan, bool) {
	if p.without == nil {
		return Plan{}, false
	}
	return Plan{Subject: p.Subject, Brief: p.withoutBrief, Steps: []Step{*p.without}, NotNeeded: true}, true
}

// Step is one change.
type Step struct {
	// Text says what it does: "set the variable X".
	Text string
	// Details are lines about it.
	Details []string
	// changed are the files it replaces or removes.
	changed []string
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

// MakeAll plans the setup of opts.Strand in every instance under opts.Root, with
// pull requests. It skips an instance that needs the user for more than an
// answer to the plan.
func MakeAll(ctx context.Context, opts Options) ([]Plan, error) {
	switch {
	case opts.Strand == nil && opts.Component != "":
		return nil, errOneStrand
	case opts.Component != "" && !strand.RepositoryWide(opts.Strand):
		return nil, errors.New("--component is for one repository: run it there, without --all")
	case opts.Component != "":
		return nil, wholeRepository(opts.Strand.Name() + " strand")
	}
	h, err := opts.Store.Hub()
	if err != nil {
		return nil, err
	}
	// What would stop every instance stops here instead.
	var names []string
	if opts.Strand != nil {
		if names, err = asked(opts, h); err != nil {
			return nil, err
		}
	}
	if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
		return nil, err
	}
	if slices.ContainsFunc(names, func(n string) bool { return needsOutside(opts.Strand, n) && stored(opts.Strand, n, h) }) {
		client, err := opts.Outside.HCP()
		if err != nil {
			return nil, err
		}
		opts.Outside.HCP = func() (HCP, error) { return client, nil }
	}
	opts.Outside.Pick = nil
	again := command(opts.Strand)
	if opts.Unit != "" {
		again += " " + opts.Unit
	}

	var plans []Plan
	for _, name := range h.Under(opts.Root) {
		dir := filepath.Clean(h.Instances[name].Path)
		p, err := fromGitHub(ctx, opts, h, dir)
		if p.Subject == "" {
			p.Subject = name
		}
		there := fmt.Sprintf("run %s --pr in %s", again, dir)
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
		if len(p.Steps)+len(p.Leave) == 0 {
			p.Notes = nil // the same ones for every instance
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
	if opts.Strand == nil {
		return makeEvery(ctx, opts, h, in, start)
	}
	names, err := asked(opts, h)
	if err != nil {
		return Plan{}, err
	}
	f := newFilesPlanner(opts, h, in, start, names)
	f.inst, _ = instance.Parse([]byte(f.read(ctx, instance.FileName)))
	wide := strand.RepositoryWide(opts.Strand)
	named := path.Clean(filepath.ToSlash(opts.Component)) // "." also when empty
	switch {
	case opts.Unit != "" && !wide && strand.OfRepository(opts.Strand, opts.Unit):
		if named != "." {
			return Plan{}, wholeRepository(strand.UnitKey(opts.Strand, opts.Unit))
		}
	case !wide && opts.Component != "":
		comp, err := in.Component(opts.Component, in.Dir)
		if err != nil {
			return Plan{}, err
		}
		f.comps = []string{comp}
	case wide && named != ".":
		return Plan{}, wholeRepository(opts.Strand.Name() + " strand")
	}

	p := Plan{Subject: in.Name}
	if (wide || opts.Unit != "") && !slices.ContainsFunc(f.comps, func(comp string) bool {
		return slices.ContainsFunc(f.names, func(n string) bool { return !f.notNeeded(comp, n) })
	}) && len(f.names) > 0 {
		keys := make([]string, 0, len(f.names))
		for _, n := range f.names {
			keys = append(keys, strand.UnitKey(opts.Strand, n))
		}
		return Plan{}, refuse("%s is under not_needed in %s: take it out first", and(keys), instance.FileName)
	}

	var settings *strand.Settings
	switch out := opts.Outside; {
	case slices.ContainsFunc(f.names, func(n string) bool { return needsOutside(opts.Strand, n) && !f.notNeeded(".", n) }):
		if in.GitHub == "" {
			return Plan{}, fmt.Errorf("%s has no origin on GitHub", in.Name)
		}
		p.Subject = in.GitHub
		if settings, err = planOutside(ctx, opts, in.GitHub, &p); err != nil {
			return Plan{}, err
		}
	case out.Renew || out.Org != "" || out.Workspace != "":
		return Plan{}, errors.New("--renew, --org and --workspace are for github/settings, which is not set up here")
	}
	if err := f.fill(ctx, &p, settings); err != nil {
		return p, err
	}
	err = f.plan(ctx, &p)
	return p, err
}

// newFilesPlanner is the planner for the units called names of opts.Strand, in
// all the components that can have them.
func newFilesPlanner(opts Options, h hub.Hub, in scan.Located, start *pulls.Start, names []string) filesPlanner {
	f := filesPlanner{opts: opts, uz: opts.Strand.(strand.Unitizer), hub: h, in: in, from: start, comps: []string{"."}}
	if !strand.RepositoryWide(opts.Strand) && (opts.Unit == "" || !strand.OfRepository(opts.Strand, opts.Unit)) {
		// A folder comes before those in it.
		for _, comp := range sortedKeys(in.Components) {
			if comp != "." {
				f.comps = append(f.comps, comp)
			}
		}
	}
	for _, name := range names {
		if stored(opts.Strand, name, h) {
			f.names = append(f.names, name)
		} else {
			f.notStored = append(f.notStored, name)
		}
	}
	return f
}

// asked are the names of the units to set up, whatever the instance: the one
// the user named, or all the strand can have. The store must have one of them.
func asked(opts Options, h hub.Hub) ([]string, error) {
	uz, ok := opts.Strand.(strand.Unitizer)
	if !ok {
		return nil, fmt.Errorf("the %s strand has nothing to set up", opts.Strand.Name())
	}
	names := uz.UnitNames(stack.Languages())
	if opts.Unit != "" {
		if !slices.Contains(names, opts.Unit) {
			return nil, errors.New(uz.NotUnit(opts.Unit, stack.Languages()))
		}
		names = []string{opts.Unit}
	}
	if slices.ContainsFunc(names, func(n string) bool { return stored(opts.Strand, n, h) }) {
		return names, nil
	}
	last := names[len(names)-1]
	if len(names) == 1 {
		return nil, errors.New(notStored(opts.Strand, last))
	}
	return nil, fmt.Errorf("the store has no unit of the %s strand: adopt one first, such as with %s in a repository that has it", opts.Strand.Name(), adoptCommand(opts.Strand, last, "."))
}

// stored reports whether the store has a version of s's unit called name, or
// frip works the unit out without one.
func stored(s strand.Strand, name string, h hub.Hub) bool {
	return strand.Computed(s, name) || h.Units[strand.UnitKey(s, name)].Latest() > 0
}

func notStored(s strand.Strand, name string) string {
	return fmt.Sprintf("the store has no %s: run %s in a repository that has it", strand.UnitKey(s, name), adoptCommand(s, name, "."))
}

// needsOutside reports whether s's unit called name needs something outside
// the repository.
func needsOutside(s strand.Strand, name string) bool {
	n, ok := s.(strand.Needer)
	if !ok {
		return false
	}
	_, needs := n.Needs(name)
	return needs
}

// command is how the user sets s up; nil is every strand.
func command(s strand.Strand) string {
	if s == nil {
		return "frip setup"
	}
	return "frip setup " + s.Name()
}

var errOneStrand = errors.New("--component is for one strand: name it, as in frip setup make --component ui")

func wholeRepository(what string) error {
	return fmt.Errorf("the %s belongs to the whole repository: leave --component out", what)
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
