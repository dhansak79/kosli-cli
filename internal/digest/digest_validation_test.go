package digest

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func (suite *DigestTestSuite) TestValidateDigest() {
	for _, t := range []struct {
		name        string
		sha256      string
		expectError bool
	}{
		{
			name:        "a valid sha256",
			sha256:      "db40d79b3a15b17ee9fcc2f49aa73736e0073de6b5a35c459268bb9a31e55139",
			expectError: false,
		},
		{
			name:        "a sha256 with characters outside [a-f0-9] is invalid",
			sha256:      "xyz0d79b3a15b17ee9fcc2f49aa73736e0073de6b5a35c459268bb9a31e55139",
			expectError: true,
		},
		{
			name:        "a sha256 with less than 64 characters is invalid",
			sha256:      "db40d79b3a15b17ee9fcc2f49aa73736e0073de6b5a3",
			expectError: true,
		},
		{
			name:        "a sha256 with more than 64 characters is invalid",
			sha256:      "db40d79b3a15b17ee9fcc2f49aa73736e0073de6b5a35c459268bb9a31e55139sd23",
			expectError: true,
		},
	} {
		suite.Run(t.name, func() {
			err := ValidateDigest(t.sha256)
			if t.expectError {
				require.Errorf(suite.T(), err, "TestValidateDigest: error was expected")
			} else {
				require.NoErrorf(suite.T(), err, "TestValidateDigest: error was NOT expected")
			}

		})
	}
}

// TestValidateDigestErrorMessage guards the exact error message. Command tests in
// cmd/kosli assert this text (including the regex pattern) in their golden output.
func (suite *DigestTestSuite) TestValidateDigestErrorMessage() {
	err := ValidateDigest("xxxx")
	require.EqualError(suite.T(),
		err,
		"xxxx is not a valid SHA256 fingerprint. It should match the pattern ^([a-f0-9]{64})$")
}

func BenchmarkValidateDigest(b *testing.B) {
	sha256 := "db40d79b3a15b17ee9fcc2f49aa73736e0073de6b5a35c459268bb9a31e55139"
	for b.Loop() {
		if err := ValidateDigest(sha256); err != nil {
			b.Fatal(err)
		}
	}
}
