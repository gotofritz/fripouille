package cli_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// answerAsGH is what the test binary does as the fake gh of the status tests
// (fakeGH).
func answerAsGH(data string) int {
	path := os.Args[len(os.Args)-1]
	f, err := os.OpenFile(os.Getenv("FRIP_FAKE_GH_CALLS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return 9
	}
	fmt.Fprintln(f, path) //nolint:errcheck // the test sees that the call is missing
	f.Close()             //nolint:errcheck // as above
	var answers map[string]string
	if err := json.Unmarshal([]byte(data), &answers); err != nil {
		return 9
	}
	if answers == nil {
		return 4
	}
	_, what, _ := strings.Cut(path, "/actions/")
	what, _, _ = strings.Cut(what, "?")
	fmt.Print(answers[what])
	return 0
}
