package main

import (
	log "github.com/kosli-dev/cli/internal/logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func (suite *CliUtilsTestSuite) TestGetSha256Digest() {
	for _, tc := range []struct {
		name         string
		options      fingerprintOptions
		artifactName string
	}{
		{
			name:    "not supported artifact type returns an error.",
			options: fingerprintOptions{artifactType: "unknown"},
		},
		{
			name:         "non-existing dir returns an error.",
			options:      fingerprintOptions{artifactType: "dir"},
			artifactName: "non-existing",
		},
		{
			name:         "non-existing file returns an error.",
			options:      fingerprintOptions{artifactType: "file"},
			artifactName: "non-existing.txt",
		},
		{
			name:         "non-existing docker image returns an error.",
			options:      fingerprintOptions{artifactType: "docker"},
			artifactName: "registry/non-existing",
		},
		{
			name: "getting digest from docker registry fails when credentials are invalid",
			options: fingerprintOptions{
				artifactType:     "docker",
				registryProvider: "dockerhub",
				registryUsername: "user",
				registryPassword: "pass",
			},
			artifactName: "merkely/change",
		},
		{
			name: "getting digest from docker registry fails when provider is not supported",
			options: fingerprintOptions{
				artifactType:     "docker",
				registryProvider: "unknown",
				registryUsername: "user",
				registryPassword: "pass",
			},
			artifactName: "merkely/change",
		},
	} {
		suite.Run(tc.name, func() {
			_, err := GetSha256Digest(tc.artifactName, &tc.options, log.NewStandardLogger())
			require.Error(suite.T(), err)
		})
	}
}

func (suite *CliUtilsTestSuite) TestValidateArtifactArg() {
	const validFingerprint = "8b4fd747df6882b897aa514af7b40571a7508cc78a8d48ae2c12f9f4bcb1598f"
	for _, t := range []struct {
		name                      string
		args                      []string
		artifactType              string
		inputSha256               string
		alwaysRequireArtifactName bool
		wantError                 string
	}{
		{
			name:         "two args are not allowed",
			args:         []string{"arg1", "arg2"},
			artifactType: "dir",
			wantError:    "only one argument",
		},
		{
			name:         "no args are not allowed",
			args:         []string{},
			artifactType: "dir",
			wantError:    "is required when --fingerprint is not provided",
		},
		{
			name:         "empty args is not allowed",
			args:         []string{""},
			artifactType: "dir",
			wantError:    "is required when --fingerprint is not provided",
		},
		{
			name:      "missing both artifact type and sha is not allowed",
			args:      []string{"arg1"},
			wantError: "either --artifact-type or --fingerprint must be specified",
		},
		{
			name:        "invalid sha256 is not allowed",
			args:        []string{"arg1"},
			inputSha256: "12345",
			wantError:   "is not a valid SHA256 fingerprint",
		},
		{
			name:         "happy case with artifact type",
			args:         []string{"arg1"},
			artifactType: "dir",
		},
		{
			name:        "happy case with artifact sha",
			args:        []string{"arg1"},
			inputSha256: validFingerprint,
		},
		{
			name:                      "throws an error when sha256 is provided and arg(filename) is not and it is expected",
			args:                      []string{""},
			inputSha256:               validFingerprint,
			wantError:                 "docker image name or file/dir path is required",
			alwaysRequireArtifactName: true,
		},
		{
			name:        "does not throw an error when sha256 is provided and arg(filename) is not and it is NOT expected",
			args:        []string{""},
			inputSha256: validFingerprint,
		},
		{
			name:      "arguments with leading space cause a more detailed error message",
			args:      []string{"/tmp", " "},
			wantError: "Arguments with a leading space",
		},
	} {
		suite.Run(t.name, func() {
			options := &fingerprintOptions{artifactType: t.artifactType}
			err := options.validateArtifactArg(t.args, t.inputSha256, t.alwaysRequireArtifactName)
			if t.wantError != "" {
				require.ErrorContains(suite.T(), err, t.wantError)
				return
			}
			require.NoError(suite.T(), err)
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
