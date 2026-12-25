package status

import (
	"context"
	"errors"
	"fmt"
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
	LastPushRun(ctx context.Context, repo, workflow string) (*ghx.Run, error)
}

// Setup is whether what a unit needs on GitHub is there and works.
type Setup struct {
	State            string   `yaml:"state" json:"state"`
	MissingVariables []string `yaml:"missing_variables,omitempty" json:"missing_variables,omitempty"`
	MissingSecrets   []string `yaml:"missing_secrets,omitempty" json:"missing_secrets,omitempty"`
	// LastRun is the last run that put the unit into effect.
	LastRun *LastRun `yaml:"last_run,omitempty" json:"last_run,omitempty"`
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

// checkSetups sets Setup on every unit of the report that needs something
// on GitHub, asking about all of them at the same time. It returns one
// warning per reason that kept some from being checked.
func checkSetups(ctx context.Context, gh GitHub, strands []strand.Strand, insts map[string]Instance) []string {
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
						setup, err := checkSetup(ctx, gh, in.GitHub, needs)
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
	var warnings []string
	for _, reason := range sortedKeys(failed) {
		names := failed[reason]
		slices.Sort(names)
		warnings = append(warnings, fmt.Sprintf("GitHub setup of %s not checked: %s", strings.Join(slices.Compact(names), ", "), reason))
	}
	return warnings
}

// checkSetup compares what a unit needs with what repo has. On an error the
// setup is unchecked.
func checkSetup(ctx context.Context, gh GitHub, repo string, needs strand.Needs) (Setup, error) {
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
	out := Setup{
		State:            SetupWorking,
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

func plural(word string, n int) string {
	if n > 1 {
		return word + "s"
	}
	return word
}
