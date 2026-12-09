package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	shellwords "github.com/mattn/go-shellwords"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

type jsonCheck struct {
	Path string
	Want any
}

// cmdTestCase describes a cmd test case.
type cmdTestCase struct {
	name             string
	cmd              string
	golden           string
	goldenFile       string // file of per-line regex patterns (use for output with varying parts, e.g. timestamps)
	goldenFileExact  string // file compared exactly (use for deterministic output containing regex metacharacters, e.g. markdown)
	goldenRegex      string
	goldenJson       []jsonCheck // Use like this for array {"[0].compliant", false}
	goldenStdout     string      // expected stdout only (exact match, ignored when empty)
	goldenStderr     string      // expected stderr only (exact match, ignored when empty)
	stdin            string      // fed to the command's stdin (empty means an immediate EOF)
	wantError        bool
	additionalConfig any
}

// executeCommandC executes a command as a user would, with an empty stdin (any
// read hits EOF immediately, as it does in CI), and returns the output split
// into combined, stdout-only, and stderr-only streams.
func executeCommandC(cmd string) (*cobra.Command, string, string, string, error) {
	return executeCommandStdinC(cmd, "")
}

// executeCommandStdinC executes a command as a user would with stdin as its
// standard input, and returns the output split into combined, stdout-only, and
// stderr-only streams. Use it for commands that read stdin, e.g. the delete
// commands' confirmation prompt.
// This creates a new kosli command that is run, but it cannot be used in other tests
// because newRootCmd overwrites the global options.
func executeCommandStdinC(cmd string, stdin string) (*cobra.Command, string, string, string, error) {
	args, err := shellwords.Parse(cmd)
	if err != nil {
		return nil, "", "", "", err
	}

	combinedBuf := new(bytes.Buffer)
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)

	outWriter := io.MultiWriter(outBuf, combinedBuf)
	errWriter := io.MultiWriter(errBuf, combinedBuf)

	root, err := newRootCmd(outWriter, errWriter, args)
	if err != nil {
		return nil, "", "", "", err
	}

	root.SilenceErrors = false
	root.SetOut(outWriter)
	root.SetErr(errWriter)
	root.SetIn(strings.NewReader(stdin))
	normalized := normalizeBoolFlagArgs(root, args)
	if err := rejectEmptyBoolFlagValues(root, normalized); err != nil {
		return nil, "", "", "", err
	}
	root.SetArgs(normalized)

	c, err := root.ExecuteC()

	stdout, stderr := moveDeprecationNoticeToStderr(c, outBuf.String(), errBuf.String())
	return c, combinedBuf.String(), stdout, stderr, err
}

// runTestCmd runs a table of cmd test cases
func runTestCmd(t *testing.T, tests []cmdTestCase) {
	t.Helper()
	for _, key := range [...]string{"KOSLI_API_TOKEN", "KOSLI_ORG"} {
		if os.Getenv(key) != "" {
			t.Errorf("Environment variable %s should not be set when running tests ", key)
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCommandTestCase(t, tt)
		})
	}
}

func runCommandTestCase(t *testing.T, test cmdTestCase) {
	t.Helper()
	if test.golden != "" && test.goldenFile != "" {
		t.Error("golden and goldenPath cannot be set together")
	}
	t.Logf("running cmd: %s", test.cmd)
	_, combined, stdout, stderr, err := executeCommandStdinC(test.cmd, test.stdin)
	if (err != nil) != test.wantError {
		t.Errorf("error expectation not matched\n\n WANT error is: %t\n\n but GOT: '%v'", test.wantError, err)
	}
	checkGoldenOutput(t, test, combined, stdout)
	if test.goldenStdout != "" && test.goldenStdout != stdout {
		t.Errorf("stdout does not match goldenStdout\n\nWANT:\n'%s'\n\nGOT:\n'%s'\n", test.goldenStdout, stdout)
	}
	if test.goldenStderr != "" && test.goldenStderr != stderr {
		t.Errorf("stderr does not match goldenStderr\n\nWANT:\n'%s'\n\nGOT:\n'%s'\n", test.goldenStderr, stderr)
	}
}

func checkGoldenOutput(t *testing.T, test cmdTestCase, combined, stdout string) {
	t.Helper()
	// Use the first configured golden check. JSON checks use stdout so they
	// can still parse the output when the command writes messages to stderr.
	switch {
	case test.golden != "":
		if test.golden != combined {
			t.Errorf("does not match golden\n\nWANT:\n'%s'\n\nGOT:\n'%s'\n", test.golden, combined)
		}
	case test.goldenFile != "":
		if err := compareAgainstFile([]byte(combined), goldenPath(test.goldenFile)); err != nil {
			t.Error(err)
		}
	case test.goldenFileExact != "":
		checkExactGoldenFile(t, test.goldenFileExact, combined)
	case test.goldenRegex != "":
		require.Regexp(t, test.goldenRegex, combined)
	default:
		for _, check := range test.goldenJson {
			goldenJsonContains(t, stdout, check.Path, check.Want)
		}
	}
}

func checkExactGoldenFile(t *testing.T, filename, combined string) {
	t.Helper()
	expected, err := os.ReadFile(goldenPath(filename))
	if err != nil {
		t.Error(err)
		return
	}
	if err := compareFileBytes([]byte(combined), expected); err != nil {
		t.Errorf("does not match golden file %s\n\nWANT:\n'%s'\n\nGOT:\n'%s'\n", filename, expected, combined)
	}
}
