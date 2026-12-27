// Package hcp asks HCP Terraform for the few things frip setup github needs:
// a workspace that holds a repository's state, and a token to reach it. It
// never reads or changes state.
package hcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Address is HCP Terraform's.
const Address = "https://app.terraform.io"

// timeout bounds each request.
const timeout = 20 * time.Second

// Client talks to HCP Terraform as one user.
type Client struct {
	address, token string
	http           *http.Client
}

// New returns a client for the user token belongs to.
func New(address, token string) *Client {
	return &Client{address: address, token: token, http: &http.Client{
		Timeout: timeout,
		// The token goes to address and nowhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Workspace is a workspace as far as frip cares.
type Workspace struct {
	ID string
	// Mode is where its runs happen: "local", "remote" or "agent".
	Mode string
	// Resources is how many resources its state has.
	Resources int
}

// ModeLocal means HCP Terraform only keeps the state.
const ModeLocal = "local"

// Errors never repeat a request or its headers.
var (
	errNoLogin     = errors.New("no HCP Terraform login on this machine: run terraform login")
	errRefused     = errors.New("HCP Terraform refused the login on this machine: run terraform login")
	errUnreachable = errors.New("HCP Terraform cannot be reached")
	errUnreadable  = errors.New("HCP Terraform gave an answer frip cannot read")
)

// Login finds the token terraform login saved on this machine: in the
// variable TF_TOKEN_app_terraform_io, else in its credentials file.
func Login(getenv func(string) string, home string) (string, error) {
	if t := getenv("TF_TOKEN_app_terraform_io"); t != "" {
		return t, nil
	}
	dir := filepath.Join(home, ".terraform.d")
	if appData := getenv("APPDATA"); appData != "" { // Windows
		dir = filepath.Join(appData, "terraform.d")
	}
	file := filepath.Join(dir, "credentials.tfrc.json")
	data, err := os.ReadFile(file)
	if err != nil {
		return "", errNoLogin
	}
	var saved struct {
		Credentials map[string]struct {
			Token string `json:"token"`
		} `json:"credentials"`
	}
	if json.Unmarshal(data, &saved) != nil {
		return "", fmt.Errorf("%s is not readable: run terraform login", file) // the reason could quote the file
	}
	if t := saved.Credentials["app.terraform.io"].Token; t != "" {
		return t, nil
	}
	return "", errNoLogin
}

// document is the JSON API form of every request and answer.
type document[T any] struct {
	Data T `json:"data"`
}

type resource[A any] struct {
	ID         string `json:"id,omitempty"`
	Type       string `json:"type,omitempty"`
	Attributes A      `json:"attributes"`
}

type none struct{}

type workspaceChange struct {
	Name       string          `json:"name,omitempty"`
	Mode       string          `json:"execution-mode"`
	Overwrites map[string]bool `json:"setting-overwrites"`
}

// local is Local mode, whatever the workspace's project says.
func local(name string) document[resource[workspaceChange]] {
	return document[resource[workspaceChange]]{Data: resource[workspaceChange]{
		Type:       "workspaces",
		Attributes: workspaceChange{Name: name, Mode: ModeLocal, Overwrites: map[string]bool{"execution-mode": true}},
	}}
}

// Organizations lists the names of those the user is in, up to 100.
func (c *Client) Organizations(ctx context.Context) ([]string, error) {
	var got document[[]resource[struct {
		Name string `json:"name"`
	}]]
	if err := c.call(ctx, http.MethodGet, "organizations?page%5Bsize%5D=100", nil, &got); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(got.Data))
	for _, o := range got.Data {
		names = append(names, o.Attributes.Name)
	}
	return names, nil
}

// Workspace finds org's workspace called name; nil when there is none.
func (c *Client) Workspace(ctx context.Context, org, name string) (*Workspace, error) {
	var got document[resource[struct {
		Mode      string `json:"execution-mode"`
		Resources int    `json:"resource-count"`
	}]]
	err := c.call(ctx, http.MethodGet, "organizations/"+url.PathEscape(org)+"/workspaces/"+url.PathEscape(name), nil, &got)
	var status *errStatus
	if errors.As(err, &status) && status.code == http.StatusNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Workspace{ID: got.Data.ID, Mode: got.Data.Attributes.Mode, Resources: got.Data.Attributes.Resources}, nil
}

// CreateWorkspace makes a workspace in Local mode.
func (c *Client) CreateWorkspace(ctx context.Context, org, name string) error {
	return c.call(ctx, http.MethodPost, "organizations/"+url.PathEscape(org)+"/workspaces", local(name), nil)
}

// UseLocalMode changes a workspace to Local mode.
func (c *Client) UseLocalMode(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodPatch, "workspaces/"+url.PathEscape(id), local(""), nil)
}

// CreateToken makes another token for the user.
func (c *Client) CreateToken(ctx context.Context, description string, expires time.Time) (id, token string, err error) {
	var user document[resource[none]]
	if err := c.call(ctx, http.MethodGet, "account/details", nil, &user); err != nil {
		return "", "", err
	}
	type attributes struct {
		Description string `json:"description,omitempty"`
		Expires     string `json:"expired-at,omitempty"`
		Token       string `json:"token,omitempty"`
	}
	want := document[resource[attributes]]{Data: resource[attributes]{Type: "authentication-tokens", Attributes: attributes{
		Description: description, Expires: expires.UTC().Format("2006-01-02T15:04:05.000Z"),
	}}}
	var got document[resource[attributes]]
	if err := c.call(ctx, http.MethodPost, "users/"+url.PathEscape(user.Data.ID)+"/authentication-tokens", want, &got); err != nil {
		return "", "", err
	}
	if got.Data.Attributes.Token == "" {
		return "", "", errUnreadable
	}
	return got.Data.ID, got.Data.Attributes.Token, nil
}

// DeleteToken deletes one of the user's tokens.
func (c *Client) DeleteToken(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodDelete, "authentication-tokens/"+url.PathEscape(id), nil, nil)
}

// errStatus is an answer that is not a success.
type errStatus struct {
	code   int
	detail string
}

func (e *errStatus) Error() string {
	msg := fmt.Sprintf("HCP Terraform answered with HTTP %d", e.code)
	if e.detail != "" {
		msg += ": " + e.detail
	}
	return msg
}

// call sends in, unless it is nil, and reads the answer into out, unless it
// is nil.
func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("HCP Terraform request: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.address+"/api/v2/"+path, body)
	if err != nil {
		return errUnreachable
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if in != nil {
		req.Header.Set("Content-Type", "application/vnd.api+json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return errUnreachable
	}
	defer resp.Body.Close() //nolint:errcheck // only read
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return errUnreachable
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return errRefused
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		var problem struct {
			Errors []struct {
				Detail string `json:"detail"`
			} `json:"errors"`
		}
		status := &errStatus{code: resp.StatusCode}
		if json.Unmarshal(data, &problem) == nil && len(problem.Errors) > 0 {
			status.detail = problem.Errors[0].Detail
		}
		return status
	case out == nil:
		return nil
	}
	if json.Unmarshal(data, out) != nil {
		return errUnreadable // the reason could quote the answer
	}
	return nil
}
