package gitview

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func (suite *GitViewTestSuite) TestCommitsBetween() {
	for i, t := range []struct {
		name                    string
		newestCommit            string
		oldestCommit            string
		commitsNumber           int
		expectedNumberOfCommits int
		expectError             bool
	}{
		{
			name:                    "can list commits when the repo has only one commit and newest == oldest",
			commitsNumber:           1,
			newestCommit:            "HEAD",
			oldestCommit:            "HEAD",
			expectedNumberOfCommits: 1,
		},
		{
			name:                    "can list commits when the repo has 3 commits and newest == oldest",
			commitsNumber:           3,
			newestCommit:            "HEAD",
			oldestCommit:            "HEAD",
			expectedNumberOfCommits: 1,
		},
		{
			name:                    "can list commits when the repo has 3 commits and newest != oldest",
			commitsNumber:           3,
			newestCommit:            "HEAD",
			oldestCommit:            "HEAD~2",
			expectedNumberOfCommits: 2,
		},
		{
			name:                    "can list commits when the repo has 4 commits and newest != oldest",
			commitsNumber:           4,
			newestCommit:            "HEAD",
			oldestCommit:            "HEAD~1",
			expectedNumberOfCommits: 1,
		},
		{
			name:          "fails when oldest commit cannot be resolved",
			commitsNumber: 1,
			newestCommit:  "HEAD",
			oldestCommit:  "HEAD~2",
			expectError:   true,
		},
		{
			name:          "fails when newest commit cannot be resolved",
			commitsNumber: 1,
			newestCommit:  "HEAD~2",
			oldestCommit:  "HEAD",
			expectError:   true,
		},
	} {
		suite.Run(t.name, func() {
			gv := suite.newHistoryView(i, t.commitsNumber)
			commits, err := gv.CommitsBetween(t.oldestCommit, t.newestCommit, suite.logger)
			requireHistoryResult(suite.T(), commits, err, t.expectedNumberOfCommits, t.expectError)
		})
	}
}

func (suite *GitViewTestSuite) TestChangeLog() {
	for i, t := range []struct {
		name                    string
		currentCommit           string
		previousCommit          string
		commitsNumber           int
		expectedNumberOfCommits int
		expectError             bool
	}{
		{
			name:                    "can get changelog when the repo has only one commit and current == previous",
			commitsNumber:           1,
			currentCommit:           "HEAD",
			previousCommit:          "HEAD",
			expectedNumberOfCommits: 1,
		},
		{
			name:                    "can get changelog when the repo has 3 commits and current == previous",
			commitsNumber:           3,
			currentCommit:           "HEAD",
			previousCommit:          "HEAD",
			expectedNumberOfCommits: 1,
		},
		{
			name:                    "can get changelog when the repo has 3 commits and current != previous",
			commitsNumber:           3,
			currentCommit:           "HEAD",
			previousCommit:          "HEAD~2",
			expectedNumberOfCommits: 2,
		},
		{
			name:                    "can get changelog when the repo has 4 commits and current != previous",
			commitsNumber:           4,
			currentCommit:           "HEAD",
			previousCommit:          "HEAD~1",
			expectedNumberOfCommits: 1,
		},
		{
			name:                    "when previous commit cannot be resolved, the current commit alone is returned",
			commitsNumber:           1,
			currentCommit:           "HEAD",
			previousCommit:          "HEAD~2",
			expectedNumberOfCommits: 1,
		},
		{
			name:           "fails when current commit cannot be resolved",
			commitsNumber:  1,
			currentCommit:  "HEAD~2",
			previousCommit: "HEAD",
			expectError:    true,
		},
		{
			name:                    "can get changelog when previous commit is not supplied",
			commitsNumber:           2,
			currentCommit:           "HEAD",
			expectedNumberOfCommits: 1,
		},
	} {
		suite.Run(t.name, func() {
			gv := suite.newHistoryView(i, t.commitsNumber)
			commitsInfo, err := gv.ChangeLog(t.currentCommit, t.previousCommit, suite.logger)
			requireHistoryResult(suite.T(), commitsInfo, err, t.expectedNumberOfCommits, t.expectError)
		})
	}
}

func (suite *GitViewTestSuite) TestGetCommitInfoFromCommitSHA() {
	dirPath := filepath.Join(suite.tmpDir, "repoName")
	_, worktree, err := initializeRepoAndCommit(dirPath, 1)
	require.NoError(suite.T(), err)

	gv, err := New(worktree.Filesystem.Root())
	require.NoError(suite.T(), err)

	_, err = gv.GetCommitInfoFromCommitSHA("58a9461c5a42d83bd5731485a72ddae542ac99d8", true, []string{})
	require.Error(suite.T(), err)
	expected := "failed to resolve git reference 58a9461c5a42d83bd5731485a72ddae542ac99d8: reference not found"
	require.Equal(suite.T(), expected, err.Error())

	_, err = gv.GetCommitInfoFromCommitSHA("HEAD~2", true, []string{})
	require.Error(suite.T(), err)
	expected = "failed to resolve git reference HEAD~2: EOF"
	require.Equal(suite.T(), expected, err.Error())

	commitInfo, err := gv.GetCommitInfoFromCommitSHA("HEAD", false, []string{})
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), "Added file 1", commitInfo.Message)
	require.Equal(suite.T(), "Git View Fixture <gitview-fixture@example.invalid>", commitInfo.Author)
	require.Equal(suite.T(), "master", commitInfo.Branch)
	require.Empty(suite.T(), commitInfo.Parents)
	require.Empty(suite.T(), commitInfo.URL)

	commitInfo, err = gv.GetCommitInfoFromCommitSHA("HEAD", false, []string{"author", "message", "branch"})
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), redactedCommitInfoValue, commitInfo.Author)
	require.Equal(suite.T(), redactedCommitInfoValue, commitInfo.Message)
	require.Equal(suite.T(), redactedCommitInfoValue, commitInfo.Branch)
}

func (suite *GitViewTestSuite) TestResolveRevision() {
	repoPath := filepath.Join(suite.tmpDir, "revisions")
	repo, _, err := initializeRepoAndCommit(repoPath, 4)
	require.NoError(suite.T(), err)
	head, err := repo.Head()
	require.NoError(suite.T(), err)
	third, err := repo.CommitObject(head.Hash())
	require.NoError(suite.T(), err)
	second, err := third.Parent(0)
	require.NoError(suite.T(), err)
	first, err := second.Parent(0)
	require.NoError(suite.T(), err)

	for _, t := range []struct {
		name           string
		commitSHAOrRef string
		wantError      bool
		want           string
	}{
		{
			name:           "HEAD reference resolved",
			commitSHAOrRef: "HEAD",
			want:           third.Hash.String(),
			wantError:      false,
		},
		{
			name:           "~1 reference resolved",
			commitSHAOrRef: "HEAD~1",
			want:           second.Hash.String(),
			wantError:      false,
		},
		{
			name:           "^^ reference resolved",
			commitSHAOrRef: "HEAD^^",
			want:           first.Hash.String(),
			wantError:      false,
		},
		{
			name:           "Short sha reference resolved",
			commitSHAOrRef: third.Hash.String()[:7],
			want:           third.Hash.String(),
			wantError:      false,
		},
		{
			name:           "Fail if sha not found",
			commitSHAOrRef: "123456",
			wantError:      true,
		},
	} {
		suite.Run(t.name, func() {

			gitView, err := New(repoPath)
			require.NoError(suite.T(), err)

			actual, err := gitView.ResolveRevision(t.commitSHAOrRef)
			require.True(suite.T(), (err != nil) == t.wantError)
			require.Equal(suite.T(), t.want, actual)

		})
	}
}

func (suite *GitViewTestSuite) newHistoryView(index, commitsNumber int) *GitView {
	suite.T().Helper()
	repoName := fmt.Sprintf("test-%d", index)
	dirPath := filepath.Join(suite.tmpDir, repoName)
	_, worktree, err := initializeRepoAndCommit(dirPath, commitsNumber)
	require.NoErrorf(suite.T(), err, "error creating test repository %s", repoName)

	view, err := New(worktree.Filesystem.Root())
	require.NoError(suite.T(), err)
	return view
}

func requireHistoryResult(t *testing.T, commits []*CommitInfo, err error, wantCount int, wantError bool) {
	t.Helper()
	if wantError {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Len(t, commits, wantCount)
}
