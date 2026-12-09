package main

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetGitRepoInfoFromAzureDevops(t *testing.T) {
	tests := slices.Concat(azureNamespaceCases(), azureExternalProviderCases(), azureIncompleteNamespaceCases())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SYSTEM_COLLECTIONURI", tt.systemCollectionURI)
			t.Setenv("SYSTEM_TEAMPROJECT", tt.systemTeamProject)
			t.Setenv("BUILD_REPOSITORY_NAME", tt.buildRepositoryName)
			t.Setenv("BUILD_REPOSITORY_PROVIDER", tt.buildRepositoryProvider)
			t.Setenv("BUILD_REPOSITORY_URI", "https://dev.azure.com/MyOrg/Payment/_git/my-repo")
			t.Setenv("BUILD_REPOSITORY_ID", "repo-id")

			result := getGitRepoInfoFromAzureDevops()

			assert.Equal(t, tt.wantName, result.Name)
			assert.Equal(t, tt.wantProvider, result.Provider)
			assert.Equal(t, tt.wantNamespacePath, result.NamespacePath)
		})
	}
}

type azureRepoInfoCase struct {
	name                    string
	systemCollectionURI     string
	systemTeamProject       string
	buildRepositoryName     string
	buildRepositoryProvider string
	wantName                string
	wantProvider            string
	wantNamespacePath       []string
}

func azureNamespaceCases() []azureRepoInfoCase {
	return []azureRepoInfoCase{
		{
			name:                "Azure DevOps Services composes Org/Project/repo",
			systemCollectionURI: "https://dev.azure.com/MyOrg/",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "MyOrg/Payment/my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   []string{"MyOrg", "Payment"},
		},
		{
			name:                    "TfsGit provider composes full path and refines provider (regression guard)",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "TfsGit",
			wantName:                "MyOrg/Payment/my-repo",
			wantProvider:            "azure_devops_services",
			wantNamespacePath:       []string{"MyOrg", "Payment"},
		},
		{
			name:                    "empty provider defaults to TfsGit behaviour (back-compat)",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "",
			wantName:                "MyOrg/Payment/my-repo",
			wantProvider:            "azure_devops_services",
			wantNamespacePath:       []string{"MyOrg", "Payment"},
		},
		{
			name:                "Azure DevOps Services on a *.visualstudio.com host",
			systemCollectionURI: "https://fabrikam.visualstudio.com/",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "fabrikam/Payment/my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   []string{"fabrikam", "Payment"},
		},
		{
			name:                "Azure DevOps Services on a legacy *.vsrm.visualstudio.com release-pipeline host extracts the org, not org.vsrm",
			systemCollectionURI: "https://fabrikam.vsrm.visualstudio.com/",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "fabrikam/Payment/my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   []string{"fabrikam", "Payment"},
		},
		{
			name:                "Azure DevOps Services on a vsrm.dev.azure.com release-pipeline host still composes and refines to services",
			systemCollectionURI: "https://vsrm.dev.azure.com/MyOrg/",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "MyOrg/Payment/my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   []string{"MyOrg", "Payment"},
		},
		{
			name:                "Azure DevOps Server (on-prem) composes Collection/Project/repo",
			systemCollectionURI: "https://tfs.corp.local/tfs/PRDCollection/",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "PRDCollection/Payment/my-repo",
			wantProvider:        "azure_devops_server",
			wantNamespacePath:   []string{"PRDCollection", "Payment"},
		},
		{
			name:                "collection URI without trailing slash composes the same",
			systemCollectionURI: "https://dev.azure.com/MyOrg",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "MyOrg/Payment/my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   []string{"MyOrg", "Payment"},
		},
	}
}

func azureExternalProviderCases() []azureRepoInfoCase {
	return []azureRepoInfoCase{
		{
			name:                    "GitHub-hosted repo built on Azure Pipelines: bare name, relabeled to github, no namespace",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-org/my-repo",
			buildRepositoryProvider: "GitHub",
			wantName:                "my-org/my-repo",
			wantProvider:            "github",
			wantNamespacePath:       nil,
		},
		{
			name:                    "GitHub Enterprise-hosted repo built on Azure Pipelines: bare name, relabeled to github, no namespace",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-org/my-repo",
			buildRepositoryProvider: "GitHubEnterprise",
			wantName:                "my-org/my-repo",
			wantProvider:            "github",
			wantNamespacePath:       nil,
		},
		{
			name:                    "Bitbucket-hosted repo built on Azure Pipelines: bare name, relabeled to bitbucket_cloud, no namespace",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "Bitbucket",
			wantName:                "my-repo",
			wantProvider:            "bitbucket_cloud",
			wantNamespacePath:       nil,
		},
		{
			name:                    "generic external Git repo built on Azure Pipelines: bare name, relabeled to git, no namespace",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "Git",
			wantName:                "my-repo",
			wantProvider:            "git",
			wantNamespacePath:       nil,
		},
		{
			name:                    "Subversion repo built on Azure Pipelines: bare name, relabeled to subversion, no namespace",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "Svn",
			wantName:                "my-repo",
			wantProvider:            "subversion",
			wantNamespacePath:       nil,
		},
		{
			name:                    "unmapped provider is treated as an Azure DevOps-hosted repo (refined), no path composition",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "SomeFutureProvider",
			wantName:                "my-repo",
			wantProvider:            "azure_devops_services",
			wantNamespacePath:       nil,
		},
		{
			name:                    "TFVC repo (not git-based): bare name, refined Azure provider, no namespace",
			systemCollectionURI:     "https://dev.azure.com/MyOrg/",
			systemTeamProject:       "Payment",
			buildRepositoryName:     "my-repo",
			buildRepositoryProvider: "TfsVersionControl",
			wantName:                "my-repo",
			wantProvider:            "azure_devops_services",
			wantNamespacePath:       nil,
		},
	}
}

func azureIncompleteNamespaceCases() []azureRepoInfoCase {
	return []azureRepoInfoCase{
		{
			name:                "missing SYSTEM_TEAMPROJECT falls back to bare repository name but still refines provider",
			systemCollectionURI: "https://dev.azure.com/MyOrg/",
			systemTeamProject:   "",
			buildRepositoryName: "my-repo",
			wantName:            "my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   nil,
		},
		{
			name:                "missing SYSTEM_COLLECTIONURI falls back to bare repository name and coarse provider",
			systemCollectionURI: "",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "my-repo",
			wantProvider:        "azure-devops",
			wantNamespacePath:   nil,
		},
		{
			name:                "unparseable SYSTEM_COLLECTIONURI (no path segment) falls back to bare name but still refines provider",
			systemCollectionURI: "https://dev.azure.com/",
			systemTeamProject:   "Payment",
			buildRepositoryName: "my-repo",
			wantName:            "my-repo",
			wantProvider:        "azure_devops_services",
			wantNamespacePath:   nil,
		},
	}
}

// TestAzureRepoProvider guards the helper shared by getGitRepoInfoFromAzureDevops
// and the --repo-provider flag default (DefaultValue): both resolve the provider
// the same way, so the flag default can't clobber the CI-detected value in
// mergeGitRepoInfo (the bug where an Azure-built GitHub repo was mislabelled
// azure-devops).
func TestAzureRepoProvider(t *testing.T) {
	tests := []struct {
		name                    string
		buildRepositoryProvider string
		systemCollectionURI     string
		want                    string
	}{
		{name: "GitHub source maps to github", buildRepositoryProvider: "GitHub", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "github"},
		{name: "GitHub Enterprise source maps to github", buildRepositoryProvider: "GitHubEnterprise", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "github"},
		{name: "Bitbucket source maps to bitbucket_cloud", buildRepositoryProvider: "Bitbucket", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "bitbucket_cloud"},
		{name: "generic Git source maps to git", buildRepositoryProvider: "Git", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "git"},
		{name: "SVN source maps to subversion", buildRepositoryProvider: "Svn", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "subversion"},
		{name: "TfsGit refines to services on dev.azure.com", buildRepositoryProvider: "TfsGit", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "azure_devops_services"},
		{name: "empty provider refines to services on dev.azure.com", buildRepositoryProvider: "", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "azure_devops_services"},
		{name: "TFVC is Azure-hosted and refines to services", buildRepositoryProvider: "TfsVersionControl", systemCollectionURI: "https://dev.azure.com/MyOrg/", want: "azure_devops_services"},
		{name: "unmapped provider is Azure-hosted and refines to on-prem server", buildRepositoryProvider: "SomeFutureProvider", systemCollectionURI: "https://tfs.corp.local/tfs/PRDCollection/", want: "azure_devops_server"},
		{name: "Azure-hosted degrades to coarse azure-devops without a collection URI", buildRepositoryProvider: "TfsGit", systemCollectionURI: "", want: "azure-devops"},
		{name: "vsrm.dev.azure.com (classic release pipelines) is still Services", buildRepositoryProvider: "TfsGit", systemCollectionURI: "https://vsrm.dev.azure.com/MyOrg/", want: "azure_devops_services"},
		{name: "legacy org.vsrm.visualstudio.com (classic release pipelines) is still Services", buildRepositoryProvider: "TfsGit", systemCollectionURI: "https://fabrikam.vsrm.visualstudio.com/", want: "azure_devops_services"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("BUILD_REPOSITORY_PROVIDER", tt.buildRepositoryProvider)
			t.Setenv("SYSTEM_COLLECTIONURI", tt.systemCollectionURI)
			assert.Equal(t, tt.want, azureRepoProvider(tt.buildRepositoryProvider, parseAzureCollectionURI()))
		})
	}
}
