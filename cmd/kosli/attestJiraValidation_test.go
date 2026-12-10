package main

import (
	"fmt"
)

func (suite *AttestJiraCommandTestSuite) jiraArgumentCases() []cmdTestCase {
	return []cmdTestCase{
		{
			wantError: true,
			name:      "01 fails when more arguments are provided",
			cmd:       fmt.Sprintf("attest jira foo bar %s", suite.defaultKosliArguments),
			golden:    "Error: accepts at most 1 arg(s), received 2 [foo bar]\n",
		},
		{
			wantError: true,
			name:      "02 fails when missing required flags",
			cmd:       fmt.Sprintf("attest jira foo -t file %s", suite.defaultKosliArguments),
			golden:    "Error: required flag(s) \"commit\", \"jira-base-url\", \"name\" not set\n",
		},
		{
			wantError: true,
			name:      "03 fails when missing --commit flag",
			cmd: fmt.Sprintf(`attest jira foo -t file --name bar
							--jira-base-url https://kosli-test.atlassian.net
							--jira-api-token secret
							%s`, suite.defaultKosliArguments),
			golden: "Error: required flag(s) \"commit\" not set\n",
		},
		{
			wantError: true,
			name:      "04 fails when both --fingerprint and --artifact-type",
			cmd:       fmt.Sprintf("attest jira testdata/file1 --fingerprint xxxx --artifact-type file --name bar --commit HEAD --origin-url http://www.example.com %s", suite.defaultKosliArguments),
			golden:    "Error: only one of --fingerprint, --artifact-type is allowed\n",
		},
		{
			wantError: true,
			name:      "05 fails when --fingerprint is not valid",
			cmd:       fmt.Sprintf("attest jira --name foo --fingerprint xxxx --commit HEAD --origin-url http://www..com %s", suite.defaultKosliArguments),
			golden:    "Error: xxxx is not a valid SHA256 fingerprint. It should match the pattern ^([a-f0-9]{64})$\nUsage: kosli attest jira [IMAGE-NAME | FILE-PATH | DIR-PATH] [flags]\n",
		},
		{
			wantError: true,
			name:      "06 attesting against an artifact that does not exist fails",
			cmd: fmt.Sprintf(`attest jira --fingerprint 1234e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9
								--name foo
								--repo-root %s
								--jira-base-url https://kosli-test.atlassian.net
								%s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "Error: Artifact with fingerprint 1234e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9 does not exist in trail \"test-123\" of flow \"attest-jira\" belonging to organization \"docs-cmd-test-user\"\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "test commit",
			},
		},
	}
}

func (suite *AttestJiraCommandTestSuite) jiraInvalidAttestationNameCase() cmdTestCase {
	return cmdTestCase{
		wantError: true,
		name:      "26 fails when --name has invalid dot format",
		cmd:       fmt.Sprintf("attest jira --name .foo --commit HEAD --jira-base-url https://kosli-test.atlassian.net %s", suite.defaultKosliArguments),
		golden:    "Error: failed to parse attestation name: invalid attestation name format: .foo\n",
	}
}
