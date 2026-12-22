package cli_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/cli"
)

func TestRoot(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "version prints the name and version", args: []string{"version"}, want: "frip dev\n"},
		{name: "no command prints help", args: []string{}, want: "frip [command]"},
		{name: "unknown command fails", args: []string{"nope"}, want: `unknown command "nope"`, wantErr: true},
		{name: "version takes no arguments", args: []string{"version", "x"}, want: `unknown command "x"`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			cmd := cli.New()
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("output = %q, want it to contain %q", out.String(), tt.want)
			}
		})
	}
}

func TestExecute_exitCode(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{name: "success", args: []string{"frip", "version"}, want: 0},
		{name: "failure", args: []string{"frip", "nope"}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saved := os.Args
			t.Cleanup(func() { os.Args = saved })
			os.Args = tt.args

			if got := cli.Execute(); got != tt.want {
				t.Errorf("Execute() = %d, want %d", got, tt.want)
			}
		})
	}
}
