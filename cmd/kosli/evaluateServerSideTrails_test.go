package main

import (
	"fmt"
	"strings"

	"github.com/stretchr/testify/require"
)

// Every trail resolves at one instant, which is only true if they travel in
// one evaluation. One request per trail would smear the answer across however
// long the reads took.
func (suite *EvaluateServerSideTestSuite) TestEveryTrailGoesInOneEvaluation() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, "first second third", ""))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+ALLOWED`, combined)
	require.Len(suite.T(), fake.created, 1, "one evaluation, however many trails")
	require.Equal(suite.T(), 0, fake.trailReads)

	context := fake.created[0]["context"].(map[string]any)
	require.Equal(suite.T(), []any{
		map[string]any{"flow": "my-flow", "trail": "first"},
		map[string]any{"flow": "my-flow", "trail": "second"},
		map[string]any{"flow": "my-flow", "trail": "third"},
	}, context["trails"], "named in the order given")
}

func (suite *EvaluateServerSideTestSuite) TestManyTrailsDenyAndAssertTogether() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, "first second", ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "policy denied")
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
}

func (suite *EvaluateServerSideTestSuite) TestManyTrailsCanBeAskedNotToAssert() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, "first second", "--no-assert"))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
}

// A repeat is stored once by the server rather than refused, so refusing it
// here would be stricter than the thing we are calling.
func (suite *EvaluateServerSideTestSuite) TestARepeatedTrailIsSentAsGiven() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, "same same", ""))

	require.NoError(suite.T(), err)
	context := fake.created[0]["context"].(map[string]any)
	require.Len(suite.T(), context["trails"], 2)
}

func (suite *EvaluateServerSideTestSuite) TestTheCeilingIsAHundredTrails() {
	suite.Run("a hundred are accepted", func() {
		server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

		_, _, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, trailNames(100), ""))

		require.NoError(suite.T(), err)
		require.Len(suite.T(), fake.created[0]["context"].(map[string]any)["trails"], 100)
	})

	suite.Run("a hundred and one are refused before anything is sent", func() {
		server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

		_, _, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, trailNames(101), ""))

		require.Error(suite.T(), err)
		require.Contains(suite.T(), err.Error(), "at most 100 trails")
		require.Contains(suite.T(), err.Error(), "101")
		require.Empty(suite.T(), fake.created, "refused here, so the server is never asked")
	})
}

// Both trail commands share the refusal, so neither can drift from the other.
func (suite *EvaluateServerSideTestSuite) TestTheRefusalCoversTheMultiTrailCommandToo() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(serverSideTrailsCmd(server.URL, "first second", "--show-input"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "--show-input is not supported with --server-side")
	require.Empty(suite.T(), fake.created)
}

func trailNames(count int) string {
	names := make([]string, count)
	for i := range names {
		names[i] = fmt.Sprintf("trail-%d", i)
	}
	return strings.Join(names, " ")
}

func serverSideTrailsCmd(host, trails, extra string) string {
	return fmt.Sprintf(
		"evaluate trails %s --flow my-flow "+
			"--policy testdata/policies/allow-all.rego --server-side "+
			"--host %s --org test-org --api-token test-token --max-api-retries 0 %s",
		trails, host, extra)
}
