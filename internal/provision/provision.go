// Package provision gives one repository its settings on GitHub: the unit
// github/settings with its first files, and what the unit needs in HCP Terraform
// and on GitHub. It plans what is missing, as steps the user can agree to, and
// carries them out.
package provision

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/store"
	"github.com/gotofritz/fripouille/internal/strand"
)

// GitHub is what provision asks GitHub about a repository ("owner/name").
type GitHub interface {
	Repository(ctx context.Context, repo string) (ghx.Repository, error)
	BranchRulesets(ctx context.Context, repo string) ([]ghx.Ruleset, error)
	VariableValues(ctx context.Context, repo string) (map[string]string, error)
	Secrets(ctx context.Context, repo string) ([]string, error)
}

// GitHubWriter is what provision changes there.
type GitHubWriter interface {
	SetVariable(ctx context.Context, repo, name, value string) error
	SetSecret(ctx context.Context, repo, name, value string) error
	// AskSecret has the user give the secret, without frip seeing it.
	AskSecret(ctx context.Context, repo, name string) error
}

// HCP is what provision asks and changes in HCP Terraform.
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
	// Cwd is the working folder, inside the instance.
	Cwd     string
	Config  config.Config
	Git     *gitx.Runner
	Store   *store.Store
	Outside Outside
	// Pulls opens a pull request that starts from the default branch on
	// GitHub, instead of making a local branch. Nil without pull requests.
	Pulls *pulls.Options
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

// Plan is what provision would do. Making it changes nothing.
type Plan struct {
	// Repo is the repository, "owner/name".
	Repo  string
	Steps []Step
	// Leave are the things for the user to do by hand.
	Leave []add.Manual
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
	// open does it instead for the step that opens a pull request.
	open func(ctx context.Context) (pulls.Pull, error)
}

// Make plans what the instance holding opts.Cwd lacks.
func Make(ctx context.Context, opts Options) (Plan, error) {
	h, err := opts.Store.Hub()
	if err != nil {
		return Plan{}, err
	}
	dir, ok := instance.Find(opts.Cwd)
	if !ok {
		return Plan{}, fmt.Errorf("%w: run frip provision in the repository that needs its settings", scan.NotInside(opts.Cwd))
	}
	if h.Units[add.SettingsKey].Latest() == 0 {
		return Plan{}, fmt.Errorf("the store has no %s: run frip adopt github settings in a repository that has it", add.SettingsKey)
	}
	start, err := startOf(ctx, opts, h, dir)
	if err != nil {
		return Plan{}, err
	}
	in, err := scan.LocateAt(ctx, dir, start.Head, opts.Config, opts.Git, h)
	if errors.Is(err, scan.ErrNoInstance) {
		if opts.Pulls != nil {
			return Plan{}, fmt.Errorf("%s of %s on GitHub has no %s: commit and push it first", start.Base, start.Repo, instance.FileName)
		}
		return Plan{}, fmt.Errorf("the last commit has no %s: commit it first", instance.FileName)
	} else if err != nil {
		return Plan{}, err
	}
	yml, err := opts.Git.FileAt(ctx, dir, start.Head, instance.FileName)
	if err != nil {
		return Plan{}, err
	}
	if file, _ := instance.Parse(yml); slices.Contains(file.NotNeeded["."], add.SettingsKey) {
		return Plan{}, fmt.Errorf("%s is under not_needed in %s: take it out first", add.SettingsKey, instance.FileName)
	}
	p := Plan{Repo: start.Repo}
	settings, err := planOutside(ctx, opts, start.Repo, &p)
	if err != nil {
		return Plan{}, err
	}
	return p, planFiles(ctx, opts, h, in, start, settings, &p)
}

// startOf is the commit that the files go on top of: the newest one of the
// default branch on GitHub with pull requests, and else the head commit.
func startOf(ctx context.Context, opts Options, h hub.Hub, dir string) (pulls.Start, error) {
	if opts.Pulls != nil {
		if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
			return pulls.Start{}, err
		}
		start, err := pulls.Find(ctx, *opts.Pulls, dir)
		if err == nil && start.Open != "" {
			err = fmt.Errorf("a pull request from frip is still open, so merge or close it first: %s", start.Open)
		} else if errors.Is(err, pulls.ErrNoOrigin) {
			err = notOnGitHub(h.NameOf(dir))
		}
		return start, err
	}
	start := pulls.Start{Repo: opts.Git.Facts(ctx, dir).GitHub}
	if start.Repo == "" {
		return start, notOnGitHub(h.NameOf(dir))
	}
	if clean, err := opts.Git.PathClean(ctx, dir, instance.FileName); err != nil {
		return start, err
	} else if !clean {
		return start, fmt.Errorf("%s has changes that are not committed: commit it first", instance.FileName)
	}
	head, err := opts.Git.Run(ctx, dir, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return start, fmt.Errorf("%s has no commit to start from: %w", h.NameOf(dir), err)
	}
	start.Head = strings.TrimSpace(head)
	return start, nil
}

// planFiles adds to p the step for the files that in lacks, if any.
func planFiles(ctx context.Context, opts Options, h hub.Hub, in scan.Located, start pulls.Start, settings *strand.Settings, p *Plan) error {
	scope := add.Scope{}
	for _, s := range strand.All() {
		if name, unit, _ := strings.Cut(add.SettingsKey, "/"); s.Name() == name {
			scope = add.Scope{Strand: s, Unit: unit}
		}
	}
	added, err := add.Make(ctx, add.Options{Scope: scope, Git: opts.Git, Store: opts.Store, Hub: h, In: in, Rev: start.Head, Settings: settings})
	if err != nil {
		return err
	}
	p.Leave, p.Notes = added.Leave, append(p.Notes, added.Notes...)
	if len(added.Files) == 0 {
		return nil
	}
	lines := added.Lines()
	for _, b := range added.Again {
		lines = append(lines, "works out the block of "+b.Key+" again")
	}
	details := lines[len(added.Units):] // the step names the units
	what := "the settings files"
	if len(added.Units) > 0 {
		what = add.InWords(added.Units)
	}
	c := pulls.Change{
		Start: start, Name: in.Name, Dir: in.Dir, Files: added.Files, Branch: pulls.ProvisionPrefix,
		Title: pulls.Subject("chore: frip provision: add "+what, "chore: frip provision: add the settings"),
		Body: "From `frip provision`:\n\n- " + strings.Join(lines, "\n- ") + "\n" + added.Left() +
			"\nMerging this applies the repository's settings on GitHub. Read the Terraform plan before you merge.\n",
		LeaveOpen: "merging it applies the settings, so read its Terraform plan first",
	}
	if opts.Pulls != nil {
		p.Steps = append(p.Steps, Step{
			Text: "add " + what + " in a pull request", Details: append(slices.Clone(details), "it stays open: "+c.LeaveOpen),
			open: func(ctx context.Context) (pulls.Pull, error) { return pulls.Open(ctx, *opts.Pulls, c) },
		})
		return nil
	}
	for _, f := range slices.Sorted(maps.Keys(added.Files)) {
		if clean, err := opts.Git.PathClean(ctx, in.Dir, f); err == nil && !clean {
			p.Notes = append(p.Notes, f+" has changes that are not committed: they are not on the new branch")
		}
	}
	p.Steps = append(p.Steps, Step{
		Text: "add " + what + " on a new branch", Details: details,
		do: func(ctx context.Context, _ func(string)) (string, error) {
			l, err := pulls.CommitLocal(ctx, opts.Git, opts.Outside.Now(), opts.Config.RootSubpath, c)
			if err != nil {
				return "", err
			}
			made := "made the branch " + l.Branch
			if l.Worktree != "" {
				made += ", checked out in " + l.Worktree
			}
			return made + ". Merging it into " + settings.DefaultBranch + " on GitHub applies the settings: read the Terraform plan of its pull request first", nil
		},
	})
	return nil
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

func notOnGitHub(name string) error {
	return fmt.Errorf("%s: %w: put it there first, for example with gh repo create", name, pulls.ErrNoOrigin)
}
