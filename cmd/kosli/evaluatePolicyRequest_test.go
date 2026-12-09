package main

import (
	"fmt"

	"github.com/stretchr/testify/require"
)

func (suite *EvaluatePolicyCommandTestSuite) TestItSendsThePolicyAndTheTrailAndPrintsTheVerdict() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+ALLOWED`, combined)

	require.Len(suite.T(), fake.created, 1)
	require.Equal(suite.T(), 0, fake.trailReads, "the trail is read where the policy runs")
	require.Equal(suite.T(), 0, fake.unexpected)

	created := fake.created[0]
	context := created["context"].(map[string]any)
	require.Equal(suite.T(), []any{
		map[string]any{"flow": "my-flow", "trail": "my-trail"},
	}, context["trails"])

	files := created["policy"].(map[string]any)["files"].(map[string]any)
	require.Len(suite.T(), files, 1)
	require.Contains(suite.T(), files, "allow-all.rego", "the policy travels under its own name")
	require.Contains(suite.T(), files["allow-all.rego"], "package policy")
}

func (suite *EvaluatePolicyCommandTestSuite) TestItPassesParamsOnUnchanged() {
	for _, test := range []struct {
		name string
		flag string
		want map[string]any
	}{
		{"inline json", `--params '{"min_approvers":2}'`, map[string]any{"min_approvers": float64(2)}},
		{"a file", "--params @testdata/evaluate/params-low-threshold.json", map[string]any{"threshold": float64(3)}},
	} {
		suite.Run(test.name, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(suite.cmd(server.URL, test.flag))

			require.NoError(suite.T(), err)
			require.Equal(suite.T(), test.want, fake.created[0]["params"])
		})
	}
}

// The API's params field rejects a null where it accepts an empty object.
func (suite *EvaluatePolicyCommandTestSuite) TestNoParamsTravelAsAnEmptyObject() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.cmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.Equal(suite.T(), map[string]any{}, fake.created[0]["params"])
}

// Every trail resolves at one instant, which holds only if they travel in one
// evaluation.
func (suite *EvaluatePolicyCommandTestSuite) TestEveryContextGoesInOneEvaluation() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.cmd(server.URL,
		"--context trail=other-flow/second --context trail=my-flow/third"))

	require.NoError(suite.T(), err)
	require.Len(suite.T(), fake.created, 1, "one evaluation, however many trails")

	context := fake.created[0]["context"].(map[string]any)
	require.Equal(suite.T(), []any{
		map[string]any{"flow": "my-flow", "trail": "my-trail"},
		map[string]any{"flow": "other-flow", "trail": "second"},
		map[string]any{"flow": "my-flow", "trail": "third"},
	}, context["trails"], "named in the order given")
}

// The API stores a repeat once rather than refusing it, so refusing it here
// would be stricter than the thing being called.
func (suite *EvaluatePolicyCommandTestSuite) TestARepeatedContextIsSentAsGiven() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.cmd(server.URL, "--context trail=my-flow/my-trail"))

	require.NoError(suite.T(), err)
	context := fake.created[0]["context"].(map[string]any)
	require.Len(suite.T(), context["trails"], 2)
}

func (suite *EvaluatePolicyCommandTestSuite) TestAMalformedContextIsRefusedBeforeAnyRequest() {
	for _, test := range []struct {
		name  string
		value string
	}{
		{"no key", "my-flow/my-trail"},
		{"an unknown key", "artifact=my-flow/my-trail"},
		{"no flow and trail", "trail=my-trail"},
		{"an empty value", "trail="},
		{"an empty flow", "trail=/my-trail"},
		{"an empty trail", "trail=my-flow/"},
		{"more than a flow and a trail", "trail=my-flow/my-trail/extra"},
	} {
		suite.Run(test.name, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, combined, _, _, err := executeCommandC(fmt.Sprintf(
				"evaluate policy --context %s --path testdata/policies/allow-all.rego "+
					"--host %s --org test-org --api-token test-token --max-api-retries 0",
				test.value, server.URL))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "trail=<flow>/<trail>",
				"the refusal names the form it expects")
			require.Empty(suite.T(), fake.created, "nothing is sent")
			require.NotContains(suite.T(), combined, "RESULT")
		})
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestTooManyContextsAreRefusedBeforeAnyRequest() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	contexts := ""
	for i := 0; i <= maxServerSideTrails; i++ {
		contexts += fmt.Sprintf("--context trail=my-flow/trail-%d ", i)
	}

	_, _, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate policy %s--path testdata/policies/allow-all.rego "+
			"--host %s --org test-org --api-token test-token --max-api-retries 0",
		contexts, server.URL))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), fmt.Sprintf("%d", maxServerSideTrails))
	require.Empty(suite.T(), fake.created)
}
