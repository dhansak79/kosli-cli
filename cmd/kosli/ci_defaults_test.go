package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestWhichCI() {
	for _, t := range []struct {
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
		suite.Run(t.name, func() {
			// WhichCI() uses os.LookupEnv (presence, not value), so these must be
			// unset outright rather than set to "" - clearing them before each case
			// keeps the test deterministic even when the developer's shell has one
			// exported ambiently (e.g. TF_BUILD, from manually simulating Azure
			// Pipelines).
			for _, envVar := range whichCIEnvVars {
				require.NoError(suite.T(), os.Unsetenv(envVar))
			}
			suite.setEnvVars(t.envVars)
			actual := WhichCI()
			// clean up
			suite.unsetEnvVars(t.envVars)
			assert.Equal(suite.T(), t.want, actual, fmt.Sprintf("TestWhichCI: %s , got: %v -- want: %v", t.name, actual, t.want))
		})
	}
}

func TestWhichCIPrefersBitbucketWhenBothMarkersArePresent(t *testing.T) {
	t.Setenv("BITBUCKET_BUILD_NUMBER", "")
	t.Setenv("GITHUB_RUN_NUMBER", "50")

	require.Equal(t, bitbucket, WhichCI())
}

// whichCIEnvVars lists every env var WhichCI() checks, so tests can clear
// ambient values from the developer's shell before asserting on its result.
var whichCIEnvVars = []string{
	"BITBUCKET_BUILD_NUMBER", "GITHUB_RUN_NUMBER", "TEAMCITY_VERSION",
	"GITLAB_CI", "TF_BUILD", "CIRCLECI", "CODEBUILD_CI", "JENKINS_URL",
}

func (suite *CliUtilsTestSuite) TestDefaultValue() {
	type args struct {
		ci               string
		flag             string
		envVars          map[string]string
		unsetTestsEnvVar bool
	}
	for _, t := range []struct {
		name string
		args args
		want string
	}{
		{
			name: "Lookup an existing default for Github.",
			args: args{
				ci:               github,
				flag:             "git-commit",
				envVars:          map[string]string{"GITHUB_SHA": "some-sha"},
				unsetTestsEnvVar: true,
			},
			want: "some-sha",
		},
		{
			name: "Lookup default org for Github.",
			args: args{
				ci:               github,
				flag:             "org",
				envVars:          map[string]string{"GITHUB_REPOSITORY_OWNER": "cyber-dojo"},
				unsetTestsEnvVar: true,
			},
			want: "cyber-dojo",
		},
		{
			name: "Lookup default repository for Github.",
			args: args{
				ci:               github,
				flag:             "repository",
				envVars:          map[string]string{"GITHUB_REPOSITORY": "cyber-dojo/dashboard"},
				unsetTestsEnvVar: true,
			},
			want: "cyber-dojo/dashboard",
		},
		{
			name: "Lookup an existing default for Bitbucket.",
			args: args{
				ci:   bitbucket,
				flag: "commit-url",
				envVars: map[string]string{
					"BITBUCKET_WORKSPACE": "example_space",
					"BITBUCKET_REPO_SLUG": "example_slug",
					"BITBUCKET_COMMIT":    "example_commit",
				},
				unsetTestsEnvVar: true,
			},
			want: "https://bitbucket.org/example_space/example_slug/commits/example_commit",
		},
		{
			name: "Lookup an existing default for Teamcity.",
			args: args{
				ci:   teamcity,
				flag: "git-commit",
				envVars: map[string]string{
					"BUILD_VCS_NUMBER": "example_commit",
				},
				unsetTestsEnvVar: true,
			},
			want: "example_commit",
		},
		{
			name: "Lookup a non-existing default for Github.",
			args: args{
				ci:               github,
				flag:             "non-existing",
				envVars:          map[string]string{},
				unsetTestsEnvVar: true,
			},
			want: "",
		},
		{
			name: "Lookup a default for unknown ci.",
			args: args{
				ci:               unknown,
				flag:             "non-existing",
				envVars:          map[string]string{},
				unsetTestsEnvVar: true,
			},
			want: "",
		},
		{
			name: "Lookup a default when DOCS env var is set returns empty string.",
			args: args{
				ci:               github,
				flag:             "git-commit",
				envVars:          map[string]string{"DOCS": "True", "GITHUB_SHA": "some-sha"},
				unsetTestsEnvVar: true,
			},
			want: "",
		},
		{
			name: "Lookup a default when KOSLI_TESTS env var is set returns empty string.",
			args: args{
				ci:      github,
				flag:    "git-commit",
				envVars: map[string]string{"KOSLI_TESTS": "True", "GITHUB_SHA": "some-sha"},
			},
			want: "",
		},
		{
			name: "Lookup commit-url for CircleCI with a repo from bitbucket returns correct url (with '/commits/')",
			args: args{
				ci:               circleci,
				flag:             "commit-url",
				unsetTestsEnvVar: true,
				envVars:          map[string]string{"CIRCLE_REPOSITORY_URL": "git@bitbucket.org:kosli-dev/cli-test.git", "CIRCLE_SHA1": "fd54040fc90e7e83f7b152619bfa18917b72c34f"},
			},
			want: "https://bitbucket.org/kosli-dev/cli-test/commits/fd54040fc90e7e83f7b152619bfa18917b72c34f",
		},
		{
			name: "Lookup commit-url for CircleCI with a repo that is not from bitbucket returns correct url (with '/commit/')",
			args: args{
				ci:               circleci,
				flag:             "commit-url",
				unsetTestsEnvVar: true,
				envVars:          map[string]string{"CIRCLE_REPOSITORY_URL": "git@github.com:cyber-dojo/kosli-environment-reporter.git", "CIRCLE_SHA1": "84d80cd07ef86c1a5afbe69af491e5b3836a3f42"},
			},
			want: "https://github.com/cyber-dojo/kosli-environment-reporter/commit/84d80cd07ef86c1a5afbe69af491e5b3836a3f42",
		},
		{
			name: "Lookup commit-url for Jenkins returns a correct url with HTTPS repo URL.",
			args: args{
				ci:   jenkins,
				flag: "commit-url",
				envVars: map[string]string{"GIT_URL": "https://github.com/example/foo.git",
					"GIT_COMMIT": "8eb22db889202e4e23892665dbcc691217f500f8"},
				unsetTestsEnvVar: true,
			},
			want: "https://github.com/example/foo/commit/8eb22db889202e4e23892665dbcc691217f500f8",
		},
		{
			name: "Lookup commit-url for Jenkins returns a correct url with SSH repo URL.",
			args: args{
				ci:   jenkins,
				flag: "commit-url",
				envVars: map[string]string{"GIT_URL": "https://github.com/example/foo.git",
					"GIT_COMMIT": "8eb22db889202e4e23892665dbcc691217f500f8"},
				unsetTestsEnvVar: true,
			},
			want: "https://github.com/example/foo/commit/8eb22db889202e4e23892665dbcc691217f500f8",
		},
		{
			name: "Lookup commit-url for Jenkins returns a correct url when it is bitbucket.",
			args: args{
				ci:   jenkins,
				flag: "commit-url",
				envVars: map[string]string{"GIT_URL": "https://bitbucket.org/example/foo.git",
					"GIT_COMMIT": "8eb22db889202e4e23892665dbcc691217f500f8"},
				unsetTestsEnvVar: true,
			},
			want: "https://bitbucket.org/example/foo/commits/8eb22db889202e4e23892665dbcc691217f500f8",
		},
		{
			name: "Lookup repo-provider for Bitbucket always returns the cloud-specific value (Pipelines is cloud-only).",
			args: args{
				ci:               bitbucket,
				flag:             "repo-provider",
				unsetTestsEnvVar: true,
			},
			want: "bitbucket_cloud",
		},
		{
			name: "Lookup repo-provider for Azure DevOps on dev.azure.com refines to the Services value.",
			args: args{
				ci:   azureDevops,
				flag: "repo-provider",
				// BUILD_REPOSITORY_PROVIDER is explicitly cleared (not just SYSTEM_COLLECTIONURI
				// set) so this is deterministic even if the developer's shell has it exported
				// ambiently, e.g. BUILD_REPOSITORY_PROVIDER=Svn from manual Azure Pipelines testing.
				envVars:          map[string]string{"SYSTEM_COLLECTIONURI": "https://dev.azure.com/MyOrg/", "BUILD_REPOSITORY_PROVIDER": ""},
				unsetTestsEnvVar: true,
			},
			want: "azure_devops_services",
		},
		{
			name: "Lookup repo-provider for Azure DevOps on an on-prem host refines to the Server value.",
			args: args{
				ci:               azureDevops,
				flag:             "repo-provider",
				envVars:          map[string]string{"SYSTEM_COLLECTIONURI": "https://tfs.corp.local/tfs/PRDCollection/", "BUILD_REPOSITORY_PROVIDER": ""},
				unsetTestsEnvVar: true,
			},
			want: "azure_devops_server",
		},
		{
			name: "Lookup repo-provider for Azure DevOps without SYSTEM_COLLECTIONURI falls back to the coarse value.",
			args: args{
				ci:               azureDevops,
				flag:             "repo-provider",
				envVars:          map[string]string{"BUILD_REPOSITORY_PROVIDER": "", "SYSTEM_COLLECTIONURI": ""},
				unsetTestsEnvVar: true,
			},
			want: "azure-devops",
		},
	} {
		suite.Run(t.name, func() {
			value, testMode := os.LookupEnv("KOSLI_TESTS")
			if t.args.unsetTestsEnvVar && testMode {
				err := os.Unsetenv("KOSLI_TESTS")
				require.NoError(suite.T(), err, "should have unset KOSLI_TESTS env var without error")
			}
			suite.setEnvVars(t.args.envVars)
			actual := DefaultValue(t.args.ci, t.args.flag)
			// clean up any env vars we set from the test case
			suite.unsetEnvVars(t.args.envVars)
			// recover KOSLI_TESTS env variable to its original state before the test
			if testMode {
				if err := os.Setenv("KOSLI_TESTS", value); err != nil {
					suite.T().Logf("failed to set KOSLI_TESTS env var: %v", err)
				}
			}
			assert.Equal(suite.T(), t.want, actual, fmt.Sprintf("TestDefaultValue: %s , got: %v -- want: %v", t.name, actual, t.want))
		})
	}
}

func (suite *CliUtilsTestSuite) TestGetCIDefaultsTemplates() {
	text := GetCIDefaultsTemplates(supportedCIs, []string{"git-commit"})
	require.NotEmpty(suite.T(), text, "TestGetCIDefaultsTemplates: returned string should not be empty")
}

// setEnvVars sets env variables
func (suite *CliUtilsTestSuite) setEnvVars(envVars map[string]string) {
	for key, value := range envVars {
		err := os.Setenv(key, value)
		require.NoErrorf(suite.T(), err, "error setting env variable %s", key)
	}
}

// unsetEnvVars unsets env variables
func (suite *CliUtilsTestSuite) unsetEnvVars(envVars map[string]string) {
	for key := range envVars {
		err := os.Unsetenv(key)
		require.NoErrorf(suite.T(), err, "error unsetting env variable %s", key)
	}
}
