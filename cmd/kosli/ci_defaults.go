package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/kosli-dev/cli/internal/gitview"
)

const (
	bitbucket   = "Bitbucket"
	github      = "Github"
	teamcity    = "Teamcity"
	gitlab      = "Gitlab"
	azureDevops = "Azure Devops"
	circleci    = "CircleCI"
	codeBuild   = "Code Build"
	jenkins     = "Jenkins"
	unknown     = "Unknown"
)

// supportedCIs the set of CI tools that are supported for defaulting
var supportedCIs = []string{bitbucket, github, teamcity, gitlab, azureDevops, circleci, codeBuild}

// ciTemplates a map of kosli flags and corresponding default templates in supported CI tools
var ciTemplates = map[string]map[string]string{
	github: {
		"git-commit":    "${GITHUB_SHA}",
		"repository":    "${GITHUB_REPOSITORY}",
		"org":           "${GITHUB_REPOSITORY_OWNER}",
		"commit-url":    "${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}/commit/${GITHUB_SHA}",
		"build-url":     "${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}/actions/runs/${GITHUB_RUN_ID}",
		"repo-id":       "${GITHUB_REPOSITORY_ID}",
		"repo-url":      "${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}",
		"repo-provider": "github",
	},
	bitbucket: {
		"git-commit": "${BITBUCKET_COMMIT}",
		"repository": "${BITBUCKET_REPO_SLUG}",
		"workspace":  "${BITBUCKET_WORKSPACE}",
		"commit-url": "https://bitbucket.org/${BITBUCKET_WORKSPACE}/${BITBUCKET_REPO_SLUG}/commits/${BITBUCKET_COMMIT}",
		"build-url":  "https://bitbucket.org/${BITBUCKET_WORKSPACE}/${BITBUCKET_REPO_SLUG}/addon/pipelines/home#!/results/${BITBUCKET_BUILD_NUMBER}",
		"repo-id":    "${BITBUCKET_REPO_UUID}",
		"repo-url":   "${BITBUCKET_GIT_HTTP_ORIGIN}",
		// Bitbucket Pipelines is Cloud-only, so this is a known fact, not a heuristic.
		"repo-provider": "bitbucket_cloud",
	},
	teamcity: {
		"git-commit": "${BUILD_VCS_NUMBER}",
	},
	gitlab: {
		"git-commit":    "${CI_COMMIT_SHA}",
		"repository":    "${CI_PROJECT_NAME}",
		"build-url":     "${CI_JOB_URL}",
		"commit-url":    "${CI_PROJECT_URL}/-/commit/${CI_COMMIT_SHA}",
		"namespace":     "${CI_PROJECT_NAMESPACE}",
		"repo-id":       "${CI_PROJECT_ID}",
		"repo-url":      "${CI_PROJECT_URL}",
		"repo-provider": "gitlab",
	},
	azureDevops: {
		"git-commit":    "${BUILD_SOURCEVERSION}",
		"repository":    "${BUILD_REPOSITORY_NAME}",
		"build-url":     "${SYSTEM_COLLECTIONURI}${SYSTEM_TEAMPROJECT}/_build/results?buildId=${BUILD_BUILDID}",
		"commit-url":    "${SYSTEM_COLLECTIONURI}${SYSTEM_TEAMPROJECT}/_git/${BUILD_REPOSITORY_NAME}/commit/${BUILD_SOURCEVERSION}",
		"org-url":       "${SYSTEM_COLLECTIONURI}",
		"project":       "${SYSTEM_TEAMPROJECT}",
		"repo-id":       "${BUILD_REPOSITORY_ID}",
		"repo-url":      "${BUILD_REPOSITORY_URI}",
		"repo-provider": "azure-devops",
	},
	circleci: {
		"git-commit": "${CIRCLE_SHA1}",
		"repository": "${CIRCLE_PROJECT_REPONAME}",
		"commit-url": "${CIRCLE_REPOSITORY_URL}/commit/${CIRCLE_SHA1}",
		"build-url":  "${CIRCLE_BUILD_URL}",
		"repo-url":   "${CIRCLE_REPOSITORY_URL}",
	},
	codeBuild: {
		"git-commit": "${CODEBUILD_RESOLVED_SOURCE_VERSION}",
		"commit-url": "${CODEBUILD_SOURCE_REPO_URL}/commit/${CODEBUILD_RESOLVED_SOURCE_VERSION}",
		"build-url":  "${CODEBUILD_BUILD_URL}",
		"repo-url":   "${CODEBUILD_SOURCE_REPO_URL}",
	},
	jenkins: {
		"git-commit": "${GIT_COMMIT}",
		"commit-url": "${GIT_URL}/commit/${GIT_COMMIT}", // GIT_URL is the git repository url can be http or ssh
		"build-url":  "${BUILD_URL}",
	},
}

// GetCIDefaultsTemplates returns the templates used in a given CI
// to calculate the input list of keys
func GetCIDefaultsTemplates(ciTools, keys []string) string {
	result := `The following flags are defaulted as follows in the CI list below:

   `
	for _, ci := range ciTools {
		result += fmt.Sprintf("\n\t| %s \n\t|---------------------------------------------------------------------------", ci)
		for _, key := range keys {
			if value, ok := ciTemplates[ci][key]; ok {
				result += fmt.Sprintf(`
	| %s : %s`, key, value)
			}
		}
		result += `
	|---------------------------------------------------------------------------`
	}
	return result
}

// WhichCI detects which CI tool we are in based on env variables
func WhichCI() string {
	for _, indicator := range ciIndicators {
		if _, set := os.LookupEnv(indicator.variable); set {
			return indicator.provider
		}
	}
	return unknown
}

// The first matching variable wins when an environment has multiple CI markers.
var ciIndicators = []struct {
	provider string
	variable string
}{
	{bitbucket, "BITBUCKET_BUILD_NUMBER"},
	{github, "GITHUB_RUN_NUMBER"},
	{teamcity, "TEAMCITY_VERSION"},
	{gitlab, "GITLAB_CI"},
	{azureDevops, "TF_BUILD"},
	{circleci, "CIRCLECI"},
	{codeBuild, "CODEBUILD_CI"},
	{jenkins, "JENKINS_URL"},
}

// DefaultValue looks up the default value of a given flag in a given CI tool
// if the DOCS env variable is set, return empty string to avoid
// having irrelevant defaults in the docs
// if the KOSLI_TESTS env variable is set, return empty string to allow
// testing missing flags in CI
func DefaultValue(ci, flag string) string {
	_, inDocs := os.LookupEnv("DOCS")
	_, inTests := os.LookupEnv("KOSLI_TESTS")
	if inDocs || inTests {
		return ""
	}

	// Share the Azure provider rule with mergeGitRepoInfo so the flag default
	// and CI-detected provider always agree.
	if ci == azureDevops && flag == "repo-provider" {
		return azureRepoProvider(os.Getenv("BUILD_REPOSITORY_PROVIDER"), parseAzureCollectionURI())
	}
	template, found := ciTemplates[ci][flag]
	if !found {
		return ""
	}
	value := os.ExpandEnv(template)
	if flag == "commit-url" {
		return normalizeCICommitURL(ci, value)
	}
	return value
}

func normalizeCICommitURL(ci, value string) string {
	switch ci {
	case circleci, codeBuild, jenkins:
		value, _ = gitview.ExtractRepoURLFromRemote(value)
	default:
		return value
	}
	// These providers can build Bitbucket Cloud repositories, whose commit
	// paths use /commits/. The domain check cannot detect self-hosted Bitbucket.
	if strings.Contains(value, "bitbucket.org") {
		return strings.Replace(value, "commit", "commits", 1)
	}
	return value
}

// DefaultValueForCommit returns DefaultValue for 'git-commit' in
// the given CI. Otherwise, returns HEAD if returnHead is true,
// empty string otherwise
func DefaultValueForCommit(ci string, returnHead bool) string {
	if value := DefaultValue(ci, "git-commit"); value != "" {
		return value
	}
	if returnHead {
		return "HEAD"
	}
	return ""
}
