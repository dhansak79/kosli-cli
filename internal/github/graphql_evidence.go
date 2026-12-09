package github

import (
	"context"
	"fmt"
	"io"

	"github.com/kosli-dev/cli/internal/types"
	"github.com/shurcooL/graphql"
)

// PREvidenceForCommitHybrid tries PREvidenceForCommitV2 first. If it returns
// no results it falls back to V1 REST discovery (immediately consistent) +
// PREvidenceByPRNumber for each PR found, preserving all rich V2 fields.
func (c *GithubConfig) PREvidenceForCommitHybrid(commit string) ([]*types.PREvidence, error) {
	prs, err := c.PREvidenceForCommitV2(commit)
	if err != nil {
		return nil, err
	}
	if len(prs) > 0 {
		return prs, nil
	}

	// V2 returned nothing — fall back to REST discovery.
	restPRs, err := c.PullRequestsForCommit(commit)
	if err != nil {
		return nil, err
	}

	result := []*types.PREvidence{}
	for _, pr := range restPRs {
		evidence, err := c.PREvidenceByPRNumber(pr.GetNumber())
		if err != nil {
			return nil, err
		}
		result = append(result, evidence)
	}
	return result, nil
}

// PREvidenceByPRNumber fetches full PR evidence for a single PR number via
// GraphQL. Returns an error when the PR does not exist.
func (c *GithubConfig) PREvidenceByPRNumber(prNumber int) (*types.PREvidence, error) {
	ctx := context.Background()

	client, err := c.newGraphQLClient(ctx)
	if err != nil {
		return nil, err
	}

	var query struct {
		Repository struct {
			PullRequest *struct {
				Title       graphql.String
				State       graphql.String
				HeadRefName graphql.String
				BaseRefName graphql.String
				URL         graphql.String
				CreatedAt   graphql.String
				MergedAt    graphql.String
				MergeCommit *struct {
					Oid graphql.String
				}
				Author struct {
					Login graphql.String
				}
				HeadRefOid graphql.String
				Commits    graphqlCommitPage `graphql:"commits(first: 100, after: $commitCursor)"`
				Reviews    graphqlReviewPage `graphql:"reviews(first: 100, states: [APPROVED, CHANGES_REQUESTED, COMMENTED, DISMISSED], after: $reviewCursor)"`
			} `graphql:"pullRequest(number: $prNumber)"`
		} `graphql:"repository(owner: $owner, name: $repo)"`
	}

	variables := map[string]any{
		"owner":        graphql.String(c.Org),
		"repo":         graphql.String(c.Repository),
		"prNumber":     graphql.Int(prNumber),
		"commitCursor": (*graphql.String)(nil),
		"reviewCursor": (*graphql.String)(nil),
	}

	run := c.queryWithRetry(client)
	if err := run(ctx, &query, variables); err != nil {
		return nil, err
	}

	pr := query.Repository.PullRequest
	if pr == nil {
		return nil, fmt.Errorf("could not find pull request %d in %s/%s", prNumber, c.Org, c.Repository)
	}

	mergeCommit := ""
	if pr.MergeCommit != nil {
		mergeCommit = string(pr.MergeCommit.Oid)
	}

	seed := prEvidenceSeed{
		ref: prRef{Owner: c.Org, Repo: c.Repository, Number: prNumber},
		fields: prEvidenceFields{
			url:         string(pr.URL),
			mergeCommit: mergeCommit,
			state:       string(pr.State),
			author:      string(pr.Author.Login),
			createdAt:   string(pr.CreatedAt),
			mergedAt:    string(pr.MergedAt),
			title:       string(pr.Title),
			headRef:     string(pr.HeadRefName),
			baseRef:     string(pr.BaseRefName),
			headSHA:     string(pr.HeadRefOid),
		},
		commits: pr.Commits,
		reviews: pr.Reviews,
	}
	return c.evidenceFromPages(ctx, client.Query, run, seed)
}

type associatedPullRequest struct {
	Number graphql.Int
	// Follow-up page queries resolve the PR by number, so they
	// need the repo it actually lives in, not the configured one.
	Repository struct {
		Name  graphql.String
		Owner struct {
			Login graphql.String
		}
	}
	Title       graphql.String
	State       graphql.String
	HeadRefName graphql.String
	BaseRefName graphql.String
	URL         graphql.String
	CreatedAt   graphql.String
	MergedAt    graphql.String
	HeadRefOid  graphql.String

	Author struct {
		Login graphql.String
	}

	Commits graphqlCommitPage `graphql:"commits(first: 100, after: $commitCursor)"`

	Reviews graphqlReviewPage `graphql:"reviews(first: 100, states: [APPROVED, CHANGES_REQUESTED, COMMENTED, DISMISSED], after: $reviewCursor)"`
}

func (c *GithubConfig) PREvidenceForCommitV2(commit string) ([]*types.PREvidence, error) {
	ctx := context.Background()
	pullRequestsEvidence := []*types.PREvidence{}

	client, err := c.newGraphQLClient(ctx)
	if err != nil {
		return pullRequestsEvidence, err
	}

	var query struct {
		Repository *struct {
			Object struct {
				Commit struct {
					AssociatedPullRequests struct {
						Nodes []*associatedPullRequest
						// Intentionally not paginated, so no cursor is selected: a
						// commit with more than 100 associated PRs is not a realistic
						// case, and draining it would mean nesting a page walk per
						// PR page (#1082).
					} `graphql:"associatedPullRequests(first: 100)"`
				} `graphql:"... on Commit"`
			} `graphql:"object(oid: $commitSHA)"`
		} `graphql:"repository(owner: $owner, name: $repo)"`
	}

	variables := map[string]any{
		"owner":        graphql.String(c.Org),
		"repo":         graphql.String(c.Repository),
		"commitSHA":    GitObjectID(commit),
		"commitCursor": (*graphql.String)(nil),
		"reviewCursor": (*graphql.String)(nil),
	}

	if err := client.Query(ctx, &query, variables); err != nil {
		return pullRequestsEvidence, err
	}
	if query.Repository == nil {
		return pullRequestsEvidence, fmt.Errorf("could not find repository %s/%s", c.Org, c.Repository)
	}
	prs, err := nonNull(query.Repository.Object.Commit.AssociatedPullRequests.Nodes, "associatedPullRequests", "commit "+commit)
	if err != nil {
		return pullRequestsEvidence, err
	}

	// Only the follow-up pages retry; the initial query keeps its fail-fast
	// behaviour, which callers already depend on.
	retrying := c.queryWithRetry(client)
	for _, pr := range prs {
		seed := pr.evidenceSeed(commit)
		// A node can live in a repo this token cannot read. That failure is
		// permanent, and it is the likely one here, so cross-repo pages trade
		// the retry ladder away rather than spend 60s reaching it — at the
		// cost of not retrying a genuine blip on those pages either.
		run := retrying
		if !c.owns(seed.ref) {
			run = client.Query
		}
		evidence, err := c.evidenceFromPages(ctx, client.Query, run, seed)
		if err != nil {
			return pullRequestsEvidence, err
		}
		pullRequestsEvidence = append(pullRequestsEvidence, evidence)
	}
	return pullRequestsEvidence, nil
}

func (pr associatedPullRequest) evidenceSeed(commit string) prEvidenceSeed {
	return prEvidenceSeed{
		ref: prRef{
			Owner:  string(pr.Repository.Owner.Login),
			Repo:   string(pr.Repository.Name),
			Number: int(pr.Number),
		},
		fields: prEvidenceFields{
			// A commit-SHA lookup records the queried SHA as the merge commit.
			url:         string(pr.URL),
			mergeCommit: commit,
			state:       string(pr.State),
			author:      string(pr.Author.Login),
			createdAt:   string(pr.CreatedAt),
			mergedAt:    string(pr.MergedAt),
			title:       string(pr.Title),
			headRef:     string(pr.HeadRefName),
			baseRef:     string(pr.BaseRefName),
			headSHA:     string(pr.HeadRefOid),
		},
		commits: pr.Commits,
		reviews: pr.Reviews,
	}
}

type graphqlCommitPage struct {
	Nodes    []*graphqlCommitNode
	PageInfo pageInfo
}

type graphqlReviewPage struct {
	Nodes    []*graphqlReviewNode
	PageInfo pageInfo
}

type prEvidenceSeed struct {
	ref     prRef
	fields  prEvidenceFields
	commits graphqlCommitPage
	reviews graphqlReviewPage
}

// evidenceFromPages runs the follow-up pages with the caller's retry policy.
// Signer batches receive the raw query because they apply their own retry and
// partial-response policy.
func (c *GithubConfig) evidenceFromPages(ctx context.Context, query, runPage graphqlQueryFunc,
	seed prEvidenceSeed) (*types.PREvidence, error) {
	commits, err := c.allPRCommits(ctx, runPage, seed.ref, seed.commits.Nodes, seed.commits.PageInfo)
	if err != nil {
		return nil, err
	}
	reviews, err := c.allPRReviews(ctx, runPage, seed.ref, seed.reviews.Nodes, seed.reviews.PageInfo)
	if err != nil {
		return nil, err
	}
	signers, err := c.signerLogins(ctx, query, commits)
	if err != nil {
		return nil, err
	}
	return buildPREvidence(seed.fields, commits, reviews, signers)
}

type GitObjectID string

func (v GitObjectID) MarshalGQL(w io.Writer) {
	if _, err := fmt.Fprintf(w, `"%s"`, string(v)); err != nil {
		// Log warning for output error
		fmt.Printf("warning: failed to write GitObjectID: %v\n", err)
	}
}

// nonNull returns items as values. A null item is an entry the reply could
// not give, so it fails rather than being skipped. owner says what the list
// belongs to.
func nonNull[T any](items []*T, list, owner string) ([]T, error) {
	out := make([]T, 0, len(items))
	for i, item := range items {
		if item == nil {
			return nil, fmt.Errorf("%s[%d] for %s is null in the GitHub reply", list, i, owner)
		}
		out = append(out, *item)
	}
	return out, nil
}
