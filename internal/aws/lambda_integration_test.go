package aws

import (
	"slices"

	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

// TestGetLambdaPackageData is a smoke test for the real AWS integration.
// Filtering logic and fingerprint processing are covered by fake-backed tests
// (TestGetFilteredLambdaFuncs, TestGetLambdaPackageDataFromClient).
// These cases prove the real SDK wiring works.
func (suite *AWSTestSuite) TestGetLambdaPackageData() {
	type expectedFunction struct {
		name        string
		fingerprint string
	}
	for _, t := range []struct {
		name              string
		requireEnvVars    bool
		creds             *AWSStaticCreds
		filter            *filters.ResourceFilterOptions
		expectedFunctions []expectedFunction
		wantErr           bool
	}{
		{
			name: "invalid credentials causes an error",
			creds: &AWSStaticCreds{
				Region:          "eu-central-1",
				AccessKeyID:     "ssss",
				SecretAccessKey: "ssss",
			},
			filter:  &filters.ResourceFilterOptions{IncludeNames: []string{"cli-tests"}},
			wantErr: true,
		},
		{
			name: "can get zip package lambda function data",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			filter: &filters.ResourceFilterOptions{IncludeNames: []string{"cli-tests"}},
			expectedFunctions: []expectedFunction{{name: "cli-tests",
				fingerprint: "321e3c38e91262e5c72df4bd405e9b177b6f4d750e1af0b78ca2e2b85d6f91b4"}},
			requireEnvVars: true,
		},
		{
			name: "can get image package lambda function data",
			creds: &AWSStaticCreds{
				Region: "eu-central-1",
			},
			filter: &filters.ResourceFilterOptions{IncludeNames: []string{"cli-tests-docker"}},
			expectedFunctions: []expectedFunction{{name: "cli-tests-docker",
				fingerprint: "81c39092d135020659861cec366f275aba0340cd9644e1856baca6f8a3d296f9"}},
			requireEnvVars: true,
		},
	} {
		suite.Run(t.name, func() {
			skipIfCredsUnset(suite.T(), t.requireEnvVars, t.creds)
			data, err := t.creds.GetLambdaPackageData(t.filter, logger.NewStandardLogger())
			require.False(suite.T(), (err != nil) != t.wantErr,
				"GetLambdaPackageData() error = %v, wantErr %v", err, t.wantErr)
			if t.wantErr {
				return
			}
			require.Len(suite.T(), data, len(t.expectedFunctions))
			for _, expected := range t.expectedFunctions {
				found := slices.ContainsFunc(data, func(item *LambdaData) bool {
					fingerprint, ok := item.Digests[expected.name]
					return ok && fingerprint == expected.fingerprint
				})
				require.True(suite.T(), found, "expected function %s with fingerprint %s not found", expected.name, expected.fingerprint)
			}
		})
	}
}
