package main

import (
	"fmt"

	"github.com/stretchr/testify/require"
)

func (suite *EvaluatePolicyCommandTestSuite) TestTheShorthandSendsThePath() {
	_, files := suite.evaluateWithFileFlags("-p testdata/policies/allow-all.rego")
	require.Equal(suite.T(), []string{"allow-all.rego"}, sortedKeys(files))
}

// --policy stays one release, because sdlc-policies runs the latest CLI and passes it.
func (suite *EvaluatePolicyCommandTestSuite) TestTheOldPolicyFlagStillSendsTheBundleAndWarns() {
	combined, files := suite.evaluateWithFileFlags("--policy testdata/policies/allow-all.rego")
	require.Equal(suite.T(), []string{"allow-all.rego"}, sortedKeys(files))
	require.Contains(suite.T(), combined, "Flag --policy has been deprecated, use --path instead")
}

func (suite *EvaluatePolicyCommandTestSuite) TestThePathAndTheOldPolicyFlagJoinOneBundle() {
	_, files := suite.evaluateWithFileFlags(
		"--path testdata/policies/bundle --policy testdata/policies/allow-all.rego")
	require.Contains(suite.T(), files, "allow-all.rego")
	require.Greater(suite.T(), len(files), 1)
}

func (suite *EvaluatePolicyCommandTestSuite) evaluateWithFileFlags(flags string) (string, map[string]any) {
	suite.T().Helper()
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(policyCommandWithContext(server.URL, flags))

	require.NoError(suite.T(), err)
	require.Len(suite.T(), fake.created, 1)
	files := fake.created[0]["policy"].(map[string]any)["files"].(map[string]any)
	return combined, files
}

func (suite *EvaluatePolicyCommandTestSuite) TestAnIdentifierSendsOnlyTheIdentifier() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.Len(suite.T(), fake.created, 1)
	require.Equal(suite.T(), map[string]any{"identifier": "pr-approved"}, fake.created[0]["policy"])
	require.Contains(suite.T(), combined, "RESULT")
}

func (suite *EvaluatePolicyCommandTestSuite) TestAVersionSuffixSendsThePinnedVersion() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(policyCommandWithContext(server.URL, "--identifier pr-approved@v2"))

	require.NoError(suite.T(), err)
	require.Len(suite.T(), fake.created, 1)
	require.Equal(suite.T(), map[string]any{"identifier": "pr-approved", "version": float64(2)},
		fake.created[0]["policy"])
}

func (suite *EvaluatePolicyCommandTestSuite) TestAMalformedVersionSuffixIsRefusedBeforeAnyRequest() {
	for _, reference := range []string{
		"pr-approved@", "pr-approved@latest", "pr-approved@v0", "pr-approved@v1.2",
		"pr-approved@2", "pr-approved@v02", "pr-approved@v+2", "@v2",
		"pr-approved@v9223372036854775808",
	} {
		suite.Run(reference, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(policyCommandWithContext(server.URL, "--identifier "+reference))

			require.Error(suite.T(), err)
			require.Equal(suite.T(), fmt.Sprintf(
				"invalid policy reference '%s': expected <identifier> or <identifier>@v<n>", reference),
				err.Error())
			require.Empty(suite.T(), fake.created, "nothing is sent")
		})
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestAnIdentifierAndFilesAreRefusedTogether() {
	for _, files := range []string{"--path testdata/policies/allow-all.rego", "--policy testdata/policies/allow-all.rego"} {
		suite.Run(files, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(suite.identifierCmd(server.URL, files))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "only one of --identifier or --path can be given")
			require.Empty(suite.T(), fake.created, "nothing is sent")
		})
	}
}

// KOSLI_IDENTIFIER binds to --identifier, so a pipeline that exports it must
// not have a --path quietly ignored or quietly preferred.
func (suite *EvaluatePolicyCommandTestSuite) TestAnIdentifierFromTheEnvironmentIsRefusedWithAPath() {
	suite.T().Setenv("KOSLI_IDENTIFIER", "pr-approved")
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.cmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "only one of --identifier or --path can be given")
	require.Empty(suite.T(), fake.created, "nothing is sent")
}

func (suite *EvaluatePolicyCommandTestSuite) TestAnEmptyIdentifierIsRefused() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(policyCommandWithContext(server.URL, "--identifier ''"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "flag '--identifier' was given an empty value")
	require.Empty(suite.T(), fake.created, "nothing is sent")
}

func (suite *EvaluatePolicyCommandTestSuite) TestAPublishedPolicyRefusalIsReportedAsTheServerPutIt() {
	for _, test := range []struct {
		name    string
		status  int
		message string
	}{
		{"an unknown policy", 404, "Rego policy 'pr-approved' does not exist in org 'test-org'"},
		{"no valid version", 400, "Rego policy 'pr-approved' has no valid version to evaluate"},
		{"too many trails", 400, "The policy evaluates one trail, but 2 were given"},
		{"params off the schema", 400, "Params do not match the params schema of version 3: threshold: 'x' is not of type 'integer'"},
	} {
		suite.Run(test.name, func() {
			server := newRefusingServer(suite.T(), test.status,
				fmt.Sprintf(`{"message":%q}`, test.message))

			_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL, ""))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), test.message)
			require.NotContains(suite.T(), combined, "RESULT")
		})
	}
}

// A policy comes from the machine that runs the command.
func (suite *EvaluatePolicyCommandTestSuite) TestARemotePolicyIsRefused() {
	for _, ref := range []string{"http://policies.example.com/pr.rego", "https://policies.example.com/pr.rego"} {
		suite.Run(ref, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, combined, _, _, err := executeCommandC(policyCommandWithContext(server.URL, "--path "+ref))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "--path")
			require.Empty(suite.T(), fake.created, "nothing is sent")
			require.NotContains(suite.T(), combined, "RESULT")
		})
	}
}
