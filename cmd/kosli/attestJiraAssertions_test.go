package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/kosli-dev/cli/internal/jira"
	"github.com/kosli-dev/cli/internal/testHelpers"
	"github.com/stretchr/testify/require"
)

func (suite *AttestJiraCommandTestSuite) jiraAssertionCases() []cmdTestCase {
	return []cmdTestCase{
		{
			wantError: true,
			name:      "22 if no matching issue exists, assert fails with a non-zero exit code",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--jira-project-key ABC
					--repo-root %s
					--assert %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\nError: no Jira references are found in commit message or branch name\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			name: "23 assert works and exits with zero code if issue exists",
			cmd: fmt.Sprintf(`attest jira --name bar
					--jira-base-url https://kosli-test.atlassian.net
					--repo-root %s
					--assert %s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "jira attestation 'bar' is reported to trail: test-123\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			wantError: true,
			name:      "24 if there is a server error, this is output even when assert fails due to no matching issue",
			cmd: fmt.Sprintf(`attest jira --fingerprint 1234e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9
								--name foo
								--repo-root %s
								--jira-project-key ABC
								--jira-base-url https://kosli-test.atlassian.net
								--assert
								%s`, suite.tmpDir, suite.defaultKosliArguments),
			golden: "Error: Artifact with fingerprint 1234e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9 does not exist in trail \"test-123\" of flow \"attest-jira\" belonging to organization \"docs-cmd-test-user\"\nError: no Jira references are found in commit message or branch name\n",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "EX-1 test commit",
			},
		},
		{
			wantError: true,
			name:      "25 if there is a server error, this is output even when assert fails due to non-existing issue",
			cmd: fmt.Sprintf(`attest jira --fingerprint 1234e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9
								--name foo
								--repo-root %s
								--jira-base-url https://kosli-test.atlassian.net
								--assert
								%s`, suite.tmpDir, suite.defaultKosliArguments),
			goldenRegex: "Error: Artifact with fingerprint 1234e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9 does not exist in trail \"test-123\" of flow \"attest-jira\" belonging to organization \"docs-cmd-test-user\"\nError: missing Jira issues from references found in commit message or branch name.*",
			additionalConfig: jiraTestsAdditionalConfig{
				commitMessage: "SAMI-1 test commit",
			},
		},
	}
}

func TestJiraAssertHeadline(t *testing.T) {
	for _, tc := range []struct {
		name        string
		missing     int
		unconfirmed int
		want        string
	}{
		{
			// every lookup was answered, so the long-standing wording is the accurate one
			name:    "all missing",
			missing: 2,
			want:    "missing Jira issues",
		},
		{
			name:        "none answered",
			unconfirmed: 2,
			want:        "unconfirmed Jira issues",
		},
		{
			name:        "some missing, some unanswered",
			missing:     1,
			unconfirmed: 1,
			want:        "missing or unconfirmed Jira issues",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, jiraAssertHeadline(tc.missing, tc.unconfirmed))
		})
	}
}

func TestJiraUnconfirmedWarning(t *testing.T) {
	// three keys sharing one cause, as an expired token produces: stated once, not per key
	warning := jiraUnconfirmedWarning(
		[]string{"EX-1", "EX-2", "EX-3"},
		[]string{"Jira did not accept the username user@example.com and API token"})

	require.Equal(t, "could not confirm EX-1, EX-2, EX-3 in Jira: Jira did not accept the username user@example.com and API token."+
		" Unconfirmed issues are counted as not found in the attestation.", warning)
	require.Equal(t, 1, strings.Count(warning, "did not accept"))
}

// TestAttestJiraWarnsOnUnconfirmedIssue covers the wiring from an unanswered lookup to the
// warning the user sees. It runs against a fake Jira in dry-run mode, so it needs neither
// Jira credentials nor a Kosli server.
func TestAttestJiraWarnsOnUnconfirmedIssue(t *testing.T) {
	// a 404 that says the request was handled as anonymous, which is what Jira answers
	// once the API token has expired
	jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-AUSERNAME", "anonymous")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errorMessages":["Issue does not exist or you do not have permission to see it."]}`))
	}))
	defer jiraServer.Close()

	tmpDir, err := os.MkdirTemp("", "testDir")
	require.NoError(t, err)
	defer func() {
		require.NoError(t, os.RemoveAll(tmpDir), "failed to remove temp dir %s", tmpDir)
	}()

	_, workTree, fs, err := testHelpers.InitializeGitRepo(tmpDir)
	require.NoError(t, err)
	commitSha, err := testHelpers.CommitToRepo(workTree, fs, "EX-1 fix the thing")
	require.NoError(t, err)

	_, _, _, errOut, err := executeCommandC(fmt.Sprintf(`attest jira --name foo --flow flow --trail trail
		--org org --api-token DRY_RUN --repo-root %s --commit %s
		--jira-base-url %s --jira-username user@example.com --jira-api-token secret`,
		tmpDir, commitSha, jiraServer.URL))
	require.NoError(t, err)
	require.Contains(t, errOut, "could not confirm EX-1 in Jira")
	require.Contains(t, errOut, "user@example.com")
	require.NotContains(t, errOut, "secret", "the API token must not appear in the warning")
}

// TestAttestJiraAssertNamesUnconfirmedIssues covers the --assert failure as a whole - the
// headline, the per-issue lines and the reasons are assembled in run(), and the assert block
// is guarded by !global.DryRun, so the dry-run test above never reaches it.
func TestAttestJiraAssertNamesUnconfirmedIssues(t *testing.T) {
	// the 404 an expired token produces
	jiraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-AUSERNAME", "anonymous")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errorMessages":["Issue does not exist or you do not have permission to see it."]}`))
	}))
	defer jiraServer.Close()

	// accepts the attestation, so the run gets as far as the assert block
	kosliServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer kosliServer.Close()

	tmpDir, err := os.MkdirTemp("", "testDir")
	require.NoError(t, err)
	defer func() {
		require.NoError(t, os.RemoveAll(tmpDir), "failed to remove temp dir %s", tmpDir)
	}()

	_, workTree, fs, err := testHelpers.InitializeGitRepo(tmpDir)
	require.NoError(t, err)
	commitSha, err := testHelpers.CommitToRepo(workTree, fs, "EX-1 fix the thing")
	require.NoError(t, err)

	_, _, _, errOut, err := executeCommandC(fmt.Sprintf(`attest jira --name foo --flow flow --trail trail
		--org org --host %s --api-token %s --assert --repo-root %s --commit %s
		--jira-base-url %s --jira-username user@example.com --jira-api-token secret`,
		kosliServer.URL,
		"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJpZCI6ImNkNzg4OTg5In0.e8i_lA_QrEhFncb05Xw6E_tkCHU9QfcY4OLTVUCHffY",
		tmpDir, commitSha, jiraServer.URL))

	require.Error(t, err)
	require.Contains(t, errOut, "Error: unconfirmed Jira issues from references found in commit message or branch name")
	require.Contains(t, errOut, "\n\tEX-1: issue not confirmed")
	require.Contains(t, errOut, "\n\treason: Jira did not accept the username user@example.com and API token")
	// the count a swapped argument would put here instead
	require.NotContains(t, errOut, "missing Jira issues")
}

func TestJiraIssueLogLine(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result *jira.JiraIssueInfo
		want   string
	}{
		{
			name:   "a found issue",
			result: &jira.JiraIssueInfo{LookupStatus: jira.IssueFound, IssueExists: true},
			want:   "issue found",
		},
		{
			name:   "a missing issue",
			result: &jira.JiraIssueInfo{LookupStatus: jira.IssueMissing},
			want:   "issue not found",
		},
		{
			// the reason is reported once for the run, so it is not repeated per line
			name:   "an unanswered lookup is not claimed to be missing",
			result: &jira.JiraIssueInfo{LookupStatus: jira.LookupUnverified, LookupReason: "no response from Jira at https://example.atlassian.net: timeout"},
			want:   "issue not confirmed",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, jiraIssueLogLine(tc.result))
		})
	}
}
