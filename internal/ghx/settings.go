package ghx

import (
	"context"
	"encoding/json"
	"fmt"
)

// Repository is what GitHub says about a repository's settings.
type Repository struct {
	// FullName is "owner/name" as it is now: an older name still finds it.
	FullName string
	Public   bool
	// Admin is whether the user can change them.
	Admin                                           bool
	Description, Homepage                           string
	Topics                                          []string
	IsTemplate                                      bool
	HasIssues, HasProjects, HasWiki, HasDiscussions bool
	DefaultBranch                                   string
}

// Repository reads the settings of repo ("owner/name").
func (r *Runner) Repository(ctx context.Context, repo string) (Repository, error) {
	var got struct {
		FullName       string   `json:"full_name"`
		Private        bool     `json:"private"`
		Description    string   `json:"description"`
		Homepage       string   `json:"homepage"`
		Topics         []string `json:"topics"`
		IsTemplate     bool     `json:"is_template"`
		HasIssues      bool     `json:"has_issues"`
		HasProjects    bool     `json:"has_projects"`
		HasWiki        bool     `json:"has_wiki"`
		HasDiscussions bool     `json:"has_discussions"`
		DefaultBranch  string   `json:"default_branch"`
		Permissions    struct {
			Admin bool `json:"admin"`
		} `json:"permissions"`
	}
	if err := r.get(ctx, "repos/"+repo, func(d *json.Decoder) error { return d.Decode(&got) }); err != nil {
		return Repository{}, err
	}
	return Repository{
		FullName: got.FullName, Public: !got.Private, Admin: got.Permissions.Admin,
		Description: got.Description, Homepage: got.Homepage, Topics: got.Topics, IsTemplate: got.IsTemplate,
		HasIssues: got.HasIssues, HasProjects: got.HasProjects, HasWiki: got.HasWiki, HasDiscussions: got.HasDiscussions,
		DefaultBranch: got.DefaultBranch,
	}, nil
}

// Ruleset is a branch ruleset.
type Ruleset struct {
	ID   int64
	Name string
	// Include and Exclude are the refs it is for, as GitHub gives them.
	Include, Exclude []string
	// Checks are the names of the checks it requires.
	Checks []string
}

// BranchRulesets lists repo's own rulesets for branches.
func (r *Runner) BranchRulesets(ctx context.Context, repo string) ([]Ruleset, error) {
	var out []Ruleset
	err := r.get(ctx, "repos/"+repo+"/rulesets?includes_parents=false&per_page=100", func(d *json.Decoder) error {
		var page []struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			Target string `json:"target"`
		}
		err := d.Decode(&page)
		for _, rs := range page {
			if rs.Target == "branch" {
				out = append(out, Ruleset{ID: rs.ID, Name: rs.Name})
			}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	for i := range out { // the list leaves the conditions and rules out
		var got struct {
			Conditions struct {
				Ref struct {
					Include []string `json:"include"`
					Exclude []string `json:"exclude"`
				} `json:"ref_name"`
			} `json:"conditions"`
			Rules []struct {
				Parameters struct {
					Checks []struct {
						Context string `json:"context"`
					} `json:"required_status_checks"`
				} `json:"parameters"`
			} `json:"rules"`
		}
		path := fmt.Sprintf("repos/%s/rulesets/%d", repo, out[i].ID)
		if err := r.get(ctx, path, func(d *json.Decoder) error { return d.Decode(&got) }); err != nil {
			return nil, err
		}
		out[i].Include, out[i].Exclude = got.Conditions.Ref.Include, got.Conditions.Ref.Exclude
		for _, rule := range got.Rules {
			for _, c := range rule.Parameters.Checks {
				out[i].Checks = append(out[i].Checks, c.Context)
			}
		}
	}
	return out, nil
}
