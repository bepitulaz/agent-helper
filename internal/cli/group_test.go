package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestModuleGroupArguments(t *testing.T) {
	for _, group := range []string{"weather", "wx", "tallinn_transport", "transport"} {
		for _, tc := range []struct {
			name  string
			extra []string
			code  int
		}{
			{"typo", []string{"not_a_subcommand"}, ExitUsage},
			{"bare", nil, ExitOK},
			{"help", []string{"--help"}, ExitOK},
		} {
			t.Run(group+"/"+tc.name, func(t *testing.T) {
				root := NewRootCommand()
				var stdout, stderr bytes.Buffer
				root.SetOut(&stdout)
				root.SetErr(&stderr)
				root.SetArgs(append([]string{group}, tc.extra...))
				if code := Handle(root.Execute(), &stderr); code != tc.code {
					t.Fatalf("exit code = %d, want %d", code, tc.code)
				}
				if tc.code == ExitUsage {
					if stdout.Len() != 0 || !strings.Contains(stderr.String(), `unknown command "not_a_subcommand"`) {
						t.Errorf("stdout = %q; stderr = %q", stdout.String(), stderr.String())
					}
				} else if !strings.Contains(stdout.String(), "Available Commands:") || stderr.Len() != 0 {
					t.Errorf("stdout = %q; stderr = %q", stdout.String(), stderr.String())
				}
			})
		}
	}
}
