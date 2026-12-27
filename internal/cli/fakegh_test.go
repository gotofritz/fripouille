package cli_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// answerAsGH is what the test binary does as the fake gh of the status and
// setup tests (fakeGH).
func answerAsGH(data string) int {
	path := os.Args[len(os.Args)-1]
	call := path
	if os.Args[1] != "api" { // gh variable set, gh secret set
		call = strings.Join(os.Args[1:], " ")
	}
	f, err := os.OpenFile(os.Getenv("FRIP_FAKE_GH_CALLS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return 9
	}
	fmt.Fprintln(f, call) //nolint:errcheck // the test sees that the call is missing
	f.Close()             //nolint:errcheck // as above
	var answers map[string]string
	if err := json.Unmarshal([]byte(data), &answers); err != nil {
		return 9
	}
	if answers == nil {
		return 4
	}
	if call != path {
		return 0
	}
	path, _, _ = strings.Cut(path, "?")
	what := path
	if _, action, ok := strings.Cut(path, "/actions/"); ok {
		what = action
	} else if strings.HasSuffix(path, "/rulesets") {
		what = "rulesets"
	}
	fmt.Print(answers[what])
	return 0
}
