package github

import (
	"fmt"
	"time"

	"github.com/kosli-dev/cli/internal/types"
	"github.com/shurcooL/graphql"
)

// graphqlCommitNode is the shared GraphQL node type for commits on a PR,
// used in both PREvidenceByPRNumber and PREvidenceForCommitV2.
type graphqlCommitNode struct {
	Commit struct {
		ID              graphql.String
		Oid             graphql.String
		MessageHeadline graphql.String
		CommittedDate   graphql.String
		AuthoredDate    graphql.String
		URL             graphql.String
		Author          struct {
			Name  graphql.String
			Email graphql.String
			User  *struct {
				Login graphql.String
			}
		}
		Signature *graphqlSignature
	}
}

type graphqlSignature struct {
	IsValid graphql.Boolean
	State   graphql.String
	// No Signer: a signer GitHub can't resolve fails the whole query, so
	// signerLogins fetches it separately.
	WasSignedByGitHub graphql.Boolean
}

// graphqlReviewNode is the shared GraphQL node type for reviews on a PR.
// PENDING is never queried: it is unsubmitted, so it has no submittedAt.
type graphqlReviewNode struct {
	Author struct {
		Login graphql.String
	}
	State       graphql.String
	SubmittedAt graphql.String
	// Commit is the PR's head commit when the review was given.
	Commit *struct {
		Oid graphql.String
	}
}

// prEvidenceFields holds the PR metadata returned by both GraphQL entry
// points. The caller resolves the merge commit according to the lookup used.
type prEvidenceFields struct {
	url         string
	mergeCommit string
	state       string
	author      string
	createdAt   string
	mergedAt    string
	title       string
	headRef     string
	baseRef     string
	headSHA     string
}

func buildPREvidence(fields prEvidenceFields, commitNodes []graphqlCommitNode, reviewNodes []graphqlReviewNode,
	signers map[string]string) (*types.PREvidence, error) {
	createdAt, err := unixTime(fields.createdAt)
	if err != nil {
		return nil, err
	}
	mergedAt, err := unixTime(fields.mergedAt)
	if err != nil {
		return nil, err
	}
	commits, err := commitEvidence(commitNodes, fields.headRef, signers)
	if err != nil {
		return nil, err
	}
	reviews, err := reviewEvidence(reviewNodes)
	if err != nil {
		return nil, err
	}

	return &types.PREvidence{
		URL:         fields.url,
		MergeCommit: fields.mergeCommit,
		State:       fields.state,
		Author:      fields.author,
		CreatedAt:   createdAt,
		MergedAt:    mergedAt,
		Title:       fields.title,
		HeadRef:     fields.headRef,
		HeadSHA:     fields.headSHA,
		BaseRef:     fields.baseRef,
		Commits:     commits,
		Reviews:     reviews,
		Approvers:   types.ApprovalsFrom(reviews),
	}, nil
}

func commitEvidence(nodes []graphqlCommitNode, branch string, signers map[string]string) ([]types.Commit, error) {
	commits := make([]types.Commit, 0, len(nodes))
	for _, node := range nodes {
		commit, err := node.evidence()
		if err != nil {
			return nil, err
		}
		commit.Branch = branch
		commit.SignerUsername = signers[commit.SHA]
		commits = append(commits, commit)
	}
	return commits, nil
}

func (node graphqlCommitNode) evidence() (types.Commit, error) {
	raw := node.Commit
	// Use the author date to match the recorded author identity and fall back
	// to the committed date if the API omits it (server#5479).
	date := raw.AuthoredDate
	if date == "" {
		date = raw.CommittedDate
	}
	timestamp, err := unixTime(string(date))
	if err != nil {
		return types.Commit{}, err
	}
	commit := types.Commit{
		SHA:       string(raw.Oid),
		Message:   string(raw.MessageHeadline),
		Timestamp: timestamp,
		URL:       string(raw.URL),
	}
	if raw.Author.User != nil {
		commit.AuthorUsername = string(raw.Author.User.Login)
	}
	// A commit with no author is recorded as "", without empty brackets.
	if raw.Author.Name != "" || raw.Author.Email != "" {
		commit.Author = fmt.Sprintf("%s <%s>", raw.Author.Name, raw.Author.Email)
	}
	if raw.Signature != nil {
		raw.Signature.apply(&commit)
	}
	return commit, nil
}

func (signature graphqlSignature) apply(commit *types.Commit) {
	// Leave the fields nil for unsigned commits so policies can distinguish
	// them from commits with an invalid signature (server#5892).
	verified := bool(signature.IsValid)
	state := string(signature.State)
	signedByPlatform := bool(signature.WasSignedByGitHub)
	commit.Verified = &verified
	commit.SignatureState = &state
	commit.SignedByPlatform = &signedByPlatform
}

func reviewEvidence(nodes []graphqlReviewNode) ([]types.PRApprovals, error) {
	reviews := make([]types.PRApprovals, 0, len(nodes))
	for _, node := range nodes {
		login, keep := reviewer(string(node.Author.Login), string(node.State))
		if !keep {
			continue
		}
		review, err := node.evidence(login)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}

func (node graphqlReviewNode) evidence(login string) (types.PRApprovals, error) {
	submittedAt, err := unixTime(string(node.SubmittedAt))
	if err != nil {
		return types.PRApprovals{}, err
	}
	review := types.PRApprovals{
		Username:  login,
		State:     string(node.State),
		Timestamp: submittedAt,
	}
	if node.Commit != nil {
		review.CommitSHA = string(node.Commit.Oid)
	}
	return review, nil
}

// reviewer returns a review's login and whether to keep the review. GitHub
// sends a deleted account as a null author or as the "ghost" login. Policies
// read reviews as well as approvers, so a review with no account is kept only
// as a change request: dropping that would read as none given.
func reviewer(login, state string) (string, bool) {
	if login == "ghost" {
		login = ""
	}
	return login, login != "" || state == types.ReviewChangesRequested
}

// unixTime parses a GitHub timestamp. A null one reads as "" and gives 0.
func unixTime(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return 0, err
	}
	return t.Unix(), nil
}
