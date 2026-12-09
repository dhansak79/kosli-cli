package main

import (
	"os"
	"path/filepath"
	"testing"
)

// downloadMainScanData downloads the report-task.txt from the latest
// main branch SonarCloud scan of cyber-dojo_differ.
// Returns the directory containing report-task.txt, the CE task URL, and the revision.
func downloadMainScanData(t *testing.T) (workDir, ceTaskURL, revision string) {
	t.Helper()
	workDir = downloadGitHubArtifact(t, "sonar-main-report-task")
	parsed := parseReportTask(t, filepath.Join(workDir, sonarReportTaskName))
	if parsed.ceTaskURL == "" {
		t.Fatalf("ceTaskUrl not found in main scan report-task.txt")
	}

	// Get the revision from the latest SonarCloud analysis
	revision = getLatestAnalysisRevision(t)
	return workDir, parsed.ceTaskURL, revision
}

// downloadPRScanData downloads the report-task.txt from the latest
// SonarCloud PR scan of cyber-dojo_differ.
// Returns the directory containing report-task.txt, the PR key, and the CE task URL.
func downloadPRScanData(t *testing.T) (workDir, prKey, ceTaskURL string) {
	t.Helper()
	workDir = downloadGitHubArtifact(t, "sonar-pr-report-task")
	parsed := parseReportTask(t, filepath.Join(workDir, sonarReportTaskName))
	if parsed.prKey == "" {
		t.Fatalf("pullRequest not found in PR scan report-task.txt")
	}
	if parsed.ceTaskURL == "" {
		t.Fatalf("ceTaskUrl not found in PR scan report-task.txt")
	}
	return workDir, parsed.prKey, parsed.ceTaskURL
}

// getLatestAnalysisRevision fetches the most recent main branch analysis revision
// from SonarCloud for the cyber-dojo_differ project.
func getLatestAnalysisRevision(t *testing.T) string {
	t.Helper()

	var result struct {
		Analyses []struct {
			Revision string `json:"revision"`
		} `json:"analyses"`
	}
	client := sonarFixtureClient{token: os.Getenv("KOSLI_SONAR_API_TOKEN")}
	client.getJSON(t, "https://sonarcloud.io/api/project_analyses/search?project=cyber-dojo_differ&ps=1", &result)
	if len(result.Analyses) == 0 {
		t.Fatalf("no analyses found for cyber-dojo_differ on SonarCloud")
	}
	return result.Analyses[0].Revision
}

// getPRAnalysisRevision fetches the commit SonarCloud analysed for the given pull
// request of cyber-dojo_differ. project_analyses/search does not list PR analyses.
func getPRAnalysisRevision(t *testing.T, prKey string) string {
	t.Helper()

	var result struct {
		PullRequests []struct {
			Key    string `json:"key"`
			Commit struct {
				SHA string `json:"sha"`
			} `json:"commit"`
		} `json:"pullRequests"`
	}
	client := sonarFixtureClient{token: os.Getenv("KOSLI_SONAR_API_TOKEN")}
	client.getJSON(t, "https://sonarcloud.io/api/project_pull_requests/list?project=cyber-dojo_differ", &result)
	for _, pr := range result.PullRequests {
		if pr.Key == prKey {
			return pr.Commit.SHA
		}
	}
	t.Fatalf("pull request %s not found for cyber-dojo_differ on SonarCloud", prKey)
	return ""
}
