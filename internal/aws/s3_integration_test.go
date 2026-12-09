package aws

import (
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

// TestGetS3Data is a smoke test for the real AWS integration.
// Path and regex filtering, fingerprinting and naming, pagination and error
// propagation are covered by fake-backed tests (TestGetS3DataFromClient,
// TestGetS3DataFromClientFilterEquivalence). These cases prove the real SDK
// wiring works.
func (suite *AWSTestSuite) TestGetS3Data() {
	for _, t := range []struct {
		name            string
		requireEnvVars  bool // indicates that a test case needs real credentials from env vars
		creds           *AWSStaticCreds
		bucketName      string
		includePaths    []string
		excludePaths    []string
		wantFingerprint string
		wantErr         bool
	}{
		{
			name: "invalid credentials causes an error",
			creds: &AWSStaticCreds{
				Region:          "eu-central-1",
				AccessKeyID:     "ssss",
				SecretAccessKey: "ssss",
			},
			bucketName: "kosli-cli-public",
			wantErr:    true,
		},
		{
			name: "providing wrong region causes an error",
			creds: &AWSStaticCreds{
				Region: "ap-south-1",
			},
			bucketName:     "kosli-cli-public",
			requireEnvVars: true,
			wantErr:        true,
		},
		{
			name: "can get S3 bucket data from entire bucket",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			bucketName:     "kosli-cli-public",
			requireEnvVars: true,
		},
		{
			name: "can get S3 bucket data. includePaths is a file",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			bucketName:      "kosli-cli-public",
			includePaths:    []string{"README.md"},
			requireEnvVars:  true,
			wantFingerprint: "77b1b4df1eb620e05ce365e9e84d37a7e04fde8a66251c121773d013dfba0ee6",
		},
	} {
		suite.Run(t.name, func() {
			skipIfCredsUnset(suite.T(), t.requireEnvVars, t.creds)
			data, err := t.creds.GetS3Data(S3SnapshotOptions{
				Bucket: t.bucketName,
				Filter: S3ObjectFilter{
					IncludePaths: t.includePaths,
					ExcludePaths: t.excludePaths,
				},
				Limits: DefaultDownloadLimits,
			}, logger.NewStandardLogger())
			require.False(suite.T(), (err != nil) != t.wantErr,
				"GetS3Data() error = %v, wantErr %v", err, t.wantErr)
			if !t.wantErr {
				if t.wantFingerprint == "" {
					require.Contains(suite.T(), data[0].Digests, t.bucketName)
				} else {
					require.Equal(suite.T(), t.wantFingerprint, data[0].Digests[t.bucketName])
				}
			}
		})
	}
}
