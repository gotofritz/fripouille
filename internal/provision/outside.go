package provision

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/hcp"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/strand"
)

// The names the settings unit's workflow uses, as in strand.Needs.
const (
	varOrg       = "TF_CLOUD_ORGANIZATION"
	varWorkspace = "TF_WORKSPACE"
	secretHCP    = "TF_API_TOKEN"
	secretGitHub = "TF_GITHUB_TOKEN"
)

// tokenDays is how long new tokens last. GitHub allows 366 days, but its form
// has refused that many, so this stays clear of the limit. Both tokens end
// together, so that one renewal a year is enough.
const tokenDays = 360

const (
	hcpTokens    = hcp.Address + "/app/settings/tokens"
	githubTokens = "https://github.com/settings/personal-access-tokens"
)

// planOutside adds to p the steps for what repo ("owner/name") lacks on
// GitHub and in HCP Terraform, and returns its settings.
func planOutside(ctx context.Context, opts Options, repo string, p *Plan) (*strand.Settings, error) {
	out := opts.Outside
	settings, err := readSettings(ctx, out.GitHub, repo)
	if err != nil {
		return nil, err
	}
	variables, err := out.GitHub.VariableValues(ctx, repo)
	if err != nil {
		return nil, err
	}
	secrets, err := out.GitHub.Secrets(ctx, repo)
	if err != nil {
		return nil, err
	}
	client, err := out.HCP()
	if err != nil {
		return nil, err
	}
	org, err := pickOrg(ctx, client, out, variables[varOrg])
	if err != nil {
		return nil, err
	}
	name, err := workspaceName(out.Workspace, variables[varWorkspace], settings.Name)
	if err != nil {
		return nil, err
	}
	if err := planWorkspace(ctx, client, org, name, variables[varWorkspace] != "", p); err != nil {
		return nil, err
	}
	planVariables(out.Writer, repo, map[string]string{varOrg: org, varWorkspace: name}, variables, p)
	if out.Renew || !slices.Contains(secrets, secretHCP) {
		p.Steps = append(p.Steps, hcpTokenStep(client, out, repo))
	}
	if out.Renew || !slices.Contains(secrets, secretGitHub) {
		p.Steps = append(p.Steps, githubTokenStep(out, repo))
		p.Asks = true
	}
	return settings, nil
}

func readSettings(ctx context.Context, gh GitHub, repo string) (*strand.Settings, error) {
	r, err := gh.Repository(ctx, repo)
	switch {
	case err != nil:
		return nil, err
	case !r.Public:
		return nil, fmt.Errorf("%s is private, and these settings need a public repository: on GitHub's free plan a private one has no rulesets. To do without them, put github/settings under not_needed in %s", repo, instance.FileName)
	case !r.Admin:
		return nil, fmt.Errorf("the account gh uses is not an admin of %s", repo)
	}
	_, name, _ := strings.Cut(repo, "/")
	s := &strand.Settings{
		Name: name, Description: r.Description, Homepage: r.Homepage, Topics: r.Topics, IsTemplate: r.IsTemplate,
		HasIssues: r.HasIssues, HasProjects: r.HasProjects, HasWiki: r.HasWiki, HasDiscussions: r.HasDiscussions,
		DefaultBranch: r.DefaultBranch,
	}
	rulesets, err := gh.BranchRulesets(ctx, repo)
	if err != nil {
		return nil, err
	}
	for _, rs := range rulesets {
		s.Rulesets = append(s.Rulesets, strand.Ruleset{ID: rs.ID, Name: rs.Name, Include: rs.Include, Exclude: rs.Exclude, Checks: rs.Checks})
	}
	return s, nil
}

// pickOrg is the organization: the variable's, else the flag's, else the
// user's only one, else the one the user picks.
func pickOrg(ctx context.Context, client HCP, out Outside, set string) (string, error) {
	if set != "" && out.Org != "" && out.Org != set {
		return "", contradicts(varOrg, set, "--org", out.Org)
	}
	orgs, err := client.Organizations(ctx)
	if err != nil {
		return "", err
	}
	org := set
	if org == "" {
		org = out.Org
	}
	switch {
	case len(orgs) == 0:
		return "", fmt.Errorf("you are in no organization in HCP Terraform: create one at %s", hcp.Address)
	case org != "" && !slices.Contains(orgs, org):
		return "", fmt.Errorf("you are not in the HCP Terraform organization %s, only in %s", org, add.And(orgs))
	case org != "":
		return org, nil
	case len(orgs) == 1:
		return orgs[0], nil
	case out.Pick == nil:
		return "", fmt.Errorf("you are in several HCP Terraform organizations, %s: choose one with --org", add.And(orgs))
	}
	return out.Pick("Which HCP Terraform organization?", orgs)
}

func contradicts(variable, value, flag, given string) error {
	return fmt.Errorf("%s is %s, not %s: leave %s out, or change the variable on GitHub first", variable, value, given, flag)
}

func workspaceName(flag, set, repo string) (string, error) {
	switch {
	case set != "" && flag != "" && flag != set:
		return "", contradicts(varWorkspace, set, "--workspace", flag)
	case set != "":
		return set, nil
	case flag != "":
		return flag, nil
	}
	return strings.ReplaceAll(repo, ".", "-") + "-workspace", nil
}

// planWorkspace sees to a workspace in Local mode. named is whether the
// repository's own variable names it: any other one with resources may hold
// another repository's state.
func planWorkspace(ctx context.Context, client HCP, org, name string, named bool, p *Plan) error {
	ws, err := client.Workspace(ctx, org, name)
	if err != nil {
		return err
	}
	switch {
	case ws == nil:
		p.Steps = append(p.Steps, Step{
			Text: fmt.Sprintf("create the HCP Terraform workspace %s in %s", name, org),
			do: func(ctx context.Context, _ func(string)) (string, error) {
				return "created the workspace " + name, client.CreateWorkspace(ctx, org, name)
			},
		})
	case !named && ws.Resources > 0:
		return fmt.Errorf("the workspace %s in %s holds the state of something else (%d resources): choose another with --workspace, or set the variable %s if it is this repository's", name, org, ws.Resources, varWorkspace)
	case ws.Mode != hcp.ModeLocal:
		p.Steps = append(p.Steps, Step{
			Text: fmt.Sprintf("change the HCP Terraform workspace %s in %s from %s to Local mode", name, org, ws.Mode),
			do: func(ctx context.Context, _ func(string)) (string, error) {
				return "changed the workspace " + name, client.UseLocalMode(ctx, ws.ID)
			},
		})
	}
	return nil
}

func planVariables(w GitHubWriter, repo string, want, have map[string]string, p *Plan) {
	var names []string
	for _, n := range slices.Sorted(maps.Keys(want)) {
		if have[n] == "" {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return
	}
	noun := "variable "
	if len(names) > 1 {
		noun = "variables "
	}
	p.Steps = append(p.Steps, Step{
		Text: "set the " + noun + add.And(names),
		do: func(ctx context.Context, _ func(string)) (string, error) {
			for _, n := range names {
				if err := w.SetVariable(ctx, repo, n, want[n]); err != nil {
					return "", fmt.Errorf("%s: %w", n, err)
				}
			}
			return "set the " + noun + add.And(names), nil
		},
	})
}

func hcpTokenStep(client HCP, out Outside, repo string) Step {
	return Step{
		Text: "create an HCP Terraform token and save it as the secret " + secretHCP,
		do: func(ctx context.Context, _ func(string)) (string, error) {
			expires := out.Now().AddDate(0, 0, tokenDays)
			id, token, err := client.CreateToken(ctx, "frip: "+repo, expires)
			if err != nil {
				return "", err
			}
			if err := out.Writer.SetSecret(ctx, repo, secretHCP, token); err != nil {
				// No one can read the token again. Delete it also when the user
				// stopped frip.
				ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
				defer cancel()
				if client.DeleteToken(ctx, id) != nil {
					err = errors.Join(err, fmt.Errorf("the token %q is of no use: delete it at %s", "frip: "+repo, hcpTokens))
				}
				return "", err
			}
			return saved(secretHCP, expires, out.Renew, hcpTokens), nil
		},
	}
}

func githubTokenStep(out Outside, repo string) Step {
	return Step{
		Text: "ask you for a GitHub token and save it as the secret " + secretGitHub,
		do: func(ctx context.Context, say func(string)) (string, error) {
			owner, name, _ := strings.Cut(repo, "/")
			form := tokenForm(owner, name)
			say(fmt.Sprintf(`
A GitHub token for %s. The form opens in your browser, filled in, or use this link:
  %s
Under "Repository access" choose "Only select repositories", and then only %s.
Leave the expiry as it is, generate the token, copy it, and paste it here. gh asks for it and does not show it.
`, repo, form, name))
			out.Open(form)
			if err := out.Writer.AskSecret(ctx, repo, secretGitHub); err != nil {
				return "", err
			}
			return saved(secretGitHub, out.Now().AddDate(0, 0, tokenDays), out.Renew, githubTokens), nil
		},
	}
}

// tokenForm is GitHub's form for a fine-grained token, filled in. It has no
// way to name the repository.
func tokenForm(owner, repo string) string {
	name := "terraform " + repo
	if len(name) > 40 { // GitHub's limit
		name = name[:40]
	}
	q := url.Values{}
	q.Set("name", name)
	q.Set("description", "The Terraform workflow of "+owner+"/"+repo+" changes its settings with this.")
	q.Set("target_name", owner)
	q.Set("expires_in", fmt.Sprint(tokenDays))
	q.Set("administration", "write")
	return githubTokens + "/new?" + q.Encode()
}

func saved(secret string, expires time.Time, renewed bool, page string) string {
	msg := fmt.Sprintf("saved %s, which expires on %s", secret, expires.Format(time.DateOnly))
	if renewed {
		msg += "; delete the old token at " + page
	}
	return msg
}
