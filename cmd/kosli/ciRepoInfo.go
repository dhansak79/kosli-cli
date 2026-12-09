package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/kosli-dev/cli/internal/gitview"
)

func getGitRepoInfoFromEnvironment() (*gitview.GitRepoInfo, error) {
	ci := WhichCI()
	switch ci {
	case github:
		return getGitRepoInfoFromGitHub(), nil
	case gitlab:
		return getGitRepoInfoFromGitLab(), nil
	case bitbucket:
		return getGitRepoInfoFromBitbucket(), nil
	case azureDevops:
		return getGitRepoInfoFromAzureDevops(), nil
	case circleci:
		return getGitRepoInfoFromCircleci(), nil
	// case codeBuild:
	// 	return getGitRepoInfoFromCodeBuild(), nil
	case unknown:
		return nil, nil
	}
	return nil, fmt.Errorf("unsupported CI: %s", ci)
}

func getGitRepoInfoFromGitHub() *gitview.GitRepoInfo {
	return &gitview.GitRepoInfo{
		URL:      fmt.Sprintf("%s/%s", os.Getenv("GITHUB_SERVER_URL"), os.Getenv("GITHUB_REPOSITORY")),
		Name:     os.Getenv("GITHUB_REPOSITORY"),
		ID:       os.Getenv("GITHUB_REPOSITORY_ID"),
		Provider: "github",
	}
}

func getGitRepoInfoFromGitLab() *gitview.GitRepoInfo {
	return &gitview.GitRepoInfo{
		URL:           os.Getenv("CI_PROJECT_URL"),
		Name:          os.Getenv("CI_PROJECT_PATH"),
		ID:            os.Getenv("CI_PROJECT_ID"),
		Description:   os.Getenv("CI_PROJECT_DESCRIPTION"),
		Provider:      "gitlab",
		NamespacePath: splitNonEmpty(os.Getenv("CI_PROJECT_NAMESPACE")),
	}
}

func getGitRepoInfoFromBitbucket() *gitview.GitRepoInfo {
	repoFullName := os.Getenv("BITBUCKET_REPO_FULL_NAME")
	workspace, _, hasWorkspace := strings.Cut(repoFullName, "/")
	if !hasWorkspace {
		workspace = ""
	}

	var additionalInfo map[string]any
	if projectKey := os.Getenv("BITBUCKET_PROJECT_KEY"); projectKey != "" {
		additionalInfo = map[string]any{"project_key": projectKey}
	}

	return &gitview.GitRepoInfo{
		URL:  os.Getenv("BITBUCKET_GIT_HTTP_ORIGIN"),
		Name: repoFullName,
		ID:   os.Getenv("BITBUCKET_REPO_UUID"),
		// Bitbucket Pipelines exists for Bitbucket Cloud only, so this is
		// a known fact rather than a heuristic. Self-hosted Data Center users
		// run a different CI and must pass --repo-provider bitbucket_dc themselves.
		Provider: "bitbucket_cloud",
		// Bitbucket's workspace is the only path segment ahead of the repo itself
		// (the project key is a separate, non-hierarchical grouping within a
		// workspace, so it goes in AdditionalInfo rather than NamespacePath).
		NamespacePath:  splitNonEmpty(workspace),
		AdditionalInfo: additionalInfo,
	}
}

func getGitRepoInfoFromCircleci() *gitview.GitRepoInfo {
	return &gitview.GitRepoInfo{
		URL:      os.Getenv("CIRCLE_REPOSITORY_URL"),
		Name:     os.Getenv("CIRCLE_PROJECT_REPONAME"),
		Provider: "circleci",
	}
}

// splitNonEmpty splits s on "/", returning nil for an empty string so the
// NamespacePath field is omitted from the JSON payload rather than sent as [""].
func splitNonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "/")
}
