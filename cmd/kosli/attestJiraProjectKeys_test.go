package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func (suite *AttestJiraCommandTestSuite) jiraProjectKeyCases() []cmdTestCase {
	return []cmdTestCase{
		{
			name: "19 can specify the jira project key",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-project-key EX
					--jira-project-key ABC
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "20 can specify lower case and underscore jira project key",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-project-key low
					--jira-project-key A99
					--jira-project-key A_99
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "low-1 test commit",
			},
		},
		{
			// cobra splits the list with encoding/csv, which does not trim, so without
			// normalisation the " EX" fragment fails validation and the command never
			// reaches the matcher. --assert carries the rest of the path end to end.
			name: "20b can specify jira project keys as a comma-separated list with spaces",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-project-key "ABC, EX"
					--repo-root %s
					--assert %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			// --assert so this covers the whole path rather than validation alone: the
			// success line above is printed either way, but a padded key that reached the
			// matcher unusable would find no references and fail the assert.
			name: "20c a jira project key padded with spaces is accepted",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-project-key " EX "
					--repo-root %s
					--assert %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			wantError: true,
			name:      "21 fails with an invalid Jira project key specified",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-project-key 1AB
					--jira-project-key AB-44
					--repo-root %s %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "Error: invalid Jira project keys: [\"1AB\" \"AB-44\"]\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
	}
}

func TestNormaliseJiraProjectKeys(t *testing.T) {
	for _, tc := range []struct {
		name        string
		projectKeys []string
		want        []string
	}{
		{
			// cobra splits on the comma without trimming, so this is what
			// --jira-project-key "ABC, DEF" actually delivers
			name:        "a space after the comma is trimmed",
			projectKeys: []string{"ABC", " DEF"},
			want:        []string{"ABC", "DEF"},
		},
		{
			name:        "space on both sides is trimmed",
			projectKeys: []string{" EX "},
			want:        []string{"EX"},
		},
		{
			name:        "tabs and newlines are trimmed",
			projectKeys: []string{"\tEX", "ABC\n"},
			want:        []string{"EX", "ABC"},
		},
		{
			name:        "keys that need no trimming are left alone",
			projectKeys: []string{"ABC", "low", "A_99"},
			want:        []string{"ABC", "low", "A_99"},
		},
		{
			// a trailing comma yields an empty fragment, which stays empty so that
			// validateJiraProjectKeys still rejects it
			name:        "an empty key stays empty",
			projectKeys: []string{"ABC", ""},
			want:        []string{"ABC", ""},
		},
		{
			name:        "a whitespace-only key becomes empty and is still rejected downstream",
			projectKeys: []string{"ABC", " "},
			want:        []string{"ABC", ""},
		},
		{
			name:        "no keys is left alone",
			projectKeys: []string{},
			want:        []string{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := &attestJiraOptions{projectKeys: tc.projectKeys}
			o.normaliseJiraProjectKeys()
			require.Equal(t, tc.want, o.projectKeys)
		})
	}
}

// TestValidateJiraProjectKeys pins that validation normalises the keys itself, rather than
// relying on its caller to have done it, and that a key which is only whitespace is named in
// the error instead of rendering as nothing.
func TestValidateJiraProjectKeys(t *testing.T) {
	for _, tc := range []struct {
		name        string
		projectKeys []string
		wantErr     string
		wantKeys    []string
	}{
		{
			name:        "a padded key is accepted and left trimmed",
			projectKeys: []string{" EX "},
			wantKeys:    []string{"EX"},
		},
		{
			name:        "a padded comma-separated list is accepted",
			projectKeys: []string{"ABC", " EX"},
			wantKeys:    []string{"ABC", "EX"},
		},
		{
			name:        "an invalid key is still rejected, and quoted",
			projectKeys: []string{"1AB", "AB-44"},
			wantErr:     `invalid Jira project keys: ["1AB" "AB-44"]`,
		},
		{
			name:        "a whitespace-only key is named in the error rather than rendering as nothing",
			projectKeys: []string{"ABC", " "},
			wantErr:     `invalid Jira project keys: [""]`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := &attestJiraOptions{projectKeys: tc.projectKeys}
			err := o.validateJiraProjectKeys()
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantKeys, o.projectKeys)
		})
	}
}
