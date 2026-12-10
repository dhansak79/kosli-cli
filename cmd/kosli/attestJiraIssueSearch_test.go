package main

import (
	"fmt"
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/stretchr/testify/require"
)

func (suite *AttestJiraCommandTestSuite) jiraTrailerSourceCases() []cmdTestCase {
	return []cmdTestCase{
		{
			name: "27 can attest jira using --jira-trailer to extract issue key from commit trailer",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--assert
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change\n\nJira: EX-1\nOna-Environment-Id: ONA-999",
			},
		},
		{
			name: "28 --jira-trailer with no matching trailer produces no issue IDs (non-compliant but reported)",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] trailer 'Jira' was not found in the commit message\njira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change with no jira trailer",
			},
		},
		{
			wantError: true,
			name:      "29 --jira-trailer with --assert fails when trailer is absent",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--assert
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] trailer 'Jira' was not found in the commit message\njira attestation 'bar' is reported to trail: test-123\nError: no Jira references are found in trailer 'Jira'\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change with no jira trailer",
			},
		},
		{
			wantError: true,
			name:      "30 --jira-trailer and --jira-secondary-source are mutually exclusive",
			cmd:       fmt.Sprintf("attest jira --name bar --jira-base-url https://kosli-test.atlassian.net --jira-trailer Jira --jira-secondary-source foo --commit HEAD --repo-root %s %s", suite.tmpDir, suite.defaultKosliArguments),
			golden:    "Error: only one of --jira-trailer, --jira-secondary-source is allowed\n",
		},
		{
			wantError: true,
			name:      "31 --jira-trailer with a blank-ish value is rejected",
			cmd:       fmt.Sprintf("attest jira --name bar --jira-base-url https://kosli-test.atlassian.net --jira-trailer : --commit HEAD --repo-root %s %s", suite.tmpDir, suite.defaultKosliArguments),
			golden:    "Error: flag '--jira-trailer' was given an empty value\n",
		},
		{
			wantError: true,
			name:      "32 --jira-trailer with an internal colon is rejected",
			cmd:       fmt.Sprintf("attest jira --name bar --jira-base-url https://kosli-test.atlassian.net --jira-trailer A:B --commit HEAD --repo-root %s %s", suite.tmpDir, suite.defaultKosliArguments),
			golden:    "Error: flag '--jira-trailer' is not a valid trailer key: trailer keys cannot contain colons or whitespace\n",
		},
	}
}

func (suite *AttestJiraCommandTestSuite) jiraTrailerWarningCases() []cmdTestCase {
	return []cmdTestCase{
		{
			name: "33 --jira-trailer warns when trailer key is present but value is empty",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] trailer 'Jira' was found but had no value\njira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change\n\nJira:",
			},
		},
		{
			name: "34 --jira-trailer warns when trailer value is present but not a valid Jira key",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] trailer 'Jira' values [not-a-key] did not contain valid Jira issue keys\njira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change\n\nJira: not-a-key",
			},
		},
		{
			name: "35 --ignore-branch-match warns that it has no effect in trailer mode",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--ignore-branch-match
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] --ignore-branch-match has no effect when --jira-trailer is set\njira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change\n\nJira: EX-1",
			},
		},
		{
			wantError: true,
			name:      "36 --jira-trailer does not scan branch name even when branch contains a Jira key",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--assert
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] trailer 'Jira' was not found in the commit message\njira attestation 'bar' is reported to trail: test-123\nError: no Jira references are found in trailer 'Jira'\n",
			additionalConfig: jiraTestsAdditionalConfig{
				branchName:    "EX-1-some-feature",
				commitMessage: "fix: some change with no jira trailer",
			},
		},
		{
			name: "37 --jira-trailer warns when trailer value does not match --jira-project-key filter",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--jira-project-key ABC
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] trailer 'Jira' values [EX-1] did not match project filter [ABC]\njira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "fix: some change\n\nJira: EX-1",
			},
		},
		{
			name: "38 --jira-trailer warns when trailer key exists outside the last block",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-trailer Jira
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "[warning] a 'Jira' line was found outside the last block of the commit message and was ignored\njira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "feat: thing (#123)\n\n* wip\n\nJira: EX-1\n\n* address review",
			},
		},
	}
}

func TestJiraSearchText(t *testing.T) {
	commitInfo := &gitview.CommitInfo{
		BasicCommitInfo: gitview.BasicCommitInfo{
			Message: "EX-1 fix the thing",
			Branch:  "bugfix/EX-2",
		},
	}
	for _, tc := range []struct {
		name              string
		secondarySource   string
		ignoreBranchMatch bool
		want              string
	}{
		{
			name: "the commit message and the branch name are searched",
			want: "EX-1 fix the thing\nbugfix/EX-2",
		},
		{
			name:              "the branch name is skipped when ignoreBranchMatch is set",
			ignoreBranchMatch: true,
			want:              "EX-1 fix the thing",
		},
		{
			name:            "a secondary source is appended",
			secondarySource: "EX-3",
			want:            "EX-1 fix the thing\nbugfix/EX-2\nEX-3",
		},
		{
			name:              "a secondary source is appended without the branch name",
			secondarySource:   "EX-3",
			ignoreBranchMatch: true,
			want:              "EX-1 fix the thing\nEX-3",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, jiraSearchText(commitInfo, tc.secondarySource, tc.ignoreBranchMatch))
		})
	}
}
