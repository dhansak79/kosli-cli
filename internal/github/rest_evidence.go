package github

import (
	"context"
	"fmt"

	gh "github.com/google/go-github/v93/github"
	"github.com/kosli-dev/cli/internal/types"
	"github.com/kosli-dev/cli/internal/utils"
)

func (c *GithubConfig) PREvidenceForCommitV1(commit string) ([]*types.PREvidence, error) {
	pullRequestsEvidence := []*types.PREvidence{}
	prs, err := c.PullRequestsForCommit(commit)
	if err != nil {
		return pullRequestsEvidence, err
	}
	for _, pr := range prs {
		evidence, err := c.newPRGithubEvidence(pr)
		if err != nil {
			return pullRequestsEvidence, err
		}
		pullRequestsEvidence = append(pullRequestsEvidence, evidence)
	}
	return pullRequestsEvidence, nil
}

// PullRequestsForCommit returns a list of pull requests for a specific commit
func (c *GithubConfig) PullRequestsForCommit(commit string) ([]*gh.PullRequest, error) {
	ctx := context.Background()
	client, err := NewGithubClientFromToken(ctx, c.Token, c.BaseURL, c.Debug)
	if err != nil {
		return []*gh.PullRequest{}, err
	}

	return c.listPullRequestsForCommit(ctx, client, commit, defaultMaxPages)
}

// listPullRequestsForCommit drains the PRs-for-commit endpoint. maxPages is a
// parameter so the cap is testable without 100 round trips.
func (c *GithubConfig) listPullRequestsForCommit(ctx context.Context, client *gh.Client,
	commit string, maxPages int) ([]*gh.PullRequest, error) {
	// Page starts at 1, not the zero value: at 0 the non-advancing guard below
	// cannot fire on the first response. page=1 is the server default anyway.
	opts := &gh.ListOptions{PerPage: restPageSize, Page: 1}
	all := []*gh.PullRequest{}
	for pages := 0; pages < maxPages; pages++ {
		pullrequests, resp, err := client.PullRequests.ListPullRequestsWithCommit(ctx, c.Org, c.Repository,
			commit, opts)
		if err != nil {
			return nil, err
		}
		all = append(all, pullrequests...)
		if resp.NextPage == 0 {
			return all, nil
		}
		if resp.NextPage <= opts.Page {
			return nil, fmt.Errorf("next page %d did not advance past page %d for commit %s",
				resp.NextPage, opts.Page, commit)
		}
		opts.Page = resp.NextPage
	}
	return nil, fmt.Errorf("aborting after %d pages of pull requests for commit %s", maxPages, commit)
}

// GetPullRequestApprovers returns a list of approvers for a given pull request
func (c *GithubConfig) GetPullRequestApprovers(number int) ([]string, error) {
	approvers := []string{}
	ctx := context.Background()
	client, err := NewGithubClientFromToken(ctx, c.Token, c.BaseURL, c.Debug)
	if err != nil {
		return approvers, err
	}
	return c.listApprovers(ctx, client, number, defaultMaxPages)
}

// listApprovers drains the reviews endpoint, keeping the logins that approved.
// maxPages is a parameter so the cap is testable without 100 round trips.
//
// ListReviews returns every review event, not just approvals, so the APPROVED
// filter has to run over all pages: an approval past page one was previously
// dropped outright (#1082).
func (c *GithubConfig) listApprovers(ctx context.Context, client *gh.Client,
	number, maxPages int) ([]string, error) {
	approvers := []string{}
	// Page starts at 1 for the same reason as above: the guard needs a floor it
	// can compare against on the first response.
	opts := &gh.ListOptions{PerPage: restPageSize, Page: 1}
	// A reviewer can approve more than once. These entries carry no timestamp,
	// so a repeated login adds nothing and is dropped.
	seen := map[string]bool{}
	for pages := 0; pages < maxPages; pages++ {
		reviews, resp, err := client.PullRequests.ListReviews(ctx, c.Org, c.Repository, number, opts)
		if err != nil {
			return nil, err
		}
		approvers = appendRESTApprovers(approvers, reviews, seen)
		if resp.NextPage == 0 {
			return approvers, nil
		}
		if resp.NextPage <= opts.Page {
			return nil, fmt.Errorf("next page %d did not advance past page %d for pull request %d",
				resp.NextPage, opts.Page, number)
		}
		opts.Page = resp.NextPage
	}
	return nil, fmt.Errorf("aborting after %d pages of reviews for pull request %d", maxPages, number)
}

func appendRESTApprovers(approvers []string, reviews []*gh.PullRequestReview, seen map[string]bool) []string {
	for _, review := range reviews {
		if review.GetState() != types.ReviewApproved {
			continue
		}
		login, keep := reviewer(review.GetUser().GetLogin(), review.GetState())
		if keep && !seen[login] {
			seen[login] = true
			approvers = append(approvers, login)
		}
	}
	return approvers
}

func (c *GithubConfig) newPRGithubEvidence(pr *gh.PullRequest) (*types.PREvidence, error) {
	evidence := &types.PREvidence{
		URL:         pr.GetHTMLURL(),
		MergeCommit: pr.GetMergeCommitSHA(),
		State:       pr.GetState(),
	}
	approvers, err := c.GetPullRequestApprovers(pr.GetNumber())
	if err != nil {
		return evidence, err
	}
	evidence.Approvers = utils.ConvertStringListToInterfaceList(approvers)
	return evidence, nil
}
