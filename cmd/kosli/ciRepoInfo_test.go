package main

import (
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetGitRepoInfoFromEnvironmentDispatchesByCI(t *testing.T) {
	clearCIEnv(t)
	const url = "https://example.com/team/project"
	tests := []struct {
		name      string
		indicator string
		env       map[string]string
		provider  string
	}{
		{
			name:      "GitLab",
			indicator: "GITLAB_CI",
			env:       map[string]string{"CI_PROJECT_URL": url},
			provider:  "gitlab",
		},
		{
			name:      "Bitbucket Pipelines",
			indicator: "BITBUCKET_BUILD_NUMBER",
			env:       map[string]string{"BITBUCKET_GIT_HTTP_ORIGIN": url},
			provider:  "bitbucket_cloud",
		},
		{
			name:      "Azure Pipelines",
			indicator: "TF_BUILD",
			env:       map[string]string{"BUILD_REPOSITORY_URI": url, "BUILD_REPOSITORY_PROVIDER": "Git"},
			provider:  "git",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(test.indicator, "1")
			for key, value := range test.env {
				t.Setenv(key, value)
			}
			info, err := getGitRepoInfoFromEnvironment()
			require.NoError(t, err)
			require.NotNil(t, info)
			require.Equal(t, url, info.URL)
			require.Equal(t, test.provider, info.Provider)
		})
	}

	t.Run("CircleCI", func(t *testing.T) {
		t.Setenv("CIRCLECI", "1")
		t.Setenv("CIRCLE_REPOSITORY_URL", url)
		t.Setenv("CIRCLE_PROJECT_REPONAME", "project")
		info, err := getGitRepoInfoFromEnvironment()
		require.NoError(t, err)
		require.Equal(t, &gitview.GitRepoInfo{URL: url, Name: "project", Provider: "circleci"}, info)
	})
}

func TestGetGitRepoInfoFromBitbucket(t *testing.T) {
	tests := []struct {
		name                  string
		bitbucketRepoFullName string
		bitbucketProjectKey   string
		wantNamespacePath     []string
		wantAdditionalInfo    map[string]any
	}{
		{
			name:                  "with project key",
			bitbucketRepoFullName: "myteam/my-repo",
			bitbucketProjectKey:   "PROJ",
			wantNamespacePath:     []string{"myteam"},
			wantAdditionalInfo:    map[string]any{"project_key": "PROJ"},
		},
		{
			name:                  "without project key",
			bitbucketRepoFullName: "myteam/my-repo",
			bitbucketProjectKey:   "",
			wantNamespacePath:     []string{"myteam"},
			wantAdditionalInfo:    nil,
		},
		{
			name:                  "BITBUCKET_REPO_FULL_NAME with no '/' (malformed/simulated env) has no namespace",
			bitbucketRepoFullName: "my-repo",
			wantNamespacePath:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("BITBUCKET_GIT_HTTP_ORIGIN", "https://bitbucket.org/myteam/my-repo.git")
			t.Setenv("BITBUCKET_REPO_FULL_NAME", tt.bitbucketRepoFullName)
			t.Setenv("BITBUCKET_REPO_UUID", "repo-uuid")
			t.Setenv("BITBUCKET_PROJECT_KEY", tt.bitbucketProjectKey)

			result := getGitRepoInfoFromBitbucket()

			assert.Equal(t, "bitbucket_cloud", result.Provider)
			assert.Equal(t, tt.wantNamespacePath, result.NamespacePath)
			assert.Equal(t, tt.wantAdditionalInfo, result.AdditionalInfo)
		})
	}
}

func TestGetGitRepoInfoFromGitLab(t *testing.T) {
	tests := []struct {
		name               string
		ciProjectNamespace string
		wantNamespacePath  []string
	}{
		{
			name:               "top-level group",
			ciProjectNamespace: "my-group",
			wantNamespacePath:  []string{"my-group"},
		},
		{
			name:               "nested subgroup",
			ciProjectNamespace: "my-group/my-subgroup",
			wantNamespacePath:  []string{"my-group", "my-subgroup"},
		},
		{
			name:               "missing namespace",
			ciProjectNamespace: "",
			wantNamespacePath:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CI_PROJECT_URL", "https://gitlab.com/my-group/my-repo")
			t.Setenv("CI_PROJECT_PATH", "my-group/my-repo")
			t.Setenv("CI_PROJECT_ID", "project-id")
			t.Setenv("CI_PROJECT_NAMESPACE", tt.ciProjectNamespace)

			result := getGitRepoInfoFromGitLab()

			assert.Equal(t, "gitlab", result.Provider)
			assert.Equal(t, tt.wantNamespacePath, result.NamespacePath)
		})
	}
}
