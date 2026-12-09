package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// GetRepoInnerID fetches a repo by name and returns its Kosli inner id
// (the `id` field), which is the identifier used to tag the repo.
func GetRepoInnerID(org, repoName string, t *testing.T) string {
	t.Helper()
	id, err := fetchRepoInnerID(org, repoName, "")
	require.NoError(t, err, "repo inner id should be resolved without error")
	return id
}
