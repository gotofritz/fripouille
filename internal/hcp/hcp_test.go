package hcp_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gotofritz/fripouille/internal/hcp"
)

const login = "login-token"

// serve answers "METHOD path" with "status body", and records the bodies it
// was sent.
func serve(t *testing.T, answers map[string]string) (*hcp.Client, map[string]string) {
	t.Helper()
	sent := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+login {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		call := r.Method + " " + r.URL.RequestURI()
		body, _ := io.ReadAll(r.Body)
		sent[call] = string(body)
		if len(body) > 0 && r.Header.Get("Content-Type") != "application/vnd.api+json" {
			t.Errorf("%s has content type %q", call, r.Header.Get("Content-Type"))
		}
		answer, ok := answers[call]
		if !ok {
			t.Errorf("unexpected call %s", call)
		}
		status, text := 0, ""
		if _, err := fmt.Sscanf(answer, "%d", &status); err != nil {
			t.Fatal(err)
		}
		_, text, _ = strings.Cut(answer, " ")
		w.WriteHeader(status)
		fmt.Fprint(w, text) //nolint:errcheck // the client's error shows it
	}))
	t.Cleanup(srv.Close)
	return hcp.New(srv.URL, login), sent
}

func TestOrganizations(t *testing.T) {
	c, _ := serve(t, map[string]string{"GET /api/v2/organizations?page%5Bsize%5D=100": `200 {"data":[{"id":"me","attributes":{"name":"me"}},{"id":"work","attributes":{"name":"work"}}]}`})
	got, err := c.Organizations(context.Background())
	if want := []string{"me", "work"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Organizations() = %v, %v; want %v", got, err, want)
	}
}

func TestWorkspace(t *testing.T) {
	c, sent := serve(t, map[string]string{
		"GET /api/v2/organizations/me/workspaces/api":  `200 {"data":{"id":"ws-1","attributes":{"execution-mode":"remote","resource-count":3}}}`,
		"GET /api/v2/organizations/me/workspaces/none": `404 {"errors":[{"status":"404","title":"not found"}]}`,
		"POST /api/v2/organizations/me/workspaces":     `201 {"data":{"id":"ws-2"}}`,
		"PATCH /api/v2/workspaces/ws-1":                `200 {"data":{"id":"ws-1"}}`,
	})
	ctx := context.Background()
	got, err := c.Workspace(ctx, "me", "api")
	if want := (&hcp.Workspace{ID: "ws-1", Mode: "remote", Resources: 3}); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Workspace() = %+v, %v; want %+v", got, err, want)
	}
	if got, err := c.Workspace(ctx, "me", "none"); got != nil || err != nil {
		t.Errorf("Workspace() of a missing one = %+v, %v", got, err)
	}
	if err := c.CreateWorkspace(ctx, "me", "new"); err != nil {
		t.Error(err)
	}
	if err := c.UseLocalMode(ctx, "ws-1"); err != nil {
		t.Error(err)
	}
	const mode = `"execution-mode":"local"`
	for call, want := range map[string][]string{
		"POST /api/v2/organizations/me/workspaces": {`"name":"new"`, mode, `"setting-overwrites":{"execution-mode":true}`, `"type":"workspaces"`},
		"PATCH /api/v2/workspaces/ws-1":            {mode, `"setting-overwrites":{"execution-mode":true}`},
	} {
		for _, w := range want {
			if !strings.Contains(sent[call], w) {
				t.Errorf("%s sent %s, want %s", call, sent[call], w)
			}
		}
	}
	if strings.Contains(sent["PATCH /api/v2/workspaces/ws-1"], `"name"`) {
		t.Error("the change of mode sends a name")
	}
}

func TestTokens(t *testing.T) {
	c, sent := serve(t, map[string]string{
		"GET /api/v2/account/details":                     `200 {"data":{"id":"user-1"}}`,
		"POST /api/v2/users/user-1/authentication-tokens": `201 {"data":{"id":"at-1","attributes":{"token":"new-token"}}}`,
		"DELETE /api/v2/authentication-tokens/at-1":       `204 `,
	})
	ctx := context.Background()
	id, token, err := c.CreateToken(ctx, "frip: api", time.Date(2027, 12, 26, 9, 0, 0, 0, time.FixedZone("CET", 3600)))
	if id != "at-1" || token != "new-token" || err != nil {
		t.Errorf("CreateToken() = %q, %q, %v", id, token, err)
	}
	body := sent["POST /api/v2/users/user-1/authentication-tokens"]
	for _, want := range []string{`"description":"frip: api"`, `"expired-at":"2027-12-26T08:00:00.000Z"`, `"type":"authentication-tokens"`} {
		if !strings.Contains(body, want) {
			t.Errorf("sent %s, want %s", body, want)
		}
	}
	if err := c.DeleteToken(ctx, "at-1"); err != nil {
		t.Error(err)
	}
}

func TestErrors(t *testing.T) {
	const call = "GET /api/v2/organizations?page%5Bsize%5D=100"
	for answer, want := range map[string]string{
		`401 {"errors":[{"title":"unauthorized"}]}`:                   "HCP Terraform refused the login on this machine: run terraform login",
		`422 {"errors":[{"title":"invalid","detail":"Name is bad"}]}`: "HCP Terraform answered with HTTP 422: Name is bad",
		`500 oops`: "HCP Terraform answered with HTTP 500",
		`302 x`:    "HCP Terraform answered with HTTP 302",
		`200 oops`: "HCP Terraform gave an answer frip cannot read",
	} {
		c, _ := serve(t, map[string]string{call: answer})
		if _, err := c.Organizations(context.Background()); err == nil || err.Error() != want {
			t.Errorf("%s: error = %v, want %s", answer, err, want)
		}
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	if _, err := hcp.New(srv.URL, login).Organizations(context.Background()); err == nil || err.Error() != "HCP Terraform cannot be reached" {
		t.Errorf("offline: error = %v", err)
	}
}

func TestLogin(t *testing.T) {
	home := t.TempDir()
	none := func(string) string { return "" }
	if _, err := hcp.Login(none, home); err == nil || !strings.Contains(err.Error(), "terraform login") {
		t.Errorf("without a login: error = %v", err)
	}
	for _, dir := range []string{".terraform.d", "terraform.d"} { // the second is Windows's, in APPDATA
		if err := os.MkdirAll(filepath.Join(home, dir), 0o700); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(home, dir, "credentials.tfrc.json")
		if err := os.WriteFile(file, []byte(`{"credentials":{"app.terraform.io":{"token":"from-file"}}}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	windows := func(name string) string { return map[string]string{"APPDATA": home}[name] }
	if got, err := hcp.Login(windows, home); got != "from-file" || err != nil {
		t.Errorf("Login() = %q, %v", got, err)
	}
	env := func(name string) string { return map[string]string{"TF_TOKEN_app_terraform_io": "from-env"}[name] }
	if got, err := hcp.Login(env, home); got != "from-env" || err != nil {
		t.Errorf("Login() = %q, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(home, ".terraform.d", "credentials.tfrc.json"), []byte(`{"secret`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := hcp.Login(none, home); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("unreadable file: error = %v", err)
	}
}
