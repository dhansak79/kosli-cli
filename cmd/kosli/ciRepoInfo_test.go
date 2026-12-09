package main

import (
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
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
