package main

import (
	"fmt"

	"github.com/stretchr/testify/require"
)

// The body forbids what it does not name, so an unasked-for decision block is
// absent rather than empty.
func (suite *EvaluatePolicyCommandTestSuite) TestItAsksForNoDecision() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.cmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.NotContains(suite.T(), fake.created[0], "decision")
}

func (suite *EvaluatePolicyCommandTestSuite) TestControlRecordsADecisionWhereItIsTold() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail "+
			"--fingerprint b5bb9d8014a0f9b1d61e21e796d78dccdf1352f23cd32812f4850b878ae4944c"))

	require.NoError(suite.T(), err)
	require.Equal(suite.T(), map[string]any{
		"control":     "SDLC-CTRL-0007",
		"name":        "SDLC-CTRL-0007-decision",
		"flow":        "release",
		"trail":       "my-trail",
		"fingerprint": "b5bb9d8014a0f9b1d61e21e796d78dccdf1352f23cd32812f4850b878ae4944c",
	}, fake.created[0]["decision"])
}

// The default is computed here and sent, so the name is one the caller can
// predict.
func (suite *EvaluatePolicyCommandTestSuite) TestTheDecisionNameDefaultsToTheControl() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail"))

	require.NoError(suite.T(), err)
	decision := fake.created[0]["decision"].(map[string]any)
	require.Equal(suite.T(), "SDLC-CTRL-0007-decision", decision["name"])
	require.NotContains(suite.T(), decision, "fingerprint",
		"a decision about the trail carries no fingerprint")
}

func (suite *EvaluatePolicyCommandTestSuite) TestAGivenNameIsSentAsGiven() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail --name code-review-decision"))

	require.NoError(suite.T(), err)
	decision := fake.created[0]["decision"].(map[string]any)
	require.Equal(suite.T(), "code-review-decision", decision["name"])
}

// A pipeline sets the flow and the trail for every command it runs, so
// carrying them is not a reason to refuse a run that asked for no decision.
func (suite *EvaluatePolicyCommandTestSuite) TestADestinationWithoutAControlRecordsNothing() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, "--flow release --trail my-trail"))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+ALLOWED`, combined)
	require.NotContains(suite.T(), fake.created[0], "decision")
}

func (suite *EvaluatePolicyCommandTestSuite) TestWhatCannotBeAskedForIsRefusedBeforeAnyRequest() {
	for _, test := range []struct {
		name    string
		extra   string
		says    []string
		saysNot []string
	}{
		{"a name with no control", "--name code-review-decision",
			[]string{"--name", "--control"}, []string{"--fingerprint"}},
		{"a fingerprint with no control",
			"--fingerprint b5bb9d8014a0f9b1d61e21e796d78dccdf1352f23cd32812f4850b878ae4944c",
			[]string{"--fingerprint", "--control"}, []string{"--name"}},
		{"a name and a fingerprint with no control",
			"--name code-review-decision " +
				"--fingerprint b5bb9d8014a0f9b1d61e21e796d78dccdf1352f23cd32812f4850b878ae4944c",
			[]string{"--name", "--fingerprint", "--control"}, nil},
		{"a control with no destination", "--control SDLC-CTRL-0007",
			[]string{"--flow", "--trail"}, nil},
		{"a control with no trail", "--control SDLC-CTRL-0007 --flow release",
			[]string{"--trail"}, nil},
		// A malformed fingerprint is ours to catch, as on every other command
		// that takes one.
		{"a fingerprint that is not a SHA256",
			"--control SDLC-CTRL-0007 --flow release --trail my-trail --fingerprint sha256:abc",
			[]string{"not a valid SHA256"}, nil},
		// Refused before the request, which with --control records a decision.
		{"an output format that does not exist",
			"--control SDLC-CTRL-0007 --flow release --trail my-trail --output tabel",
			[]string{"tabel", "table", "json"}, nil},
	} {
		suite.Run(test.name, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL, test.extra))

			require.Error(suite.T(), err)
			for _, says := range test.says {
				require.Contains(suite.T(), err.Error(), says)
			}
			for _, saysNot := range test.saysNot {
				require.NotContains(suite.T(), err.Error(), saysNot,
					"the refusal names what was typed, not what was not")
			}
			require.Empty(suite.T(), fake.created, "nothing is sent")
			require.NotContains(suite.T(), combined, "RESULT")
		})
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestADecisionFromLocalFilesIsRefusedBeforeAnyRequest() {
	for _, files := range []string{"--path", "--policy"} {
		suite.Run(files, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, combined, _, _, err := executeCommandC(fmt.Sprintf(
				"evaluate policy --context trail=my-flow/my-trail %s testdata/policies/allow-all.rego "+
					"--control SDLC-CTRL-0007 --flow release --trail my-trail "+
					"--host %s --org test-org --api-token test-token --max-api-retries 0",
				files, server.URL))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "kosli publish rego-policy")
			require.Contains(suite.T(), err.Error(), "--identifier")
			require.Empty(suite.T(), fake.created, "nothing is sent")
			require.NotContains(suite.T(), combined, "RESULT")
		})
	}
}

// KOSLI_CONTROL binds to --control, so a pipeline that exports it is refused
// with --path as a typed --control is.
func (suite *EvaluatePolicyCommandTestSuite) TestAControlFromTheEnvironmentIsRefusedWithAPath() {
	suite.T().Setenv("KOSLI_CONTROL", "SDLC-CTRL-0007")
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.cmd(server.URL, "--flow release --trail my-trail"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "kosli publish rego-policy")
	require.Empty(suite.T(), fake.created, "nothing is sent")
}

// The environment satisfies the destination as the flags do.
func (suite *EvaluatePolicyCommandTestSuite) TestTheDestinationCanComeFromTheEnvironment() {
	suite.T().Setenv("KOSLI_FLOW", "release")
	suite.T().Setenv("KOSLI_TRAIL", "my-trail")
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.identifierCmd(server.URL, "--control SDLC-CTRL-0007"))

	require.NoError(suite.T(), err)
	decision := fake.created[0]["decision"].(map[string]any)
	require.Equal(suite.T(), "release", decision["flow"])
	require.Equal(suite.T(), "my-trail", decision["trail"])
}

// A denial is a decision: it is recorded whether or not the caller asked the
// command to fail.
func (suite *EvaluatePolicyCommandTestSuite) TestADenialAsksForItsDecisionToo() {
	server, fake := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail --assert"))

	require.Error(suite.T(), err, "--assert still fails the step")
	require.Contains(suite.T(), err.Error(), "policy denied")
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
	require.Contains(suite.T(), fake.created[0], "decision")
}
