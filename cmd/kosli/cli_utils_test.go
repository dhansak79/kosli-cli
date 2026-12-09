package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	log "github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// Define the suite, and absorb the built-in basic suite
// functionality from testify - including a T() method which
// returns the current testing context
type CliUtilsTestSuite struct {
	suite.Suite
}

// All methods that begin with "Test" are run as tests within a
// suite.
func (suite *CliUtilsTestSuite) TestStyle() {
	// every defined ANSI code
	allCodes := []ansiCode{
		ansiReset, ansiBold,
		ansiBlack, ansiRed, ansiGreen, ansiYellow, ansiBlue, ansiMagenta, ansiCyan, ansiWhite,
		ansiBrightBlack, ansiBrightRed, ansiBrightGreen, ansiBrightYellow, ansiBrightBlue,
		ansiBrightMagenta, ansiBrightCyan, ansiBrightWhite,
	}

	// A bytes.Buffer is not a terminal, so styling must never be applied,
	// regardless of which/how many codes are passed.
	buf := new(bytes.Buffer)
	require.False(suite.T(), styleEnabled(buf), "a non-*os.File writer is never a terminal")
	for _, code := range allCodes {
		require.Equal(suite.T(), "text", style(buf, "text", code),
			"non-terminal output should never be styled")
	}
	require.Equal(suite.T(), "text", style(buf, "text"), "no codes returns the input unchanged")
	require.Equal(suite.T(), "text", style(buf, "text", ansiBold, ansiYellow),
		"combined codes are still plain on a non-terminal")
}

func (suite *CliUtilsTestSuite) TestFormattedTimestamp() {
	tests := []struct {
		name      string
		timestamp any
		short     bool
		expected  string
		wantErr   bool
	}{
		{
			name:      "can format int64 timestamp",
			timestamp: int64(1679652243),
			short:     true,
			expected:  "Fri, 24 Mar 2023 10:04:03 UTC",
		},
		{
			name:      "can format float64 timestamp",
			timestamp: float64(1679652243),
			short:     true,
			expected:  "Fri, 24 Mar 2023 10:04:03 UTC",
		},
		{
			name:      "can format string timestamp",
			timestamp: "1679652243",
			short:     true,
			expected:  "Fri, 24 Mar 2023 10:04:03 UTC",
		},
		{
			name:      "invalid string format for timestamp fails",
			timestamp: "not-a-timestamp",
			short:     true,
			wantErr:   true,
		},
		{
			name:      "nil value for timestamp returns N/A",
			timestamp: nil,
			short:     true,
			expected:  "N/A",
		},
		{
			name:      "unsupported format returns an error",
			timestamp: true,
			short:     true,
			wantErr:   true,
		},
	}
	for _, t := range tests {
		suite.Run(t.name, func() {
			if err := os.Setenv("KOSLI_TESTS_FORMATTED_TIMESTAMP", "True"); err != nil {
				suite.T().Logf("failed to set env var: %v", err)
			}
			defer func() {
				if err := os.Unsetenv("KOSLI_TESTS_FORMATTED_TIMESTAMP"); err != nil {
					suite.T().Logf("failed to unset env var: %v", err)
				}
			}()
			ts, err := formattedTimestamp(t.timestamp, t.short)
			require.True(suite.T(), t.wantErr == (err != nil))
			require.Equal(suite.T(), t.expected, ts)
		})
	}
}

// In order for 'go test' to run this suite, we need to create
// a normal test function and pass our suite to suite.Run
func TestCliUtilsTestSuite(t *testing.T) {
	suite.Run(t, new(CliUtilsTestSuite))
}

func (suite *CliUtilsTestSuite) TestConfirmDeletion() {
	for _, t := range []struct {
		name          string
		input         string
		wantConfirmed bool
		wantErr       bool
	}{
		{
			name:    "EOF with nothing typed is not a refusal but an error",
			input:   "",
			wantErr: true,
		},
		{
			// the two blank-looking inputs below split on whether an answer was
			// submitted at all, not on what it contains
			name:    "blank input ending at EOF was never submitted, so it errors",
			input:   " ",
			wantErr: true,
		},
		{
			name:  "a blank line ending in a newline was submitted, so it refuses",
			input: " \n",
		},
		{
			name:          "an answer without a trailing newline is still honoured",
			input:         "y",
			wantConfirmed: true,
		},
		{
			name:          "y confirms",
			input:         "y\n",
			wantConfirmed: true,
		},
		{
			name:          "yes confirms",
			input:         "yes\n",
			wantConfirmed: true,
		},
		{
			name:          "the answer is case-insensitive",
			input:         "  YES  \n",
			wantConfirmed: true,
		},
		{
			name:  "n refuses",
			input: "n\n",
		},
		{
			name:  "a bare newline refuses",
			input: "\n",
		},
		{
			name:  "anything else refuses",
			input: "maybe\n",
		},
	} {
		suite.Run(t.name, func() {
			infoBuf := new(bytes.Buffer)
			defer restoreLogger(newTestLoggerWithInfo(infoBuf))()

			confirmed, err := confirmDeletion("Are you sure? [y/N] ", strings.NewReader(t.input))

			require.Equal(suite.T(), t.wantErr, err != nil, "unexpected error: %v", err)
			if t.wantErr {
				require.Contains(suite.T(), err.Error(), "--assume-yes",
					"the error must tell the user how to delete non-interactively")
			}
			require.Equal(suite.T(), t.wantConfirmed, confirmed)
			require.Equal(suite.T(), "Are you sure? [y/N] ", infoBuf.String(),
				"the prompt is printed without a trailing newline")
		})
	}
}

// restoreLogger swaps the package-level logger for l and returns a function
// that puts the original back.
func restoreLogger(l *log.Logger) func() {
	original := logger
	logger = l
	return func() { logger = original }
}

func Test_prefixEachLine(t *testing.T) {
	tests := []struct {
		name            string
		multilineString string
		prefix          string
		want            string
	}{
		{
			name:            "first line is skipped",
			multilineString: "This a line and no more lines",
			prefix:          "**",
			want:            "This a line and no more lines",
		},
		{
			name:            "prefix is added correctly",
			multilineString: "This a line\nand this is another",
			prefix:          "**",
			want:            "This a line\n**and this is another",
		},
		{
			name:            "empty lines are skipped",
			multilineString: "This a line\n\nand this\n is another",
			prefix:          "**",
			want:            "This a line\n\n**and this\n** is another",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := prefixEachLine(tt.multilineString, tt.prefix); got != tt.want {
				t.Errorf("prefixEachLine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormattedTimestampTreatsEmptyJSONNumberAsMissing(t *testing.T) {
	got, err := formattedTimestamp(json.Number(""), false)
	require.NoError(t, err)
	require.Equal(t, "N/A", got)

	got, err = formattedTimestamp(json.Number("1452902400.5"), false)
	require.NoError(t, err)
	require.NotEqual(t, "N/A", got)

	_, err = formattedTimestamp(json.Number("not-a-number"), false)
	require.Error(t, err)
}
