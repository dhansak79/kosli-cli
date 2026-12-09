package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const sonarArtifactsURL = "https://api.github.com/repos/cyber-dojo/differ/actions/artifacts"

// downloadGitHubArtifact downloads the named scan artifact from cyber-dojo/differ
// and extracts its report-task.txt into a test-owned directory.
func downloadGitHubArtifact(t *testing.T, artifactName string) string {
	t.Helper()
	dir := t.TempDir()
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	require.NotEmpty(t, token, "GH_TOKEN or GITHUB_TOKEN must be set to download artifacts from GitHub")
	client := sonarFixtureClient{token: token}

	id := findSonarArtifactID(t, &client, artifactName)
	archive := filepath.Join(dir, "artifact.zip")
	saveSonarArtifactZip(t, &client, id, archive)
	require.NoErrorf(t, extractSonarReportTask(archive, dir), "extract %s artifact", artifactName)
	return dir
}

func findSonarArtifactID(t *testing.T, client *sonarFixtureClient, artifactName string) int {
	t.Helper()
	var result struct {
		Artifacts []struct {
			ID      int  `json:"id"`
			Expired bool `json:"expired"`
		} `json:"artifacts"`
	}
	client.getJSON(t, sonarArtifactsURL+"?name="+artifactName+"&per_page=1", &result)
	require.NotEmptyf(t, result.Artifacts, "no %s artifact found in cyber-dojo/differ", artifactName)
	require.Falsef(t, result.Artifacts[0].Expired, "%s artifact has expired", artifactName)
	return result.Artifacts[0].ID
}

func saveSonarArtifactZip(t *testing.T, client *sonarFixtureClient, id int, path string) {
	t.Helper()
	body := client.open(t, fmt.Sprintf("%s/%d/zip", sonarArtifactsURL, id))
	defer func() { _ = body.Close() }()
	require.NoError(t, writeSonarFixtureFile(path, body))
}
