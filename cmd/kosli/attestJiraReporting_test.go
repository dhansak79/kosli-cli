package main

import (
	"fmt"
)

func (suite *AttestJiraCommandTestSuite) jiraIssueAndArtifactCases() []cmdTestCase {
	return []cmdTestCase{
		{
			wantError: true,
			name:      "07 assert for non-existing Jira issue gives an error",
			cmd: fmt.Sprintf(`attest jira --name jira-validation
					--jira-base-url https://kosli-test.atlassian.net
					--repo-root %s
					--assert %s`, suite.tmpDir, suite.defaultKosliArguments),
			goldenRegex: "Error: missing Jira issues from references found in commit message or branch name.*",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "SAMI-1 test commit",
			},
		},
		{
			name: "08 can attest jira against an artifact using artifact name and --artifact-type",
			cmd: fmt.Sprintf(`attest jira testdata/file1 --artifact-type file --name foo
								--jira-base-url https://kosli-test.atlassian.net
								--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'foo' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "09 can attest jira when the issue doesn't exist",
			cmd: fmt.Sprintf(`attest jira testdata/file1 --artifact-type file --name foo
								--jira-base-url https://kosli-test.atlassian.net
								--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'foo' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-999 test commit",
			},
		},
		{
			name: "10 can attest jira against an artifact using artifact name and --artifact-type when --name does not exist in the trail template",
			cmd: fmt.Sprintf(`attest jira testdata/file1 --artifact-type file --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "11 can attest jira against an artifact using --fingerprint",
			cmd: fmt.Sprintf(`attest jira --fingerprint 7509e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9 --name foo
					--jira-base-url https://kosli-test.atlassian.net
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'foo' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
	}
}

func (suite *AttestJiraCommandTestSuite) jiraTrailAndTemplateCases() []cmdTestCase {
	return []cmdTestCase{
		{
			name: "12 can attest jira against a trail",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "13 can attest jira against a trail with summary and description from jira issue fields",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-issue-fields "summary,description"
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "14 can attest jira against a trail when name is not found in the trail template",
			cmd: fmt.Sprintf(`attest jira --name additional
				--jira-base-url https://kosli-test.atlassian.net
				--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'additional' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "15 can attest jira against an artifact it is created using dot syntax in --name",
			cmd: fmt.Sprintf(`attest jira --name cli.foo
					--jira-base-url https://kosli-test.atlassian.net
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'foo' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
	}
}

func (suite *AttestJiraCommandTestSuite) jiraAttachmentCases() []cmdTestCase {
	return []cmdTestCase{
		{
			name: "16 can attest jira against a trail with attachment and external-url",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--attachments testdata/file1 --external-url foo=https://foo.com --external-url bar=https://bar.com
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "17 can attest jira against a trail with external-url and external-fingerprint",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--external-url foo=https://foo.com --external-fingerprint foo=7509e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			wantError: true,
			name:      "18 fails when external-url and external-fingerprint labels don't match",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--external-url foo=https://foo.com --external-fingerprint bar=7509e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "Error: bar in --external-fingerprint does not match any labels in --external-url\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
	}
}
