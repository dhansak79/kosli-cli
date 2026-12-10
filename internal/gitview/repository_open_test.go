package gitview

import (
	"os/exec"
	"path/filepath"

	"github.com/stretchr/testify/require"
)

func (suite *GitViewTestSuite) TestNewGitView() {
	dirPath := filepath.Join(suite.tmpDir, "repoName")
	_, worktree, err := initializeRepoAndCommit(dirPath, 1)
	require.NoError(suite.T(), err)

	gv, err := New(worktree.Filesystem.Root())
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), gv)
	require.Equal(suite.T(), worktree.Filesystem.Root(), gv.repositoryRoot)

	_, err = New(filepath.Join(suite.tmpDir, "non-existing"))
	require.Error(suite.T(), err)
	require.NotErrorIs(suite.T(), err, ErrUnsupportedObjectFormat)
}

func (suite *GitViewTestSuite) TestNewGitViewSha256Repo() {
	dirPath := filepath.Join(suite.tmpDir, "sha256Repo")
	cmd := exec.Command("git", "init", "--object-format=sha256", dirPath)
	output, err := cmd.CombinedOutput()
	require.NoError(suite.T(), err, "git init failed: %s", string(output))

	_, err = New(dirPath)
	require.ErrorIs(suite.T(), err, ErrUnsupportedObjectFormat)
	require.Contains(suite.T(), err.Error(), "sha256")
}

func (suite *GitViewTestSuite) TestNewGitViewFromWorktree() {
	dirPath := filepath.Join(suite.tmpDir, "repoName")
	_, _, err := initializeRepoAndCommit(dirPath, 1)
	require.NoError(suite.T(), err)

	worktreePath := filepath.Join(suite.tmpDir, "myWorktree")
	cmd := exec.Command("git", "worktree", "add", "-b", "worktree-branch", worktreePath)
	cmd.Dir = dirPath
	output, err := cmd.CombinedOutput()
	require.NoError(suite.T(), err, "git worktree add failed: %s", string(output))

	gv, err := New(worktreePath)
	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), gv)

	branchName, err := gv.BranchName()
	require.NoError(suite.T(), err)
	require.Equal(suite.T(), "worktree-branch", branchName)

	commitInfo, err := gv.GetCommitInfoFromCommitSHA("HEAD", true, []string{})
	require.NoError(suite.T(), err)
	require.NotEmpty(suite.T(), commitInfo.Sha1)
	require.Equal(suite.T(), "worktree-branch", commitInfo.Branch)
}
