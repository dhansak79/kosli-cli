package bitbucket

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kosli-dev/cli/internal/requests"
	"github.com/kosli-dev/cli/internal/types"
)

// getPullRequestDetailsFromBitbucket gets the details of a pull request from the Bitbucket API
func (c *Config) getPullRequestDetailsFromBitbucket(apiURL, htmlURL, commit string, version int) (*types.PREvidence, error) {
	c.Logger.Debug("getting pull request details for %s", apiURL)
	evidence := &types.PREvidence{}

	reqParams := &requests.RequestParams{
		Method:   http.MethodGet,
		URL:      apiURL,
		Username: c.Username,
		Password: c.Password,
		Token:    c.AccessToken,
	}
	response, err := c.KosliClient.Do(reqParams)
	if err != nil {
		return evidence, err
	}
	if response.Resp.StatusCode != http.StatusOK {
		return evidence, fmt.Errorf("failed to get PR details, got %s instead of HTTP 200 OK", requests.HTTPStatus(response.Resp.StatusCode))
	}

	var details map[string]any
	if err := json.Unmarshal([]byte(response.Body), &details); err != nil {
		return evidence, err
	}
	evidence.URL = htmlURL
	evidence.MergeCommit = commit
	evidence.State = str(details, "state")
	participants, err := objects(details, "participants", "pull request "+apiURL)
	if err != nil {
		return evidence, err
	}
	evidence.Approvers, err = c.pullRequestApprovers(participants, version)
	if err != nil {
		return evidence, err
	}
	if version == 2 {
		return evidence, c.addV2Evidence(evidence, details, participants, apiURL)
	}
	return evidence, nil
}

func (c *Config) addV2Evidence(evidence *types.PREvidence, details map[string]any, participants []map[string]any, apiURL string) error {
	evidence.Author = str(obj(details, "author"), "display_name")
	createdAt, err := parseRFC3339NanoTimestamp(str(details, "created_on"), "created_on")
	if err != nil {
		return err
	}
	evidence.CreatedAt = createdAt
	mergedAt, err := parseRFC3339NanoTimestamp(str(details, "updated_on"), "updated_on")
	if err != nil {
		return err
	}
	evidence.MergedAt = mergedAt
	evidence.Title = str(details, "title")
	evidence.HeadRef = bitbucketBranchName(details, "source")
	evidence.BaseRef = bitbucketBranchName(details, "destination")

	prID, ok := details["id"].(float64)
	if !ok {
		return fmt.Errorf("the pull request at %s has no id", apiURL)
	}
	evidence.Commits, err = c.getPullRequestCommitsFromBitbucket(int(prID))
	if err != nil {
		return err
	}
	evidence.Reviews, err = bitbucketReviews(participants)
	return err
}

// bitbucketBranchName extracts a branch name from a Bitbucket PR response for
// the given side: "source" for the head branch, "destination" for the base.
func bitbucketBranchName(prData map[string]any, side string) string {
	return str(obj(obj(prData, side), "branch"), "name")
}
