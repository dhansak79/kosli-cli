package main

import (
	"fmt"

	"github.com/stretchr/testify/require"
)

func (suite *EvaluatePolicyCommandTestSuite) TestTheCommandIsListed() {
	_, listed, _, _, err := executeCommandC("evaluate --help")

	require.NoError(suite.T(), err)
	require.Contains(suite.T(), listed, evaluatePolicyShortDesc)
}

// The flags that only make sense on this machine are absent rather than
// hidden, because a hidden flag is still reachable.
func (suite *EvaluatePolicyCommandTestSuite) TestItOffersOnlyItsOwnFlags() {
	_, combined, _, _, err := executeCommandC("evaluate policy --help")

	require.NoError(suite.T(), err)
	for _, flag := range []string{"--context", "--path", "--params", "--output", "--assert"} {
		require.Contains(suite.T(), combined, flag)
	}
	for _, flag := range []string{"--server-side", "--attestations", "--show-input", "--no-assert", "--sync", "--policy"} {
		require.NotContains(suite.T(), combined, flag)
	}
	require.Contains(suite.T(), combined, "-p, --path")
}

// An author cannot see the evaluator, so the help is where they learn which
// of their files decide the verdict and which only travel with it.
func (suite *EvaluatePolicyCommandTestSuite) TestTheHelpSaysWhatTravelsAndWhatIsLoaded() {
	_, help, _, _, err := executeCommandC("evaluate policy --help")

	require.NoError(suite.T(), err)
	for _, says := range []string{
		"more than once", "*_test.rego", "data.json", "data.yaml", "data.yml",
		"*.ergo.yaml", "*.ergo.yml", "README.md", "dot-directories", "first `--path`",
		"link that leads outside",
	} {
		require.Contains(suite.T(), help, says)
	}
}

// What comes back is decided by the policy's annotations, not by a flag, so
// the help is the only place an author can learn it.
func (suite *EvaluatePolicyCommandTestSuite) TestTheHelpSaysWhichRulesAreEvaluated() {
	_, help, _, _, err := executeCommandC("evaluate policy --help")

	require.NoError(suite.T(), err)
	for _, says := range []string{
		"`allow`", "default allow", "entrypoint: true", "policy package", "undefined",
		"`result.outputs`",
	} {
		require.Contains(suite.T(), help, says)
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestTheHelpOffersTheIdentifier() {
	_, help, _, _, err := executeCommandC("evaluate policy --help")

	require.NoError(suite.T(), err)
	require.Contains(suite.T(), help, "--identifier")
	require.Contains(suite.T(), help, "current version")
	require.Contains(suite.T(), help, "<identifier>@v<n>")
}

func (suite *EvaluatePolicyCommandTestSuite) TestItNamesTheRequiredFlagItWasNotGiven() {
	for _, test := range []struct {
		missing string
		cmd     string
	}{
		{"context", "evaluate policy --path testdata/policies/allow-all.rego"},
		{"one of --identifier or --path is required", "evaluate policy --context trail=my-flow/my-trail"},
	} {
		suite.Run(test.missing, func() {
			_, _, _, _, err := executeCommandC(test.cmd + " --org test-org --api-token test-token")

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), test.missing)
		})
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestADryRunSendsNothing() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate policy --context trail=my-flow/my-trail "+
			"--path testdata/policies/allow-all.rego "+
			"--host %s --org test-org --api-token DRY_RUN --max-api-retries 0", server.URL))

	require.NoError(suite.T(), err)
	require.Empty(suite.T(), fake.created)
	require.Equal(suite.T(), 0, fake.reads, "nothing was created, so there is no verdict to wait for")
	require.NotContains(suite.T(), combined, "RESULT")
}
