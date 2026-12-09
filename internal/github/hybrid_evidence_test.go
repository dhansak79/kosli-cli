package github

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kosli-dev/cli/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPREvidenceForCommitHybrid_FetchesFullEvidenceAfterRESTDiscovery(t *testing.T) {
	steps := []struct {
		method        string
		path          string
		queryPart     string
		variablesPart string
		reply         string
	}{
		{
			method:        http.MethodPost,
			path:          "/api/graphql",
			queryPart:     "associatedPullRequests(first: 100)",
			variablesPart: `"commitSHA":"abc123"`,
			reply:         `{"data":{"repository":{"object":{"associatedPullRequests":{"nodes":[]}}}}}`,
		},
		{
			method: http.MethodGet,
			path:   "/api/v3/repos/test-org/test-repo/commits/abc123/pulls",
			reply:  `[{"number":1}]`,
		},
		{
			method:        http.MethodPost,
			path:          "/api/graphql",
			queryPart:     "pullRequest(number: $prNumber)",
			variablesPart: `"prNumber":1`,
			reply: byPRNumberResponse(
				connectionJSON([]string{commitNodeJSON("head-sha")}, ""),
				connectionJSON([]string{reviewNodeJSON("reviewer")}, ""),
			),
		},
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index := int(requests.Add(1)) - 1
		if index >= len(steps) {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		step := steps[index]
		assert.Equal(t, step.method, r.Method)
		assert.Equal(t, step.path, r.URL.Path)
		if step.queryPart != "" {
			body, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			assert.Contains(t, string(body), step.queryPart)
			assert.Contains(t, string(body), step.variablesPart)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, step.reply)
	}))
	t.Cleanup(server.Close)
	config := newRestConfig(server.URL)
	config.Sleep = func(time.Duration) {}

	result, err := config.PREvidenceForCommitHybrid("abc123")
	require.NoError(t, err)
	require.EqualValues(t, len(steps), requests.Load())
	require.Len(t, result, 1)
	evidence := result[0]
	require.Equal(t, "merge-sha", evidence.MergeCommit)
	require.Equal(t, "A PR", evidence.Title)
	require.Len(t, evidence.Commits, 1)
	require.Equal(t, "head-sha", evidence.Commits[0].SHA)
	require.Equal(t, []any{types.PRApprovals{
		Username:  "reviewer",
		State:     types.ReviewApproved,
		Timestamp: time.Date(2026, time.March, 1, 13, 0, 0, 0, time.UTC).Unix(),
	}}, evidence.Approvers)
}
