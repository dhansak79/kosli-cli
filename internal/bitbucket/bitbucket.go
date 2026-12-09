package bitbucket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/requests"
	"github.com/kosli-dev/cli/internal/types"
)

type Config struct {
	Username    string
	Password    string
	AccessToken string
	Workspace   string
	Repository  string
	Logger      *logger.Logger
	KosliClient *requests.Client
	Assert      bool
}

func (c *Config) ProviderAndLabel() (string, string) {
	return "bitbucket", "pull request"
}

// This is the old implementation, it will be removed after the PR payload is enhanced for Bitbucket
func (c *Config) PREvidenceForCommitV1(commit string) ([]*types.PREvidence, error) {
	return c.getPullRequestsFromBitbucketApi(commit, 1)
}

func (c *Config) PREvidenceForCommitHybrid(commit string) ([]*types.PREvidence, error) {
	return c.PREvidenceForCommitV2(commit)
}

// This is the new implementation, it will be used for Bitbucket
func (c *Config) PREvidenceForCommitV2(commit string) ([]*types.PREvidence, error) {
	return c.getPullRequestsFromBitbucketApi(commit, 2)
}

func (c *Config) getPullRequestsFromBitbucketApi(commit string, version int) ([]*types.PREvidence, error) {
	pullRequestsEvidence := []*types.PREvidence{}

	url, err := url.JoinPath("https://api.bitbucket.org/2.0/repositories", c.Workspace, c.Repository, "commit", commit, "pullrequests")
	if err != nil {
		return pullRequestsEvidence, err
	}
	c.Logger.Debug("getting pull requests from %s", url)

	reqParams := &requests.RequestParams{
		Method:   http.MethodGet,
		URL:      url,
		Username: c.Username,
		Password: c.Password,
		Token:    c.AccessToken,
	}
	response, err := c.KosliClient.Do(reqParams)
	if err != nil {
		return pullRequestsEvidence, err
	}
	switch response.Resp.StatusCode {
	case 200:
		pullRequestsEvidence, err = c.parseBitbucketResponse(commit, response, version)
		if err != nil {
			return pullRequestsEvidence, err
		}
	case 202:
		return pullRequestsEvidence, fmt.Errorf("repository pull requests are still being indexed, please retry")
	case 404:
		return pullRequestsEvidence, fmt.Errorf("repository does not exist or pull requests are not indexed." +
			"Please make sure Pull Request Commit Links app is installed")
	default:
		return pullRequestsEvidence, fmt.Errorf("failed to get pull requests from Bitbucket: %v", response.Body)
	}
	return pullRequestsEvidence, nil
}

// parseBitbucketResponse parses the response from the Bitbucket API and returns the pull requests evidence
func (c *Config) parseBitbucketResponse(commit string, response *requests.HTTPResponse, version int) ([]*types.PREvidence, error) {
	pullRequestsEvidence := []*types.PREvidence{}
	var responseData map[string]any
	err := json.Unmarshal([]byte(response.Body), &responseData)
	if err != nil {
		return pullRequestsEvidence, err
	}
	pullRequests, err := objects(responseData, "values", "commit "+commit)
	if err != nil {
		return pullRequestsEvidence, err
	}
	for _, pr := range pullRequests {
		links := obj(pr, "links")
		apiURL := str(obj(links, "self"), "href")
		if apiURL == "" {
			return pullRequestsEvidence, fmt.Errorf("a pull request in the Bitbucket reply has no links.self.href")
		}
		evidence, err := c.getPullRequestDetailsFromBitbucket(apiURL, str(obj(links, "html"), "href"), commit, version)
		if err != nil {
			return pullRequestsEvidence, err
		}
		pullRequestsEvidence = append(pullRequestsEvidence, evidence)
	}

	return pullRequestsEvidence, nil
}
