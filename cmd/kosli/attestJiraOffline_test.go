package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kosli-dev/cli/internal/testHelpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const jiraOfflineCommand = "attest jira --name change --flow flow --trail trail --org org"

func TestAttestJiraOfflineRejectsInvalidFlags(t *testing.T) {
	const auth = " --jira-pat fixture-token"
	base := jiraOfflineCommand + " --commit HEAD --api-token DRY_RUN --jira-base-url http://127.0.0.1:1"
	tests := []struct {
		name  string
		flags string
		want  string
	}{
		{"too many artifact arguments", auth + " one two", "accepts at most 1 arg(s)"},
		{"empty organization", auth + " --org=''", "flag '--org' was given an empty value"},
		{"two fingerprint sources", auth + " --fingerprint xxx --artifact-type file", "only one of --fingerprint, --artifact-type is allowed"},
		{"missing Jira credentials", "", "at least one of --jira-pat, --jira-api-token is required"},
		{"API token without username", " --jira-api-token fixture-token", "at least one of --jira-pat, --jira-username is required"},
		{"PAT and API token together", auth + " --jira-api-token fixture-token", "only one of --jira-pat, --jira-api-token is allowed"},
		{"PAT and username together", auth + " --jira-username fixture-user", "only one of --jira-pat, --jira-username is allowed"},
		{"trailer and secondary source", auth + " --jira-trailer Jira --jira-secondary-source EX-5", "only one of --jira-trailer, --jira-secondary-source is allowed"},
		{"empty trailer key", auth + " --jira-trailer=:", "flag '--jira-trailer' was given an empty value"},
		{"malformed trailer key", auth + " --jira-trailer=Jira:Issue", "trailer keys cannot contain colons or whitespace"},
		{"invalid redaction", auth + " --redact-commit-info invalid", "invalid is not an allowed value for --redact-commit-info"},
		{"invalid fingerprint", auth + " --fingerprint invalid", "invalid is not a valid SHA256 fingerprint"},
		{"registry flags on a file", auth + " --artifact-type file --registry-username fixture-user testdata/file1", "only applicable when --artifact-type is 'docker' or 'oci'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, output, _, _, err := executeCommandC(base + test.flags)
			require.ErrorContains(t, err, test.want)
			require.NotContains(t, output, "THIS IS A DRY-RUN")
		})
	}
}

func jiraOfflineCommit(t *testing.T, message string) string {
	t.Helper()
	repoRoot := t.TempDir()
	_, worktree, fs, err := testHelpers.InitializeGitRepo(repoRoot)
	require.NoError(t, err)
	sha, err := testHelpers.CommitToRepo(worktree, fs, message)
	require.NoError(t, err)
	return fmt.Sprintf(" --repo-root %q --commit %s", repoRoot, sha)
}

func TestAttestJiraOfflineReportsPreparationErrors(t *testing.T) {
	base := jiraOfflineCommand + " --api-token DRY_RUN --jira-pat fixture-token --jira-base-url http://127.0.0.1:1"
	t.Run("commit unavailable", func(t *testing.T) {
		_, _, _, _, err := executeCommandC(base + fmt.Sprintf(" --repo-root %q --commit HEAD", t.TempDir()))
		require.ErrorContains(t, err, "The commit is required to search for Jira issue keys")
	})
	t.Run("invalid project key", func(t *testing.T) {
		_, _, _, _, err := executeCommandC(base + jiraOfflineCommit(t, "EX-1 change") + " --jira-project-key 1EX")
		require.ErrorContains(t, err, `invalid Jira project keys: ["1EX"]`)
	})
}

func TestAttestJiraOfflineTrailerSelection(t *testing.T) {
	tests := []struct {
		name, message, flags, warning string
		issue                         string
	}{
		{"only the final trailer is searched", "EX-99 in the summary\n\nJira: EX-1", " --ignore-branch-match", "--ignore-branch-match has no effect", "EX-1"},
		{"missing trailer", "plain commit", "", "trailer 'Jira' was not found", ""},
		{"trailer in an earlier paragraph", "Jira: EX-1\n\nplain commit", "", "outside the last block of the commit message", ""},
		{"empty trailer value", "plain commit\n\nJira:", "", "trailer 'Jira' was found but had no value", ""},
		{"no issue key", "plain commit\n\nJira: not-a-key", "", "did not contain valid Jira issue keys", ""},
		{"project excludes the issue", "plain commit\n\nJira: EX-1", " --jira-project-key OTHER", "did not match project filter [OTHER]", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				assert.Equal(t, test.issue, path.Base(r.URL.Path))
				w.Header().Set("Content-Type", "application/json")
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"key": test.issue}))
			}))
			t.Cleanup(server.Close)
			command := jiraOfflineCommand + jiraOfflineCommit(t, test.message) +
				" --assert --api-token DRY_RUN --jira-trailer Jira --jira-pat fixture-token --jira-base-url " + server.URL + test.flags
			_, output, _, stderr, err := executeCommandC(command)
			require.NoError(t, err)
			require.Contains(t, stderr, test.warning)
			if test.issue == "" {
				require.Zero(t, requests.Load())
				require.Contains(t, output, `"jira_results": []`)
				return
			}
			require.EqualValues(t, 1, requests.Load())
			require.Contains(t, output, `"issue_id": "`+test.issue+`"`)
		})
	}
}

func TestAttestJiraOfflineRecordsMixedResultsBeforeAssert(t *testing.T) {
	jiraServer := httptest.NewServer(http.HandlerFunc(jiraMixedLookupResponses))
	t.Cleanup(jiraServer.Close)
	posted := make(chan string, 1)
	kosliServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v2/attestations/org/flow/trail/trail/jira", r.URL.Path)
		select {
		case posted <- r.FormValue("data_json"):
		default:
			t.Error("the same Jira attestation was submitted more than once")
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(kosliServer.Close)
	command := jiraOfflineCommand + jiraOfflineCommit(t, "EX-1 EX-2 EX-3 EX-4") +
		" --assert --api-token fixture-kosli --jira-pat fixture-jira --host " + kosliServer.URL + " --jira-base-url " + jiraServer.URL
	_, output, _, stderr, err := executeCommandC(command)
	require.ErrorContains(t, err, "missing or unconfirmed Jira issues from references found in commit message or branch name")
	require.Contains(t, output, "jira attestation 'change' is reported to trail: trail")
	require.Contains(t, stderr, "could not confirm EX-3, EX-4 in Jira")
	require.Equal(t, 1, strings.Count(err.Error(), "\n\treason: "))
	require.Contains(t, err.Error(), "EX-1: issue found\n\tEX-2: issue not found\n\tEX-3: issue not confirmed\n\tEX-4: issue not confirmed")
	require.Len(t, posted, 1)
	var payload JiraAttestationPayload
	require.NoError(t, json.Unmarshal([]byte(<-posted), &payload))
	require.Len(t, payload.JiraResults, 4)
	for i, result := range payload.JiraResults {
		require.Equal(t, fmt.Sprintf("EX-%d", i+1), result.IssueID)
		require.Equal(t, i == 0, result.IssueExists)
	}
}

func jiraMixedLookupResponses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch path.Base(r.URL.Path) {
	case "EX-1":
		_, _ = io.WriteString(w, `{"key":"EX-1"}`)
		return
	case "EX-3", "EX-4":
		w.Header().Set("X-AUSERNAME", "anonymous")
	}
	w.WriteHeader(http.StatusNotFound)
	_, _ = io.WriteString(w, `{"errorMessages":["no matching issue"]}`)
}

func TestAttestJiraOfflineReturnsLookupFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"errorMessages":["fixture unavailable"]}`)
	}))
	t.Cleanup(server.Close)
	command := jiraOfflineCommand + jiraOfflineCommit(t, "EX-1 change") +
		" --api-token DRY_RUN --jira-pat fixture-token --jira-base-url " + server.URL
	_, output, _, _, err := executeCommandC(command)
	require.ErrorContains(t, err, "503 Service Unavailable")
	require.NotContains(t, output, "THIS IS A DRY-RUN")
}
