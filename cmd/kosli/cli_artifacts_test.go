package main

import (
	"fmt"

	log "github.com/kosli-dev/cli/internal/logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestGetSha256Digest() {
	type args struct {
		fingerprintOptions *fingerprintOptions
		artifactName       string
	}
	for _, t := range []struct {
		name        string
		args        args
		expectError bool
		want        string
	}{
		{
			name: "not supported artifact type returns an error.",
			args: args{
				fingerprintOptions: &fingerprintOptions{
					artifactType: "unknown",
				},
				artifactName: "",
			},
			expectError: true,
		},
		{
			name: "non-existing dir returns an error.",
			args: args{
				fingerprintOptions: &fingerprintOptions{
					artifactType: "dir",
				},
				artifactName: "non-existing",
			},
			expectError: true,
		},
		{
			name: "non-existing file returns an error.",
			args: args{
				fingerprintOptions: &fingerprintOptions{
					artifactType: "file",
				},
				artifactName: "non-existing.txt",
			},
			expectError: true,
		},
		{
			name: "non-existing docker image returns an error.",
			args: args{
				fingerprintOptions: &fingerprintOptions{
					artifactType: "docker",
				},
				artifactName: "registry/non-existing",
			},
			expectError: true,
		},
		{
			name: "getting digest from docker registry fails when credentials are invalid",
			args: args{
				fingerprintOptions: &fingerprintOptions{
					artifactType:     "docker",
					registryProvider: "dockerhub",
					registryUsername: "user",
					registryPassword: "pass",
				},
				artifactName: "merkely/change",
			},
			expectError: true,
		},
		{
			name: "getting digest from docker registry fails when provider is not supported",
			args: args{
				fingerprintOptions: &fingerprintOptions{
					artifactType:     "docker",
					registryProvider: "unknown",
					registryUsername: "user",
					registryPassword: "pass",
				},
				artifactName: "merkely/change",
			},
			expectError: true,
		},
	} {
		suite.Run(t.name, func() {
			fingerprint, err := GetSha256Digest(t.args.artifactName, t.args.fingerprintOptions,
				log.NewStandardLogger())
			if t.expectError {
				require.Errorf(suite.T(), err, "TestGetSha256Digest: error was expected but got none.")
			} else {
				require.NoErrorf(suite.T(), err, "TestGetSha256Digest: got an error but was not expecting one:  %v", err)
				assert.Equal(suite.T(), t.want, fingerprint, fmt.Sprintf("TestGetSha256Digest: %s , got: %v -- want: %v", t.name, fingerprint, t.want))
			}
		})
	}
}

func (suite *CliUtilsTestSuite) TestValidateArtifactArg() {
	for _, t := range []struct {
		name                      string
		args                      []string
		artifactType              string
		inputSha256               string
		alwaysRequireArtifactName bool
		expectError               bool
	}{
		{
			name:         "two args are not allowed",
			args:         []string{"arg1", "arg2"},
			artifactType: "dir",
			expectError:  true,
		},
		{
			name:         "no args are not allowed",
			args:         []string{},
			artifactType: "dir",
			expectError:  true,
		},
		{
			name:         "empty args is not allowed",
			args:         []string{""},
			artifactType: "dir",
			expectError:  true,
		},
		{
			name:        "missing both artifact type and sha is not allowed",
			args:        []string{"arg1"},
			expectError: true,
		},
		{
			name:        "invalid sha256 is not allowed",
			args:        []string{"arg1"},
			inputSha256: "12345",
			expectError: true,
		},
		{
			name:         "happy case with artifact type",
			args:         []string{"arg1"},
			artifactType: "dir",
			expectError:  false,
		},
		{
			name:        "happy case with artifact sha",
			args:        []string{"arg1"},
			inputSha256: "8b4fd747df6882b897aa514af7b40571a7508cc78a8d48ae2c12f9f4bcb1598f",
			expectError: false,
		},
		{
			name:                      "throws an error when sha256 is provided and arg(filename) is not and it is expected",
			args:                      []string{""},
			inputSha256:               "8b4fd747df6882b897aa514af7b40571a7508cc78a8d48ae2c12f9f4bcb1598f",
			expectError:               true,
			alwaysRequireArtifactName: true,
		},
		{
			name:                      "does not throw an error when sha256 is provided and arg(filename) is not and it is NOT expected",
			args:                      []string{""},
			inputSha256:               "8b4fd747df6882b897aa514af7b40571a7508cc78a8d48ae2c12f9f4bcb1598f",
			expectError:               false,
			alwaysRequireArtifactName: false,
		},
		{
			name:                      "arguments with leading space cause a more detailed error message",
			args:                      []string{"/tmp", " "},
			inputSha256:               "8b4fd747df6882b897aa514af7b40571a7508cc78a8d48ae2c12f9f4bcb1598f",
			expectError:               true,
			alwaysRequireArtifactName: true,
		},
	} {
		suite.Run(t.name, func() {
			options := &fingerprintOptions{artifactType: t.artifactType}
			err := options.validateArtifactArg(t.args, t.inputSha256, t.alwaysRequireArtifactName)
			if t.expectError {
				require.Errorf(suite.T(), err, "error was expected but got none")
			} else {
				require.NoErrorf(suite.T(), err, "error was NOT expected but got %v", err)
			}
		})
	}
}

func (suite *CliUtilsTestSuite) TestValidateRegistryFlags() {
	for _, t := range []struct {
		name        string
		options     *fingerprintOptions
		expectError bool
	}{
		{
			name: "registry flags are valid",
			options: &fingerprintOptions{
				artifactType:     "docker",
				registryUsername: "user",
				registryPassword: "pass",
			},
		},
		{
			name: "non-docker type with registry flags set causes an error",
			options: &fingerprintOptions{
				artifactType:     "file",
				registryUsername: "user",
				registryPassword: "pass",
			},
			expectError: true,
		},
		{
			name: "missing username causes an error",
			options: &fingerprintOptions{
				artifactType:     "docker",
				registryPassword: "pass",
			},
			expectError: true,
		},
		{
			name: "missing password causes an error",
			options: &fingerprintOptions{
				artifactType:     "docker",
				registryUsername: "user",
			},
			expectError: true,
		},
	} {
		suite.Run(t.name, func() {
			err := ValidateRegistryFlags(&cobra.Command{}, t.options)
			if t.expectError {
				require.Errorf(suite.T(), err, "error was expected but got none")
			} else {
				require.NoErrorf(suite.T(), err, "error was NOT expected but got %v", err)
			}
		})
	}
}
