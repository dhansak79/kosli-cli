package main

import (
	"encoding/json"

	"github.com/stretchr/testify/require"
)

// The verdict is the same either way, so the page must be too.
func (suite *EvaluateServerSideTestSuite) TestItPrintsTheSameJsonAsTheLocalPath() {
	for _, test := range []struct {
		name    string
		verdict string
	}{
		{"the server sent an empty violations list", verdictAllowed},
		{"the server sent no violations list at all", verdictAllowedNoList},
		{"the server sent an empty violations output", verdictAllowedOutputsNoViolations},
		{"the server sent no outputs", verdictAllowedNoOutputs},
		{"the server cited the policy it ran", verdictAllowedCitingAPublishedPolicy},
	} {
		suite.Run(test.name, func() {
			server, _ := newFakeEvaluations(suite.T(), test.verdict)

			_, _, stdout, _, err := executeCommandC(suite.serverSideCmd(server.URL, "--output json"))

			require.NoError(suite.T(), err)
			require.Equal(suite.T(), localAllowedJSON, stdout)
		})
	}
}

func (suite *EvaluateServerSideTestSuite) TestADenialIsPrintedAndAsserted() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err, "a denial exits non-zero by default")
	require.Contains(suite.T(), err.Error(), "policy denied")
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
	require.Contains(suite.T(), combined, "change is not approved")
}

func (suite *EvaluateServerSideTestSuite) TestADenialCanBeAskedNotToAssert() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, "--no-assert"))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
}

func (suite *EvaluateServerSideTestSuite) TestADenialStillAssertsInJson() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, "--output json"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), combined, `"allow": false`)
	require.Contains(suite.T(), combined, "change is not approved")
}

// The policy decides what it outputs, so everything the server returns is
// printed, beside allow as a local --output-rule value would be.
func (suite *EvaluateServerSideTestSuite) TestEveryOutputIsPrintedInJson() {
	printed := suite.serverSideJSONOutput(verdictDeniedWithOutputs)
	require.Equal(suite.T(), map[string]any{
		"allow":      false,
		"violations": []any{"change is not approved"},
		"report":     map[string]any{"compliant": false},
	}, printed)
}

func (suite *EvaluateServerSideTestSuite) TestADenialFromTheOutputsIsPrintedAndAsserted() {
	server, _ := newFakeEvaluations(suite.T(), verdictDeniedWithOutputs)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "change is not approved")
	require.Regexp(suite.T(), `VIOLATIONS:\s+change is not approved`, combined)
	require.NotContains(suite.T(), combined, "compliant", "other outputs are JSON only")
}

// A violation may be a record rather than a message, and a table row shows it
// as the JSON it is rather than as Go's rendering of a map.
func (suite *EvaluateServerSideTestSuite) TestAStructuredViolationIsPrintedAsJson() {
	server, _ := newFakeEvaluations(suite.T(), verdictDeniedStructured)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), combined, `{"cause":"absent","check":"approved"}`)
	require.Contains(suite.T(), err.Error(), `{"cause":"absent","check":"approved"}`)
	require.NotContains(suite.T(), combined, "map[")
}

// An output cannot stand in for a key the page already gives a meaning, or it
// could flip the verdict the exit code is read from.
func (suite *EvaluateServerSideTestSuite) TestAnOutputNamedLikeAReservedKeyIsLeftOut() {
	printed := suite.serverSideJSONOutput(verdictDeniedReservedOutputs)
	require.Equal(suite.T(), map[string]any{
		"allow":      false,
		"violations": []any{"change is not approved"},
	}, printed)
}

// violations is the policy's own shape, so a denial keeps its reason when it
// is not a list.
func (suite *EvaluateServerSideTestSuite) TestViolationsThatAreNotAListArePrintedAsOneRow() {
	server, _ := newFakeEvaluations(suite.T(), verdictDeniedKeyedViolations)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Regexp(suite.T(), `VIOLATIONS:\s+\{"approved":"absent"\}`, combined)
	require.Contains(suite.T(), err.Error(), `{"approved":"absent"}`)
}

func (suite *EvaluateServerSideTestSuite) serverSideJSONOutput(verdict string) map[string]any {
	suite.T().Helper()
	server, _ := newFakeEvaluations(suite.T(), verdict)

	_, _, stdout, _, err := executeCommandC(suite.serverSideCmd(server.URL, "--output json --no-assert"))

	require.NoError(suite.T(), err)
	var printed map[string]any
	require.NoError(suite.T(), json.Unmarshal([]byte(stdout), &printed))
	return printed
}
