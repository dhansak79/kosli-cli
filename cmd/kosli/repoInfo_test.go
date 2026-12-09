package main

import (
	"slices"
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergeGitRepoInfo(t *testing.T) {
	tests := slices.Concat(repoInfoFlagCases(), repoInfoOverrideCases(), repoInfoFallbackCases())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mergeGitRepoInfo(tt.base, repoInfoOverrides{
				id:           tt.repoID,
				name:         tt.repoName,
				url:          tt.repoURL,
				provider:     tt.repoProvider,
				nameExplicit: tt.repoNameExplicit,
			})
			if tt.wantNil {
				assert.Nil(t, result)
				return
			}
			require.NotNil(t, result)
			assert.Equal(t, tt.wantID, result.ID)
			assert.Equal(t, tt.wantName, result.Name)
			assert.Equal(t, tt.wantURL, result.URL)
			assert.Equal(t, tt.wantProvider, result.Provider)
			assert.Equal(t, tt.wantNamespacePath, result.NamespacePath)
			assert.Equal(t, tt.wantAdditionalInfo, result.AdditionalInfo)
		})
	}
}

type mergeGitRepoInfoCase struct {
	name               string
	base               *gitview.GitRepoInfo
	repoID             string
	repoName           string
	repoURL            string
	repoProvider       string
	repoNameExplicit   bool
	wantNil            bool
	wantID             string
	wantName           string
	wantURL            string
	wantProvider       string
	wantNamespacePath  []string
	wantAdditionalInfo map[string]any
}

func repoInfoFlagCases() []mergeGitRepoInfoCase {
	return []mergeGitRepoInfoCase{
		{
			name:    "nil when both ID and Name are empty",
			wantNil: true,
		},
		{
			name:    "nil when ID is provided but Name is empty",
			repoID:  "repo-id",
			wantNil: true,
		},
		{
			name:     "nil when Name is provided but ID is empty",
			repoName: "repo-name",
			wantNil:  true,
		},
		{
			name:     "nil when ID and Name are provided but URL is empty",
			repoID:   "repo-id",
			repoName: "repo-name",
			wantNil:  true,
		},
		{
			name:     "non-nil when ID, Name, and URL are all provided",
			repoID:   "repo-id",
			repoName: "repo-name",
			repoURL:  "https://github.com/org/repo",
			wantNil:  false,
			wantID:   "repo-id",
			wantName: "repo-name",
			wantURL:  "https://github.com/org/repo",
		},
		{
			name:         "includes URL and Provider when both are provided alongside ID and Name",
			repoID:       "repo-id",
			repoName:     "repo-name",
			repoURL:      "https://github.com/org/repo",
			repoProvider: "github",
			wantNil:      false,
			wantID:       "repo-id",
			wantName:     "repo-name",
			wantURL:      "https://github.com/org/repo",
			wantProvider: "github",
		},
	}
}

func repoInfoOverrideCases() []mergeGitRepoInfoCase {
	return []mergeGitRepoInfoCase{
		{
			name:             "explicit flag values override base values",
			base:             &gitview.GitRepoInfo{ID: "base-id", Name: "base-name", URL: "https://base.example.com"},
			repoID:           "override-id",
			repoName:         "override-name",
			repoNameExplicit: true,
			wantNil:          false,
			wantID:           "override-id",
			wantName:         "override-name",
			wantURL:          "https://base.example.com",
		},
		{
			name:         "fully-populated base is returned unchanged when no flags are passed",
			base:         &gitview.GitRepoInfo{ID: "53419335", Name: "cyber-dojo/creator", URL: "https://gitlab.com/cyber-dojo/creator", Provider: "gitlab"},
			wantNil:      false,
			wantID:       "53419335",
			wantName:     "cyber-dojo/creator",
			wantURL:      "https://gitlab.com/cyber-dojo/creator",
			wantProvider: "gitlab",
		},
		{
			name:             "CI-detected full-path name is preserved when --repository is not set explicitly",
			base:             &gitview.GitRepoInfo{ID: "53419335", Name: "cyber-dojo/creator", URL: "https://gitlab.com/cyber-dojo/creator"},
			repoID:           "53419335",
			repoName:         "creator", // short CI default from --repository (e.g. GitLab's CI_PROJECT_NAME)
			repoURL:          "https://gitlab.com/cyber-dojo/creator",
			repoNameExplicit: false,
			wantNil:          false,
			wantID:           "53419335",
			wantName:         "cyber-dojo/creator", // full CI_PROJECT_PATH preserved
			wantURL:          "https://gitlab.com/cyber-dojo/creator",
		},
		{
			name:             "explicit --repository overrides CI-detected full-path name",
			base:             &gitview.GitRepoInfo{ID: "53419335", Name: "cyber-dojo/creator", URL: "https://gitlab.com/cyber-dojo/creator"},
			repoID:           "53419335",
			repoName:         "my/custom-name",
			repoURL:          "https://gitlab.com/cyber-dojo/creator",
			repoNameExplicit: true,
			wantNil:          false,
			wantID:           "53419335",
			wantName:         "my/custom-name",
			wantURL:          "https://gitlab.com/cyber-dojo/creator",
		},
		{
			name: "explicit --repository override clears stale CI-detected NamespacePath/AdditionalInfo",
			base: &gitview.GitRepoInfo{
				ID: "repo-id", Name: "MyOrg/Payment/my-repo", URL: "https://dev.azure.com/MyOrg/Payment/_git/my-repo",
				NamespacePath: []string{"MyOrg", "Payment"}, AdditionalInfo: map[string]any{"project_key": "PAY"},
			},
			repoName:         "my-fork/repo",
			repoProvider:     "github",
			repoNameExplicit: true,
			wantNil:          false,
			wantID:           "repo-id",
			wantName:         "my-fork/repo",
			wantURL:          "https://dev.azure.com/MyOrg/Payment/_git/my-repo",
			wantProvider:     "github",
		},
		{
			name: "CI-detected NamespacePath/AdditionalInfo are preserved when --repository is not set explicitly",
			base: &gitview.GitRepoInfo{
				ID: "repo-id", Name: "MyOrg/Payment/my-repo", URL: "https://dev.azure.com/MyOrg/Payment/_git/my-repo",
				NamespacePath: []string{"MyOrg", "Payment"}, AdditionalInfo: map[string]any{"project_key": "PAY"},
			},
			repoNameExplicit:   false,
			wantNil:            false,
			wantID:             "repo-id",
			wantName:           "MyOrg/Payment/my-repo",
			wantURL:            "https://dev.azure.com/MyOrg/Payment/_git/my-repo",
			wantNamespacePath:  []string{"MyOrg", "Payment"},
			wantAdditionalInfo: map[string]any{"project_key": "PAY"},
		},
	}
}

func repoInfoFallbackCases() []mergeGitRepoInfoCase {
	return []mergeGitRepoInfoCase{
		{
			name:             "flag name applied when base has no name even if not explicit",
			repoID:           "flag-id",
			repoName:         "flag-name",
			repoURL:          "https://github.com/org/repo",
			repoNameExplicit: false,
			wantNil:          false,
			wantID:           "flag-id",
			wantName:         "flag-name",
			wantURL:          "https://github.com/org/repo",
		},
		{
			name:    "nil when base has ID but no Name and no flags",
			base:    &gitview.GitRepoInfo{ID: "base-id"},
			wantNil: true,
		},
		{
			name:    "nil when base has Name but no ID and no flags",
			base:    &gitview.GitRepoInfo{Name: "base-name"},
			wantNil: true,
		},
		{
			name:    "nil when base provides Name and flag provides ID but URL is missing",
			base:    &gitview.GitRepoInfo{Name: "base-name"},
			repoID:  "flag-id",
			wantNil: true,
		},
		{
			name:     "non-nil when base provides Name and flags provide ID and URL",
			base:     &gitview.GitRepoInfo{Name: "base-name"},
			repoID:   "flag-id",
			repoURL:  "https://github.com/org/repo",
			wantNil:  false,
			wantID:   "flag-id",
			wantName: "base-name",
			wantURL:  "https://github.com/org/repo",
		},
	}
}

func TestValidateRepoFlags(t *testing.T) {
	tests := []struct {
		name         string
		repoProvider string
		wantError    bool
	}{
		{name: "empty provider is allowed", repoProvider: ""},
		{name: "github is allowed", repoProvider: "github"},
		{name: "gitlab is allowed", repoProvider: "gitlab"},
		{name: "coarse bitbucket is allowed", repoProvider: "bitbucket"},
		{name: "bitbucket_cloud is allowed", repoProvider: "bitbucket_cloud"},
		{name: "bitbucket_dc is allowed", repoProvider: "bitbucket_dc"},
		{name: "coarse azure-devops is allowed", repoProvider: "azure-devops"},
		{name: "azure_devops_services is allowed", repoProvider: "azure_devops_services"},
		{name: "azure_devops_server is allowed", repoProvider: "azure_devops_server"},
		{name: "git is allowed", repoProvider: "git"},
		{name: "subversion is allowed", repoProvider: "subversion"},
		{name: "unrecognised provider is rejected", repoProvider: "made-up-provider", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRepoFlags("", tt.repoProvider, false)
			if tt.wantError {
				require.Error(t, err)
				assert.Equal(t, "--repo-provider 'made-up-provider' is not allowed. Must be one of: "+repoProviderList, err.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
