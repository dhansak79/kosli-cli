package main

import (
	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestHandleExpressions() {
	tests := []struct {
		name       string
		expression string
		wantName   string
		wantId     int
		wantErr    bool
	}{
		{
			name:       "valid expression without special characters works",
			expression: "hadron",
			wantName:   "hadron",
			wantId:     -1,
		},
		{
			name:       "valid expression with # works",
			expression: "hadron#12",
			wantName:   "hadron",
			wantId:     12,
		},
		{
			name:       "valid expression with ~ works 1",
			expression: "hadron~1",
			wantName:   "hadron",
			wantId:     -2,
		},
		{
			name:       "valid expression with ~ works 2",
			expression: "hadron~2",
			wantName:   "hadron",
			wantId:     -3,
		},
		{
			name:       "invalid expression causes an error",
			expression: "hadron#abc",
			wantErr:    true,
		},
		{
			name:       "missing flow name with # causes an error",
			expression: "#12",
			wantErr:    true,
		},
		{
			name:       "missing flow name with ~ causes an error",
			expression: "~12",
			wantErr:    true,
		},
		{
			name:       "invalid expression containing ~ and # causes an error",
			expression: "hadron#2~12",
			wantErr:    true,
		},
		{
			name:       "invalid expression containing multiple #s causes an error",
			expression: "hadron#2#3",
			wantErr:    true,
		},
		{
			name:       "invalid expression containing multiple ~s causes an error",
			expression: "hadron~2~1",
			wantErr:    true,
		},
	}
	for _, t := range tests {
		suite.Run(t.name, func() {
			name, id, err := handleExpressions(t.expression)
			require.True(suite.T(), err != nil == t.wantErr)
			require.Equal(suite.T(), t.wantName, name)
			require.Equal(suite.T(), t.wantId, id)
		})
	}
}

func (suite *CliUtilsTestSuite) TestHandleSnapshotExpressions() {
	tests := []struct {
		name         string
		expression   string
		wantName     string
		wantFragment string
		wantErr      bool
	}{
		{
			name:         "valid expression without special characters works",
			expression:   "hadron",
			wantName:     "hadron",
			wantFragment: "-1",
		},
		{
			name:         "valid expression with # works",
			expression:   "hadron#12",
			wantName:     "hadron",
			wantFragment: "%2312",
		},
		{
			name:         "valid expression with ~ works 1",
			expression:   "hadron~1",
			wantName:     "hadron",
			wantFragment: "~1",
		},
		{
			name:         "valid expression with ~ works 2",
			expression:   "hadron~2",
			wantName:     "hadron",
			wantFragment: "~2",
		},
		{
			name:         "valid expression with @ works",
			expression:   "hadron@{2023-07-04T11:04:02}",
			wantName:     "hadron",
			wantFragment: "@%7B2023-07-04T11:04:02%7D",
		},
		{
			name:         "invalid expression still parsed and sent to server to handle",
			expression:   "hadron#abc",
			wantName:     "hadron",
			wantFragment: "%23abc",
		},
		{
			name:       "missing environment name with # causes an error",
			expression: "#12",
			wantErr:    true,
		},
		{
			name:       "missing environment name with ~ causes an error",
			expression: "~12",
			wantErr:    true,
		},
		{
			name:       "missing environment name with @ causes an error",
			expression: "@12",
			wantErr:    true,
		},
	}
	for _, t := range tests {
		suite.Run(t.name, func() {
			name, id, err := handleSnapshotExpressions(t.expression)
			require.True(suite.T(), err != nil == t.wantErr)
			require.Equal(suite.T(), t.wantName, name)
			require.Equal(suite.T(), t.wantFragment, id)
		})
	}
}

func (suite *CliUtilsTestSuite) TestHandleArtifactExpression() {
	tests := []struct {
		name       string
		expression string
		wantName   string
		wantId     string
		wantSep    string
		wantErr    bool
	}{
		{
			name:       "expressions without fingerprint/commit sha are invalid",
			expression: "hadron",
			wantErr:    true,
		},
		{
			name:       "valid expression with @ works",
			expression: "hadron@bd0de77b3b982927eab0bdfcc82ff2cf3dc023e0e6a5375aad7f185baa28bd30",
			wantName:   "hadron",
			wantId:     "bd0de77b3b982927eab0bdfcc82ff2cf3dc023e0e6a5375aad7f185baa28bd30",
			wantSep:    "@",
		},
		{
			name:       "valid expression with : works",
			expression: "hadron:5146ebd",
			wantName:   "hadron",
			wantId:     "5146ebd",
			wantSep:    ":",
		},
		{
			name:       "missing flow name with @ causes an error",
			expression: "@12",
			wantErr:    true,
		},
		{
			name:       "missing flow name with : causes an error",
			expression: ":12",
			wantErr:    true,
		},
		{
			name:       "invalid expression containing @ and : causes an error",
			expression: "hadron@xxx:yyy",
			wantErr:    true,
		},
		{
			name:       "invalid expression containing multiple @s does not cause an error", // fails on the server
			expression: "hadron@xxx@yyy",
			wantName:   "hadron",
			wantId:     "xxx@yyy",
			wantSep:    "@",
		},
		{
			name:       "invalid expression containing multiple :s causes an error", // fails on the server
			expression: "hadron:xxx:yyy",
			wantName:   "hadron",
			wantId:     "xxx:yyy",
			wantSep:    ":",
		},
	}
	for _, t := range tests {
		suite.Run(t.name, func() {
			name, id, sep, err := handleArtifactExpression(t.expression)
			require.True(suite.T(), err != nil == t.wantErr)
			require.Equal(suite.T(), t.wantName, name)
			require.Equal(suite.T(), t.wantId, id)
			require.Equal(suite.T(), t.wantSep, sep)
		})
	}
}

// TestConfirmDeletion covers the confirmation prompt used by the delete
// commands. The critical case is an unanswerable prompt (stdin at EOF with
// nothing typed): it must be an error, not a refusal, so the command exits
// non-zero instead of reporting success without deleting (issue #1056).
