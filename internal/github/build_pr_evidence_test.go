package github

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/kosli-dev/cli/internal/types"
	"github.com/shurcooL/graphql"
	"github.com/stretchr/testify/require"
)

func mergedPREvidenceFields() prEvidenceFields {
	return prEvidenceFields{
		url:         "https://github.com/kosli-dev/cli/pull/671",
		mergeCommit: "0e723254516c841126e81f76100be57258ff1386",
		state:       "MERGED",
		author:      "tooky",
		createdAt:   "2026-03-01T09:00:00Z",
		title:       "title",
		headRef:     "feature",
		baseRef:     "main",
	}
}

// TestBuildPREvidence_RecordsAuthorNotCommitter is a regression test for
// server#5479. PR commit attestations were recording the git committer in the
// "author" field. For GitHub web-flow commits (applied suggestions, bot
// commits) the committer is "GitHub <noreply@github.com>", distinct from the
// real author — so the true author was being lost and the author_username
// dropped entirely (the committer has no associated GitHub user).
func TestBuildPREvidence_RecordsAuthorNotCommitter(t *testing.T) {
	node := graphqlCommitNode{}
	node.Commit.Oid = "0e723254516c841126e81f76100be57258ff1386"
	node.Commit.MessageHeadline = "Apply suggestions from code review"
	node.Commit.CommittedDate = "2026-03-01T12:00:00Z"
	node.Commit.URL = "https://github.com/kosli-dev/cli/commit/0e723254516c841126e81f76100be57258ff1386"

	// Author is the real person who wrote the change. The query no longer
	// fetches the committer at all (it would be GitHub's web-flow identity for
	// applied-suggestion / bot commits), so only the author is recorded.
	node.Commit.Author.Name = "Steve Tooke"
	node.Commit.Author.Email = "tooky@kosli.com"
	node.Commit.Author.User = &struct {
		Login graphql.String
	}{Login: "tooky"}

	evidence, err := buildPREvidence(prEvidenceFields{
		url:         "https://github.com/kosli-dev/cli/pull/671",
		mergeCommit: "0e723254516c841126e81f76100be57258ff1386",
		state:       "MERGED",
		author:      "tooky",
		createdAt:   "2026-03-01T11:00:00Z",
		title:       "Introduce kosli evaluate",
		headRef:     "introduce-kosli-evaluate",
		baseRef:     "main",
	},
		[]graphqlCommitNode{node},
		nil, nil,
	)
	require.NoError(t, err)
	require.Len(t, evidence.Commits, 1)

	c := evidence.Commits[0]
	require.Equal(t, "Steve Tooke <tooky@kosli.com>", c.Author,
		"the commit author (wire field author) must be the git author, not the committer")
	require.Equal(t, "tooky", c.AuthorUsername,
		"author_username must be the author's GitHub login, not the committer's (absent) one")
}

// The recorded timestamp follows the author date for rebased or applied-
// suggestion commits. GitHub can omit this field (server#5479).
func TestBuildPREvidence_CommitTimestamp(t *testing.T) {
	const committedDate = "2026-03-01T12:00:00Z"
	tests := []struct {
		name         string
		authoredDate graphql.String
		wantHour     int
	}{
		{name: "uses the authored date", authoredDate: "2026-03-01T10:00:00Z", wantHour: 10},
		{name: "falls back to the committed date", wantHour: 12},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := graphqlCommitNode{}
			node.Commit.Oid = "0e723254516c841126e81f76100be57258ff1386"
			node.Commit.AuthoredDate = test.authoredDate
			node.Commit.CommittedDate = committedDate

			evidence, err := buildPREvidence(mergedPREvidenceFields(), []graphqlCommitNode{node}, nil, nil)
			require.NoError(t, err)
			require.Len(t, evidence.Commits, 1)
			wantTimestamp := time.Date(2026, time.March, 1, test.wantHour, 0, 0, 0, time.UTC).Unix()
			require.Equal(t, wantTimestamp, evidence.Commits[0].Timestamp)
		})
	}
}

// TestBuildPREvidence_RecordsBaseRef verifies the PR's base (target) branch is
// captured, enabling a "merged into main" policy (server#5892).
func TestBuildPREvidence_RecordsBaseRef(t *testing.T) {
	evidence, err := buildPREvidence(prEvidenceFields{
		url:         "https://github.com/kosli-dev/cli/pull/671",
		mergeCommit: "0e723254516c841126e81f76100be57258ff1386",
		state:       "MERGED",
		author:      "tooky",
		createdAt:   "2026-03-01T09:00:00Z",
		title:       "title",
		headRef:     "feature-branch",
		baseRef:     "main",
	},
		nil, nil, nil,
	)
	require.NoError(t, err)
	require.Equal(t, "main", evidence.BaseRef,
		"base_ref must record the PR target branch")
}

// TestBuildPREvidence_RecordsCommitSignature verifies a verified commit
// signature is captured (server#5892, control 1.13).
func TestBuildPREvidence_RecordsCommitSignature(t *testing.T) {
	node := graphqlCommitNode{}
	node.Commit.Oid = "0e723254516c841126e81f76100be57258ff1386"
	node.Commit.MessageHeadline = "signed work"
	node.Commit.CommittedDate = "2026-03-01T12:00:00Z"
	node.Commit.Author.Name = "Steve Tooke"
	node.Commit.Author.Email = "tooky@kosli.com"
	node.Commit.Signature = &graphqlSignature{IsValid: true, State: "VALID"}

	evidence, err := buildPREvidence(mergedPREvidenceFields(),
		[]graphqlCommitNode{node}, nil, nil,
	)
	require.NoError(t, err)
	require.Len(t, evidence.Commits, 1)
	c := evidence.Commits[0]
	require.NotNil(t, c.Verified, "verified must be populated for a signed commit")
	require.True(t, *c.Verified, "verified must be true for a valid signature")
	require.NotNil(t, c.SignatureState)
	require.Equal(t, "VALID", *c.SignatureState)
}

// TestBuildPREvidence_EmptyAuthorIsPreserved verifies that when the PR
// creator's GitHub account has been deleted (Author.Login = ""), the empty
// string is preserved and serialised as "" rather than omitted, allowing the
// server to accept it directly.
func TestBuildPREvidence_EmptyAuthorIsPreserved(t *testing.T) {
	evidence, err := buildPREvidence(prEvidenceFields{
		url:         "https://github.com/kosli-dev/cli/pull/671",
		mergeCommit: "0e723254516c841126e81f76100be57258ff1386",
		state:       "MERGED",
		createdAt:   "2026-03-01T09:00:00Z",
		mergedAt:    "2026-03-01T12:00:00Z",
		title:       "Fix something",
		headRef:     "fix-branch",
		baseRef:     "main",
	},
		nil, nil, nil,
	)
	require.NoError(t, err)
	require.Equal(t, "", evidence.Author,
		"empty PR author login must be preserved so it is serialised as an empty string, not omitted")

	b, err := json.Marshal(evidence)
	require.NoError(t, err)
	require.Contains(t, string(b), `"author":""`,
		"empty author must be serialised, not omitted")
}

// TestBuildPREvidence_UnsignedCommitHasNoSignatureFields verifies an unsigned
// commit (no signature node) leaves verified/signature_state nil, so "unsigned"
// stays distinct from "present-but-invalid" (verified=false).
func TestBuildPREvidence_UnsignedCommitHasNoSignatureFields(t *testing.T) {
	node := graphqlCommitNode{}
	node.Commit.Oid = "0e723254516c841126e81f76100be57258ff1386"
	node.Commit.MessageHeadline = "unsigned work"
	node.Commit.CommittedDate = "2026-03-01T12:00:00Z"
	node.Commit.Author.Name = "Steve Tooke"
	node.Commit.Author.Email = "tooky@kosli.com"
	// node.Commit.Signature left nil — unsigned commit

	evidence, err := buildPREvidence(mergedPREvidenceFields(),
		[]graphqlCommitNode{node}, nil, nil,
	)
	require.NoError(t, err)
	require.Len(t, evidence.Commits, 1)
	require.Nil(t, evidence.Commits[0].Verified, "unsigned commit must leave verified nil")
	require.Nil(t, evidence.Commits[0].SignatureState)
	require.Nil(t, evidence.Commits[0].SignedByPlatform, "unsigned must stay distinct from signed by a person")
}

func reviewNode(login, state, submittedAt, commit string) graphqlReviewNode {
	r := graphqlReviewNode{State: graphql.String(state), SubmittedAt: graphql.String(submittedAt)}
	r.Author.Login = graphql.String(login)
	if commit != "" {
		r.Commit = &struct{ Oid graphql.String }{Oid: graphql.String(commit)}
	}
	return r
}

func TestBuildPREvidence_UnnamedReviewIsKeptOnlyAsAChangeRequest(t *testing.T) {
	evidence, err := buildPREvidence(prEvidenceFields{
		url:         "u",
		mergeCommit: "m",
		state:       "MERGED",
		author:      "tooky",
		createdAt:   "2026-03-01T09:00:00Z",
		title:       "title",
		headRef:     "feature",
		baseRef:     "main",
		headSHA:     "h",
	}, nil,
		[]graphqlReviewNode{
			reviewNode("", "COMMENTED", "2026-03-01T13:00:00Z", ""),
			reviewNode("ghost", "DISMISSED", "2026-03-01T13:00:00Z", ""),
			reviewNode("", "APPROVED", "2026-03-01T13:00:00Z", ""),
			reviewNode("ghost", "CHANGES_REQUESTED", "2026-03-01T13:00:00Z", ""),
		}, nil)
	require.NoError(t, err)
	require.Equal(t, []types.PRApprovals{{State: "CHANGES_REQUESTED", Timestamp: 1772370000}}, evidence.Reviews)
	require.Empty(t, evidence.Approvers)
}

func TestBuildPREvidence_RecordsWhichCommitAnApprovalCovered(t *testing.T) {
	evidence, err := buildPREvidence(prEvidenceFields{
		url:         "https://github.com/kosli-dev/cli/pull/671",
		mergeCommit: "0e723254516c841126e81f76100be57258ff1386",
		state:       "MERGED",
		author:      "tooky",
		createdAt:   "2026-03-01T09:00:00Z",
		title:       "title",
		headRef:     "feature",
		baseRef:     "main",
		headSHA:     "2222222222222222222222222222222222222222",
	},
		nil, []graphqlReviewNode{
			reviewNode("grace", "APPROVED", "2026-03-01T13:00:00Z", "1111111111111111111111111111111111111111"),
			reviewNode("ada", "APPROVED", "2026-03-01T13:00:00Z", ""),
		}, nil,
	)
	require.NoError(t, err)

	require.Equal(t, "2222222222222222222222222222222222222222", evidence.HeadSHA)
	require.Equal(t, []any{
		types.PRApprovals{Username: "grace", State: "APPROVED", Timestamp: 1772370000,
			CommitSHA: "1111111111111111111111111111111111111111"},
		types.PRApprovals{Username: "ada", State: "APPROVED", Timestamp: 1772370000},
	}, evidence.Approvers, "a review with no commit is kept, without a commit_sha")
}

// Sequence from kosli-dev/server PR 7200: approve, request changes, approve,
// all on one commit, plus a comment and a dismissal.
func TestBuildPREvidence_RecordsEveryReviewAndEachApprovalOnce(t *testing.T) {
	const c1 = "1111111111111111111111111111111111111111"
	evidence, err := buildPREvidence(prEvidenceFields{
		url:         "https://github.com/kosli-dev/cli/pull/671",
		mergeCommit: "0e723254516c841126e81f76100be57258ff1386",
		state:       "MERGED",
		author:      "tooky",
		createdAt:   "2026-03-01T09:00:00Z",
		title:       "title",
		headRef:     "feature",
		baseRef:     "main",
		headSHA:     c1,
	},
		nil, []graphqlReviewNode{
			reviewNode("grace", "APPROVED", "2026-03-01T13:00:00Z", c1),
			reviewNode("grace", "CHANGES_REQUESTED", "2026-03-01T14:00:00Z", c1),
			reviewNode("ada", "COMMENTED", "2026-03-01T14:30:00Z", c1),
			reviewNode("ada", "DISMISSED", "2026-03-01T14:45:00Z", c1),
			reviewNode("grace", "APPROVED", "2026-03-01T15:00:00Z", c1),
		}, nil,
	)
	require.NoError(t, err)

	require.Equal(t, []types.PRApprovals{
		{Username: "grace", State: "APPROVED", Timestamp: 1772370000, CommitSHA: c1},
		{Username: "grace", State: "CHANGES_REQUESTED", Timestamp: 1772373600, CommitSHA: c1},
		{Username: "ada", State: "COMMENTED", Timestamp: 1772375400, CommitSHA: c1},
		{Username: "ada", State: "DISMISSED", Timestamp: 1772376300, CommitSHA: c1},
		{Username: "grace", State: "APPROVED", Timestamp: 1772377200, CommitSHA: c1},
	}, evidence.Reviews)
	require.Equal(t, []any{
		types.PRApprovals{Username: "grace", State: "APPROVED", Timestamp: 1772377200, CommitSHA: c1},
	}, evidence.Approvers)
}

func TestBuildPREvidence_RecordsThatAPRHasNoReviews(t *testing.T) {
	evidence, err := buildPREvidence(mergedPREvidenceFields(),
		nil, nil, nil,
	)
	require.NoError(t, err)
	require.NotNil(t, evidence.Reviews, "no reviews is a fact, not a gap")
	require.Empty(t, evidence.Reviews)
}

func TestBuildPREvidence_RecordsWhoSignedACommit(t *testing.T) {
	node := graphqlCommitNode{}
	node.Commit.Oid = "0e723254516c841126e81f76100be57258ff1386"
	node.Commit.CommittedDate = "2026-03-01T12:00:00Z"
	node.Commit.Author.User = &struct{ Login graphql.String }{Login: "octocat"}
	node.Commit.Signature = &graphqlSignature{IsValid: true, State: "VALID"}

	evidence, err := buildPREvidence(mergedPREvidenceFields(),
		[]graphqlCommitNode{node}, nil,
		map[string]string{"0e723254516c841126e81f76100be57258ff1386": "tooky"},
	)
	require.NoError(t, err)
	require.Len(t, evidence.Commits, 1)
	c := evidence.Commits[0]
	require.Equal(t, "octocat", c.AuthorUsername)
	require.Equal(t, "tooky", c.SignerUsername)
	require.NotNil(t, c.SignedByPlatform)
	require.False(t, *c.SignedByPlatform)
}

func TestBuildPREvidence_PlatformSignature(t *testing.T) {
	const sha = "0e723254516c841126e81f76100be57258ff1386"
	tests := []struct {
		name           string
		signature      graphqlSignature
		signers        map[string]string
		wantSigner     string
		wantByPlatform bool
	}{
		{
			name:           "signed by GitHub",
			signature:      graphqlSignature{IsValid: true, State: "VALID", WasSignedByGitHub: true},
			signers:        map[string]string{sha: "web-flow"},
			wantSigner:     "web-flow",
			wantByPlatform: true,
		},
		{
			name:      "signature with no resolved signer",
			signature: graphqlSignature{IsValid: false, State: "UNKNOWN_KEY"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := graphqlCommitNode{}
			node.Commit.Oid = sha
			node.Commit.CommittedDate = "2026-03-01T12:00:00Z"
			node.Commit.Signature = &test.signature

			evidence, err := buildPREvidence(mergedPREvidenceFields(), []graphqlCommitNode{node}, nil, test.signers)
			require.NoError(t, err)
			require.Len(t, evidence.Commits, 1)
			commit := evidence.Commits[0]
			require.Equal(t, test.wantSigner, commit.SignerUsername)
			require.NotNil(t, commit.SignedByPlatform)
			require.Equal(t, test.wantByPlatform, *commit.SignedByPlatform)
		})
	}
}
