package gitview

import (
	"fmt"
	"path/filepath"

	"github.com/stretchr/testify/require"
)

func (suite *GitViewTestSuite) TestRepoURL() {
	dirPath := filepath.Join(suite.tmpDir, "repoName")
	_, worktree, err := initializeRepoAndCommit(dirPath, 1)
	require.NoError(suite.T(), err)

	gv, err := New(worktree.Filesystem.Root())
	require.NoError(suite.T(), err)
	// the created repo does not have origin remote yet
	_, err = gv.RepoURL()
	require.Error(suite.T(), err)
	expectedError := fmt.Sprintf("remote('origin') is not found in git repository: %s", gv.repositoryRoot)
	require.Equal(suite.T(), expectedError, err.Error())
}

func (suite *GitViewTestSuite) TestExtractRepoURLFromRemote() {
	for _, t := range []struct {
		name      string
		remoteURL string
		want      string
	}{
		{
			name:      "SSH remote",
			remoteURL: "git@github.com:kosli-dev/cli.git",
			want:      "https://github.com/kosli-dev/cli",
		},
		{
			name:      "HTTP remote",
			remoteURL: "https://github.com/kosli-dev/cli.git",
			want:      "https://github.com/kosli-dev/cli",
		},
		{
			name:      "HTTP remote with username and password",
			remoteURL: "https://kosli:xxx@github.com/kosli-dev/cli.git",
			want:      "https://github.com/kosli-dev/cli",
		},
	} {
		suite.Run(t.name, func() {
			actual, _ := ExtractRepoURLFromRemote(t.remoteURL)
			require.Equal(suite.T(), t.want, actual)
		})
	}
}

func (suite *GitViewTestSuite) TestRemoveUsernamePasswordFromURL() {
	for _, t := range []struct {
		name      string
		inputURL  string
		want      string
		wantError bool
	}{
		{
			name:     "url with username",
			inputURL: "https://kosli@dev.azure.com/kosli/kosli-azure/_git/cli",
			want:     "https://dev.azure.com/kosli/kosli-azure/_git/cli",
		},
		{
			name:     "url with username and password",
			inputURL: "https://kosli:xxxx@dev.azure.com/kosli/kosli-azure/_git/cli",
			want:     "https://dev.azure.com/kosli/kosli-azure/_git/cli",
		},
		{
			name:     "clean url",
			inputURL: "https://dev.azure.com/kosli/kosli-azure/_git/cli",
			want:     "https://dev.azure.com/kosli/kosli-azure/_git/cli",
		},
		{
			name:      "invalid url returns error",
			inputURL:  "://not.a url@",
			wantError: true,
		},
	} {
		suite.Run(t.name, func() {
			actual, err := removeUsernamePasswordFromURL(t.inputURL)
			require.Equal(suite.T(), t.wantError, err != nil)
			require.Equal(suite.T(), t.want, actual)
		})
	}
}

func (suite *GitViewTestSuite) TestGetCommitURL() {
	for _, t := range []struct {
		name       string
		repoURL    string
		commitHash string
		want       string
	}{
		{
			name:       "github",
			repoURL:    "https://github.com/kosli-dev/cli",
			commitHash: "089615f84caedd6280689da694e71052cbdfb84d",
			want:       "https://github.com/kosli-dev/cli/commit/089615f84caedd6280689da694e71052cbdfb84d",
		},
		{
			name:       "gitlab",
			repoURL:    "https://gitlab.com/kosli/merkely-gitlab-demo",
			commitHash: "089615f84caedd6280689da694e71052cbdfb84d",
			want:       "https://gitlab.com/kosli/merkely-gitlab-demo/-/commit/089615f84caedd6280689da694e71052cbdfb84d",
		},
		{
			name:       "bitbucket",
			repoURL:    "https://bitbucket.org/kosli-dev/cli-test",
			commitHash: "089615f84caedd6280689da694e71052cbdfb84d",
			want:       "https://bitbucket.org/kosli-dev/cli-test/commits/089615f84caedd6280689da694e71052cbdfb84d",
		},
		{
			name:       "azure",
			repoURL:    "https://dev.azure.com/kosli/kosli-azure/_git/cli",
			commitHash: "089615f84caedd6280689da694e71052cbdfb84d",
			want:       "https://dev.azure.com/kosli/kosli-azure/_git/cli/commit/089615f84caedd6280689da694e71052cbdfb84d",
		},
		{
			name:       "github enterprise",
			repoURL:    "https://custom-domain-name.com/kosli-dev/cli",
			commitHash: "089615f84caedd6280689da694e71052cbdfb84d",
			want:       "https://custom-domain-name.com/kosli-dev/cli/commit/089615f84caedd6280689da694e71052cbdfb84d",
		},
	} {
		suite.Run(t.name, func() {
			actual := getCommitURL(t.repoURL, t.commitHash)
			require.Equal(suite.T(), t.want, actual)
		})
	}
}
