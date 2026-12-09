package bitbucket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/kosli-dev/cli/internal/requests"
	"github.com/kosli-dev/cli/internal/types"
)

// defaultMaxPages bounds commit paging so next links that cycle end in an
// error. It is set far above the pages a real pull request needs.
const defaultMaxPages = 1000

// getPullRequestCommitsFromBitbucket gets the commits of a pull request from the Bitbucket API
func (c *Config) getPullRequestCommitsFromBitbucket(prID int) ([]types.Commit, error) {
	url, err := url.JoinPath("https://api.bitbucket.org/2.0/repositories", c.Workspace, c.Repository, "pullrequests", strconv.Itoa(prID), "commits")
	if err != nil {
		return nil, err
	}
	c.Logger.Debug("getting pull request commits from %s", url)

	allCommits := []types.Commit{}
	currentURL := url

	for pages := 0; currentURL != ""; pages++ {
		if pages == defaultMaxPages {
			return nil, fmt.Errorf("aborting after %d pages of commits for pull request %d", defaultMaxPages, prID)
		}
		responseData, err := c.getCommitPage(currentURL)
		if err != nil {
			return nil, err
		}

		commits, err := objects(responseData, "values", fmt.Sprintf("pull request %d, page %d", prID, pages+1))
		if err != nil {
			return nil, err
		}

		allCommits, err = appendPullRequestCommits(allCommits, commits, prID)
		if err != nil {
			return nil, err
		}

		currentURL = str(responseData, "next")
		if currentURL == "" {
			break
		}
		c.Logger.Debug("fetching next page of commits from %s", currentURL)
	}

	return allCommits, nil
}

func (c *Config) getCommitPage(pageURL string) (map[string]any, error) {
	reqParams := &requests.RequestParams{
		Method:   http.MethodGet,
		URL:      pageURL,
		Username: c.Username,
		Password: c.Password,
		Token:    c.AccessToken,
	}
	response, err := c.KosliClient.Do(reqParams)
	if err != nil {
		return nil, err
	}
	if response.Resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get PR commits, got %s instead of HTTP 200 OK", requests.HTTPStatus(response.Resp.StatusCode))
	}
	var page map[string]any
	if err := json.Unmarshal([]byte(response.Body), &page); err != nil {
		return nil, err
	}
	return page, nil
}

func appendPullRequestCommits(commits []types.Commit, page []map[string]any, prID int) ([]types.Commit, error) {
	for _, entry := range page {
		hash := str(entry, "hash")
		if hash == "" {
			return nil, fmt.Errorf("commit %d for pull request %d has no hash", len(commits), prID)
		}
		timestamp, err := parseRFC3339NanoTimestamp(str(entry, "date"), "date")
		if err != nil {
			return nil, err
		}
		commits = append(commits, types.Commit{
			SHA:       hash,
			Message:   str(entry, "message"),
			Author:    str(obj(entry, "author"), "raw"),
			Timestamp: timestamp,
			URL:       str(obj(obj(entry, "links"), "html"), "href"),
		})
	}
	return commits, nil
}
