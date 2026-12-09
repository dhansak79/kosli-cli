package sonar

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// These are the structs for the response from the project_pull_requests/list API
type PullRequestsResponse struct {
	PullRequests []PullRequestInfo `json:"pullRequests"`
	Errors       []Error           `json:"errors,omitempty"`
}

type PullRequestInfo struct {
	Key          string   `json:"key"`
	Branch       string   `json:"branch"`
	AnalysisDate string   `json:"analysisDate"`
	Commit       PRCommit `json:"commit"`
}

type PRCommit struct {
	SHA string `json:"sha"`
}

func (lookup *scanLookup) loadPullRequest(config *SonarConfig) error {
	if lookup.result.PullRequest == "" {
		return nil
	}
	if err := lookup.readPullRequest(lookup.result.PullRequest); err != nil {
		return err
	}
	if revision := config.expectedPRRevision(); revision != "" && lookup.result.Revision != revision {
		return fmt.Errorf("analysis for pull request %s of project %s is of revision %s, not %s.\nThe scan for that revision may still be being processed by SonarQube, try again later.\nOtherwise check the revision is correct", config.PullRequest, lookup.project.Key, lookup.result.Revision, config.Revision)
	}
	return nil
}

// SonarQube keeps only a pull request's latest analysis, which is the previous
// push's until the current scan is processed (#1192). The CLI supplies an
// expected revision only for a pull request the user explicitly selected.
func (config *SonarConfig) expectedPRRevision() string {
	if config.PullRequest == "" {
		return ""
	}
	return config.Revision
}

// readPullRequest retrieves the revision and analysis date for a pull request scan
// from the project_pull_requests/list API. This is needed because the project_analyses/search
// API does not return PR analyses on SonarCloud.
func (lookup *scanLookup) readPullRequest(prKey string) error {
	prURL, err := sonarURL(lookup.result.ServerUrl, "api/project_pull_requests/list", url.Values{"project": {lookup.project.Key}})
	if err != nil {
		return err
	}
	prResponse, err := lookup.client.Get(prURL)
	if err != nil {
		return err
	}
	defer func() { _ = prResponse.Body.Close() }()

	prData := &PullRequestsResponse{}
	err = json.NewDecoder(prResponse.Body).Decode(prData)
	if err != nil {
		return sonarResponseError(prResponse.StatusCode)
	}

	if prData.Errors != nil {
		return fmt.Errorf("SonarQube error: %s", prData.Errors[0].Msg)
	}

	for _, pr := range prData.PullRequests {
		if pr.Key == prKey {
			lookup.result.AnalysedAt = pr.AnalysisDate
			lookup.result.Revision = pr.Commit.SHA
			return nil
		}
	}

	return fmt.Errorf("pull request %s not found for project %s on %s", prKey, lookup.project.Key, lookup.result.ServerUrl)
}
