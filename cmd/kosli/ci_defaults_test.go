package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestWhichCI() {
	for _, tc := range []struct {
		name    string
		envVars map[string]string
		want    string
	}{
		{
			name:    "Github actions is detected.",
			envVars: map[string]string{"GITHUB_RUN_NUMBER": "50"},
			want:    github,
		},
		{
			name:    "Bitbucket actions is detected.",
			envVars: map[string]string{"BITBUCKET_BUILD_NUMBER": "50"},
			want:    bitbucket,
		},
		{
			name:    "Teamcity actions is detected.",
			envVars: map[string]string{"TEAMCITY_VERSION": "50"},
			want:    teamcity,
		},
		{
			name:    "No env vars returns unknown",
			envVars: map[string]string{},
			want:    unknown,
		},
	} {
		suite.Run(tc.name, func() {
			t := suite.T()
			clearCIEnv(t)
			for name, value := range tc.envVars {
				t.Setenv(name, value)
			}
			require.Equal(t, tc.want, WhichCI())
		})
	}
}

func TestWhichCIPrefersBitbucketWhenBothMarkersArePresent(t *testing.T) {
	t.Setenv("BITBUCKET_BUILD_NUMBER", "")
	t.Setenv("GITHUB_RUN_NUMBER", "50")

	require.Equal(t, bitbucket, WhichCI())
}

var ciDefaultCases = []struct {
	name    string
	ci      string
	flag    string
	envVars map[string]string
	want    string
}{
	{
		name:    "Lookup an existing default for Github.",
		ci:      github,
		flag:    "git-commit",
		envVars: map[string]string{"GITHUB_SHA": "some-sha"},
		want:    "some-sha",
	},
	{
		name:    "Lookup default org for Github.",
		ci:      github,
		flag:    "org",
		envVars: map[string]string{"GITHUB_REPOSITORY_OWNER": "cyber-dojo"},
		want:    "cyber-dojo",
	},
	{
		name:    "Lookup default repository for Github.",
		ci:      github,
		flag:    "repository",
		envVars: map[string]string{"GITHUB_REPOSITORY": "cyber-dojo/dashboard"},
		want:    "cyber-dojo/dashboard",
	},
	{
		name: "Lookup an existing default for Bitbucket.",
		ci:   bitbucket,
		flag: "commit-url",
		envVars: map[string]string{
			"BITBUCKET_WORKSPACE": "example_space",
			"BITBUCKET_REPO_SLUG": "example_slug",
			"BITBUCKET_COMMIT":    "example_commit",
		},
		want: "https://bitbucket.org/example_space/example_slug/commits/example_commit",
	},
	{
		name: "Lookup an existing default for Teamcity.",
		ci:   teamcity,
		flag: "git-commit",
		envVars: map[string]string{
			"BUILD_VCS_NUMBER": "example_commit",
		},
		want: "example_commit",
	},
	{
		name: "Lookup a non-existing default for Github.",
		ci:   github,
		flag: "non-existing",
	},
	{
		name: "Lookup a default for unknown ci.",
		ci:   unknown,
		flag: "non-existing",
	},
	{
		name:    "Lookup a default when DOCS env var is set returns empty string.",
		ci:      github,
		flag:    "git-commit",
		envVars: map[string]string{"DOCS": "True", "GITHUB_SHA": "some-sha"},
	},
	{
		name:    "Lookup a default when KOSLI_TESTS env var is set returns empty string.",
		ci:      github,
		flag:    "git-commit",
		envVars: map[string]string{"KOSLI_TESTS": "True", "GITHUB_SHA": "some-sha"},
	},
	{
		name:    "Lookup commit-url for CircleCI with a repo from bitbucket returns correct url (with '/commits/')",
		ci:      circleci,
		flag:    "commit-url",
		envVars: map[string]string{"CIRCLE_REPOSITORY_URL": "git@bitbucket.org:kosli-dev/cli-test.git", "CIRCLE_SHA1": "fd54040fc90e7e83f7b152619bfa18917b72c34f"},
		want:    "https://bitbucket.org/kosli-dev/cli-test/commits/fd54040fc90e7e83f7b152619bfa18917b72c34f",
	},
	{
		name:    "Lookup commit-url for CircleCI with a repo that is not from bitbucket returns correct url (with '/commit/')",
		ci:      circleci,
		flag:    "commit-url",
		envVars: map[string]string{"CIRCLE_REPOSITORY_URL": "git@github.com:cyber-dojo/kosli-environment-reporter.git", "CIRCLE_SHA1": "84d80cd07ef86c1a5afbe69af491e5b3836a3f42"},
		want:    "https://github.com/cyber-dojo/kosli-environment-reporter/commit/84d80cd07ef86c1a5afbe69af491e5b3836a3f42",
	},
	{
		name: "Lookup commit-url for Jenkins returns a correct url with HTTPS repo URL.",
		ci:   jenkins,
		flag: "commit-url",
		envVars: map[string]string{"GIT_URL": "https://github.com/example/foo.git",
			"GIT_COMMIT": "8eb22db889202e4e23892665dbcc691217f500f8"},
		want: "https://github.com/example/foo/commit/8eb22db889202e4e23892665dbcc691217f500f8",
	},
	{
		name: "Lookup commit-url for Jenkins returns a correct url with SSH repo URL.",
		ci:   jenkins,
		flag: "commit-url",
		envVars: map[string]string{"GIT_URL": "https://github.com/example/foo.git",
			"GIT_COMMIT": "8eb22db889202e4e23892665dbcc691217f500f8"},
		want: "https://github.com/example/foo/commit/8eb22db889202e4e23892665dbcc691217f500f8",
	},
	{
		name: "Lookup commit-url for Jenkins returns a correct url when it is bitbucket.",
		ci:   jenkins,
		flag: "commit-url",
		envVars: map[string]string{"GIT_URL": "https://bitbucket.org/example/foo.git",
			"GIT_COMMIT": "8eb22db889202e4e23892665dbcc691217f500f8"},
		want: "https://bitbucket.org/example/foo/commits/8eb22db889202e4e23892665dbcc691217f500f8",
	},
	{
		name: "Lookup repo-provider for Bitbucket always returns the cloud-specific value (Pipelines is cloud-only).",
		ci:   bitbucket,
		flag: "repo-provider",
		want: "bitbucket_cloud",
	},
	{
		name: "Lookup repo-provider for Azure DevOps on dev.azure.com refines to the Services value.",
		ci:   azureDevops,
		flag: "repo-provider",
		// BUILD_REPOSITORY_PROVIDER is explicitly cleared (not just SYSTEM_COLLECTIONURI
		// set) so this is deterministic even if the developer's shell has it exported
		// ambiently, e.g. BUILD_REPOSITORY_PROVIDER=Svn from manual Azure Pipelines testing.
		envVars: map[string]string{"SYSTEM_COLLECTIONURI": "https://dev.azure.com/MyOrg/", "BUILD_REPOSITORY_PROVIDER": ""},
		want:    "azure_devops_services",
	},
	{
		name:    "Lookup repo-provider for Azure DevOps on an on-prem host refines to the Server value.",
		ci:      azureDevops,
		flag:    "repo-provider",
		envVars: map[string]string{"SYSTEM_COLLECTIONURI": "https://tfs.corp.local/tfs/PRDCollection/", "BUILD_REPOSITORY_PROVIDER": ""},
		want:    "azure_devops_server",
	},
	{
		name:    "Lookup repo-provider for Azure DevOps without SYSTEM_COLLECTIONURI falls back to the coarse value.",
		ci:      azureDevops,
		flag:    "repo-provider",
		envVars: map[string]string{"BUILD_REPOSITORY_PROVIDER": "", "SYSTEM_COLLECTIONURI": ""},
		want:    "azure-devops",
	},
}

func (suite *CliUtilsTestSuite) TestDefaultValue() {
	for _, tc := range ciDefaultCases {
		suite.Run(tc.name, func() {
			t := suite.T()
			for _, name := range []string{"DOCS", "KOSLI_TESTS"} {
				t.Setenv(name, "")
				require.NoError(t, os.Unsetenv(name))
			}
			for name, value := range tc.envVars {
				t.Setenv(name, value)
			}
			require.Equal(t, tc.want, DefaultValue(tc.ci, tc.flag))
		})
	}
}

func (suite *CliUtilsTestSuite) TestGetCIDefaultsTemplates() {
	text := GetCIDefaultsTemplates(supportedCIs, []string{"git-commit"})
	require.NotEmpty(suite.T(), text, "TestGetCIDefaultsTemplates: returned string should not be empty")
}
