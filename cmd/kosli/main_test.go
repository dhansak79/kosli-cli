package main

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

// main() exits through log.Fatalf, so the test re-runs itself as a child
// process and checks what the child printed.
func TestMainErrorKeepsPercentEncoding(t *testing.T) {
	if os.Getenv("KOSLI_TEST_RUN_MAIN") == "1" {
		os.Args = []string{"kosli", "version", "--short=feature%2Fx"}
		main()
		return
	}

	self, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.Command(self, "-test.run=^TestMainErrorKeepsPercentEncoding$")
	cmd.Env = append(os.Environ(), "KOSLI_TEST_RUN_MAIN=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, "expected main to exit non-zero")
	require.Contains(t, stderr.String(), "feature%2Fx")
	require.NotContains(t, stderr.String(), "%!")
}

func TestMainSubcommandDiagnostics(t *testing.T) {
	if os.Getenv("KOSLI_TEST_SUBCOMMAND_DIAGNOSTICS") == "1" {
		os.Args = append([]string{"kosli"}, flag.Args()...)
		main()
		return
	}

	self, err := os.Executable()
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		args    []string
		message string
	}{
		{"unknown subcommand", []string{"archive", "not-a-command"}, "Error: unknown command: not-a-command"},
		{"missing subcommand", []string{"archive", "--not-a-flag"}, "Error: missing subcommand"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"-test.run=^TestMainSubcommandDiagnostics$", "--"}, tc.args...)
			cmd := exec.Command(self, args...)
			cmd.Env = append(os.Environ(), "KOSLI_TEST_SUBCOMMAND_DIAGNOSTICS=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			var exitErr *exec.ExitError
			require.ErrorAs(t, cmd.Run(), &exitErr)
			require.Equal(t, 1, exitErr.ExitCode())
			require.Empty(t, stdout.String())
			require.Contains(t, stderr.String(), tc.message+"\navailable subcommands are: ")
			require.Contains(t, stderr.String(), " | flow")
		})
	}
}
