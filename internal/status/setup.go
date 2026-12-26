package status

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/gotofritz/fripouille/internal/ghx"
	"github.com/gotofritz/fripouille/internal/strand"
)

// GitHub is what status asks GitHub about a repository ("owner/name").
type GitHub interface {
	Variables(ctx context.Context, repo string) ([]string, error)
	Secrets(ctx context.Context, repo string) ([]string, error)
	LatestCommit(ctx context.Context, repo, branch string) (string, error)
	LastPushRun(ctx context.Context, repo, workflow string) (*ghx.Run, error)
	Repository(ctx context.Context, repo string) (ghx.Repository, error)
	RequiredChecks(ctx context.Context, repo, branch string) ([]string, error)
}

// Setup is whether what a unit needs on GitHub is there and works.
type Setup struct {
	State            string   `yaml:"state" json:"state"`
	MissingVariables []string `yaml:"missing_variables,omitempty" json:"missing_variables,omitempty"`
	MissingSecrets   []string `yaml:"missing_secrets,omitempty" json:"missing_secrets,omitempty"`
	// LastRun is the last run that put the unit into effect.
	LastRun *LastRun `yaml:"last_run,omitempty" json:"last_run,omitempty"`
	// NotRequired are the workflows that run on every pull request and that
	// the default branch does not wait for.
	NotRequired []string `yaml:"not_required,omitempty" json:"not_required,omitempty"`
}

// LastRun is a finished workflow run; Result is "passed" or "failed".
type LastRun struct {
	Result string `yaml:"result" json:"result"`
	Date   string `yaml:"date" json:"date"`
	URL    string `yaml:"url" json:"url"`
}

// Setup states.
const (
	SetupWorking      = "working"
	SetupIncomplete   = "incomplete"
	SetupFailing      = "failing"
	SetupNeverApplied = "never_applied"
	SetupUnchecked    = "unchecked"
)

var errNoOrigin = errors.New("no origin on GitHub")

// ownWorkflows are an instance's workflows, with the names of those that its
// default branch does not wait for on purpose.
type ownWorkflows struct {
	all       strand.Workflows
	onPurpose []string
}

// readWorkflows reads the workflows of an instance in dir with files, and
// warns about those it cannot read.
func readWorkflows(name, dir string, files, onPurpose []string) (ownWorkflows, []string) {
	all, broken := strand.ReadWorkflows(workflowTexts(dir, files))
	var warnings []string
	for _, f := range broken {
		warnings = append(warnings, fmt.Sprintf("%s: %s cannot be read as a workflow", name, f))
	}
	return ownWorkflows{all: all, onPurpose: onPurpose}, warnings
}

// workflowTexts are the texts of the workflows among files in dir, by path.
func workflowTexts(dir string, files []string) map[string]string {
	texts := map[string]string{}
	for _, f := range files {
		if !strand.IsWorkflow(f) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			continue // deleted, and the list of files has warned about the rest
		}
		texts[f] = string(data)
	}
	return texts
}

// needsSetup reports whether is has a unit of s that needs something on
// GitHub.
func needsSetup(s strand.Strand, is *InstanceStrand) bool {
	needer, ok := s.(strand.Needer)
	if !ok || is == nil {
		return false
	}
	for _, c := range is.Components {
		for unit := range c.Units {
			if _, ok := needer.Needs(unit); ok {
				return true
			}
		}
	}
	return false
}

// checkSetups sets Setup on every unit of the report that needs something
// on GitHub, asking about all of them at the same time. It returns the
// instances that could not be checked, by reason.
func checkSetups(ctx context.Context, gh GitHub, strands []strand.Strand, insts map[string]Instance, workflows map[string]ownWorkflows) map[string][]string {
	var wg sync.WaitGroup
	var mu sync.Mutex               // guards the maps below and the report
	failed := map[string][]string{} // reason -> instances
	for _, s := range strands {
		needer, ok := s.(strand.Needer)
		if !ok {
			continue
		}
		for name, in := range insts {
			is := in.Strands[s.Name()]
			if is == nil {
				continue
			}
			for _, c := range is.Components {
				units := c.Units
				for _, unit := range sortedKeys(units) {
					needs, ok := needer.Needs(unit)
					if !ok {
						continue
					}
					wg.Go(func() {
						setup, err := checkSetup(ctx, gh, in.GitHub, needs, workflows[name])
						mu.Lock()
						defer mu.Unlock()
						if err != nil {
							failed[err.Error()] = append(failed[err.Error()], name)
						}
						u := units[unit]
						u.Setup = &setup
						units[unit] = u
					})
				}
			}
		}
	}
	wg.Wait()
	return failed
}

// checkSetup compares what a unit needs with what repo has. On an error the
// setup is unchecked.
func checkSetup(ctx context.Context, gh GitHub, repo string, needs strand.Needs, own ownWorkflows) (Setup, error) {
	unchecked := Setup{State: SetupUnchecked}
	if repo == "" {
		return unchecked, errNoOrigin
	}
	variables, err := gh.Variables(ctx, repo)
	if err != nil {
		return unchecked, err
	}
	secrets, err := gh.Secrets(ctx, repo)
	if err != nil {
		return unchecked, err
	}
	run, err := gh.LastPushRun(ctx, repo, needs.Workflow)
	if err != nil {
		return unchecked, err
	}
	settings, err := gh.Repository(ctx, repo)
	if err != nil {
		return unchecked, err
	}
	checks, err := gh.RequiredChecks(ctx, repo, settings.DefaultBranch)
	if err != nil {
		return unchecked, err
	}
	out := Setup{
		State:            SetupWorking,
		NotRequired:      own.all.NotRequired(settings.DefaultBranch, checks, own.onPurpose),
		MissingVariables: without(needs.Variables, variables),
		MissingSecrets:   without(needs.Secrets, secrets),
	}
	if run != nil {
		out.LastRun = &LastRun{Result: "failed", Date: run.Date, URL: run.URL}
		if run.Passed {
			out.LastRun.Result = "passed"
		}
	}
	switch {
	case len(out.MissingVariables)+len(out.MissingSecrets) > 0:
		out.State = SetupIncomplete
	case run == nil:
		out.State = SetupNeverApplied
	case !run.Passed:
		out.State = SetupFailing
	}
	return out, nil
}

// without returns the names of want that have lacks.
func without(want, have []string) []string {
	var out []string
	for _, n := range want {
		if !slices.Contains(have, n) {
			out = append(out, n)
		}
	}
	return out
}

// setupIssue says what is wrong with a unit's setup, "" when nothing is.
func setupIssue(unit string, s *Setup) string {
	if s == nil {
		return ""
	}
	switch s.State {
	case SetupIncomplete:
		var parts []string
		if n := len(s.MissingVariables); n > 0 {
			parts = append(parts, plural("variable", n)+" "+strings.Join(s.MissingVariables, ", "))
		}
		if n := len(s.MissingSecrets); n > 0 {
			parts = append(parts, plural("secret", n)+" "+strings.Join(s.MissingSecrets, ", "))
		}
		return "setup lacks " + strings.Join(parts, " and ")
	case SetupFailing:
		return fmt.Sprintf("applying the %s failed on %s: %s", unit, s.LastRun.Date, s.LastRun.URL)
	case SetupNeverApplied:
		return unit + " never applied"
	}
	return ""
}

// waitIssue says which workflows the default branch does not wait for, ""
// when there are none.
func waitIssue(s *Setup) string {
	if s == nil || len(s.NotRequired) == 0 {
		return ""
	}
	last := len(s.NotRequired) - 1
	if last == 0 {
		return fmt.Sprintf("a pull request can be merged before %s passes: infra/main.tf requires no job of it", s.NotRequired[0])
	}
	return fmt.Sprintf("a pull request can be merged before %s and %s pass: infra/main.tf requires no job of them", strings.Join(s.NotRequired[:last], ", "), s.NotRequired[last])
}

func plural(word string, n int) string {
	if n > 1 {
		return word + "s"
	}
	return word
}
