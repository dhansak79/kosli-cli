package main

import (
	"net/url"
	"os"
	"strings"

	"github.com/kosli-dev/cli/internal/gitview"
)

func getGitRepoInfoFromAzureDevops() *gitview.GitRepoInfo {
	buildRepositoryProvider := os.Getenv("BUILD_REPOSITORY_PROVIDER")
	repoName := os.Getenv("BUILD_REPOSITORY_NAME")
	teamProject := os.Getenv("SYSTEM_TEAMPROJECT")
	collectionURI := parseAzureCollectionURI()

	info := &gitview.GitRepoInfo{
		URL:      os.Getenv("BUILD_REPOSITORY_URI"),
		Name:     repoName,
		ID:       os.Getenv("BUILD_REPOSITORY_ID"),
		Provider: azureRepoProvider(buildRepositoryProvider, collectionURI),
	}
	// Keep an absent repository name empty so mergeGitRepoInfo can omit it.
	if repoName == "" {
		return info
	}
	info.NamespacePath = collectionURI.repoNamespace(buildRepositoryProvider, teamProject)
	if len(info.NamespacePath) > 0 {
		info.Name = strings.Join(append(info.NamespacePath, repoName), "/")
	}
	return info
}

// Only Azure Repos Git repos get a composed namespace. Older agents leave
// the provider empty, so keep treating that value as TfsGit.
func (collection azureCollectionURI) repoNamespace(provider, project string) []string {
	switch {
	case !collection.valid, collection.collection == "", project == "":
		return nil
	case provider == "TfsGit", provider == "":
		return []string{collection.collection, project}
	}
	return nil
}

// azureRepoProvider maps BUILD_REPOSITORY_PROVIDER to a Kosli repo provider.
// Anything not recognised as an external source (including TFVC and unmapped
// values) is treated as Azure DevOps-hosted and refined via collectionURI.
// Shared with the --repo-provider flag default so the two can't disagree.
func azureRepoProvider(buildRepositoryProvider string, collectionURI azureCollectionURI) string {
	switch buildRepositoryProvider {
	case "GitHub", "GitHubEnterprise":
		return "github"
	case "Bitbucket":
		return "bitbucket_cloud"
	case "Git":
		return "git"
	case "Svn":
		return "subversion"
	default:
		if !collectionURI.valid {
			return "azure-devops"
		}
		if collectionURI.isServices {
			return "azure_devops_services"
		}
		return "azure_devops_server"
	}
}

// azureCollectionURI holds the pieces derived from parsing SYSTEM_COLLECTIONURI
// once, shared by provider refinement (services vs on-prem server) and
// namespace/name composition so the two can't classify the same URI
// differently.
type azureCollectionURI struct {
	valid      bool   // URI parsed and had a non-empty host
	isServices bool   // cloud-hosted Services host, vs on-prem Server
	collection string // org/collection name; empty if it couldn't be determined
}

// parseAzureCollectionURI classifies SYSTEM_COLLECTIONURI's host as
// cloud-hosted Services (*.dev.azure.com or the legacy
// *.visualstudio.com) vs on-prem Server, and extracts the collection/org name.
//
// On *.visualstudio.com hosts the org name is the first label of the
// subdomain, not a path segment. Everywhere else (dev.azure.com/MyOrg, on-prem Server
// collection URIs) the collection is the last path segment.
func parseAzureCollectionURI() azureCollectionURI {
	parsed, err := url.Parse(os.Getenv("SYSTEM_COLLECTIONURI"))
	if err != nil || parsed.Host == "" {
		return azureCollectionURI{}
	}

	host := strings.ToLower(parsed.Host)
	result := azureCollectionURI{valid: true}

	if strings.HasSuffix(host, ".visualstudio.com") {
		result.isServices = true
		result.collection, _, _ = strings.Cut(host, ".")
		return result
	}

	result.isServices = host == "dev.azure.com" || strings.HasSuffix(host, ".dev.azure.com")
	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	result.collection = segments[len(segments)-1]
	return result
}
