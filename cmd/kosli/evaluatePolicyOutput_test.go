package main

import (
	"fmt"
	"time"

	"github.com/kosli-dev/cli/internal/evaluations"
	"github.com/stretchr/testify/require"
)

// The evaluation is echoed as the server gave it, so the policy's outputs stay
// nested under result.outputs and no output name can clash with another field.
func (suite *EvaluatePolicyCommandTestSuite) TestItPrintsTheEvaluationAsTheServerGaveIt() {
	server, _ := newFakeEvaluations(suite.T(), verdictDeniedWithOutputs)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, "--output json"))

	require.NoError(suite.T(), err)
	require.JSONEq(suite.T(), verdictDeniedWithOutputs, combined)
}

// Asserting is opt-in: recording a decision is not a reason to fail the step
// that asked for it.
func (suite *EvaluatePolicyCommandTestSuite) TestADenialPrintsInFullAndExitsZero() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
	require.Contains(suite.T(), combined, "change is not approved")
}

func (suite *EvaluatePolicyCommandTestSuite) TestAssertFailsOnADenial() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, "--assert"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "policy denied")
	require.Regexp(suite.T(), `RESULT:\s+DENIED`, combined)
	require.Contains(suite.T(), combined, "change is not approved")
}

func (suite *EvaluatePolicyCommandTestSuite) TestAssertPassesOnAnAllow() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, "--assert"))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+ALLOWED`, combined)
}

// The verdict is printed before the assertion, so the page is the same
// whichever exit code follows.
func (suite *EvaluatePolicyCommandTestSuite) TestAssertStillPrintsTheVerdictInJson() {
	server, _ := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, "--assert --output json"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), combined, `"allow": false`)
	require.Contains(suite.T(), combined, "change is not approved")
}

// An evaluation that has not answered is never a verdict, with or without
// --assert.
func (suite *EvaluatePolicyCommandTestSuite) TestAnExpiredWaitNamesTheEvaluationAndNoVerdict() {
	for _, extra := range []string{"", "--assert"} {
		suite.Run("with "+extra, func() {
			original := serverSideWaitOptions
			serverSideWaitOptions = evaluations.WaitOptions{
				Timeout: 20 * time.Millisecond,
				Initial: time.Millisecond,
				Max:     2 * time.Millisecond,
			}
			defer func() { serverSideWaitOptions = original }()

			server, _ := newFakeEvaluations(suite.T(), createdPending)

			_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, extra))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "still pending")
			require.Contains(suite.T(), err.Error(), "01EVAL")
			require.NotContains(suite.T(), combined, "DENIED")
			require.NotContains(suite.T(), combined, "ALLOWED")
		})
	}
}

func (suite *EvaluatePolicyCommandTestSuite) TestTheRecordedDecisionIsReported() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowedWithDecision)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail"))

	require.NoError(suite.T(), err)
	require.Contains(suite.T(), combined, "01DECISION")
}

func (suite *EvaluatePolicyCommandTestSuite) TestTheRecordedDecisionIsReportedInJson() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowedWithDecision)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail --output json"))

	require.NoError(suite.T(), err)
	require.Contains(suite.T(), combined, `"decision_attestation_id": "01DECISION"`)
}

// The evaluation cites the version it ran, which for a published policy can be
// older than the newest one, so the caller sees what decided.
func (suite *EvaluatePolicyCommandTestSuite) TestThePublishedPolicyThatRanIsReported() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowedCitingAPublishedPolicy)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.Equal(suite.T(),
		"RESULT:  ALLOWED\n"+
			"POLICY:  pr-approved, version 3 (sha256:abc123)\n",
		combined)
}

func (suite *EvaluatePolicyCommandTestSuite) TestThePublishedPolicyThatRanIsReportedInJson() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowedCitingAPublishedPolicy)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL, "--output json"))

	require.NoError(suite.T(), err)
	require.JSONEq(suite.T(), verdictAllowedCitingAPublishedPolicy, combined)
}

func (suite *EvaluatePolicyCommandTestSuite) TestAnInlinePolicyIsReportedByItsDigest() {
	server, _ := newFakeEvaluations(suite.T(), verdictDeniedCitingAnInlinePolicy)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, ""))
	require.NoError(suite.T(), err)
	require.Contains(suite.T(), combined, "VIOLATIONS:  change is not approved\n")
	require.Contains(suite.T(), combined, "POLICY:      sha256:abc123\n")

	_, combined, _, _, err = executeCommandC(suite.cmd(server.URL, "--output json"))
	require.NoError(suite.T(), err)
	require.JSONEq(suite.T(), verdictDeniedCitingAnInlinePolicy, combined)
}

// A server from before the evaluation cited its policy sends none.
func (suite *EvaluatePolicyCommandTestSuite) TestNoPolicyIsReportedWhereTheServerCitesNone() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(suite.cmd(server.URL, ""))
	require.NoError(suite.T(), err)
	require.NotContains(suite.T(), combined, "POLICY")

	_, combined, _, _, err = executeCommandC(suite.cmd(server.URL, "--output json"))
	require.NoError(suite.T(), err)
	require.NotContains(suite.T(), combined, `"policy"`)
}

// Outputs stay under result.outputs, so a rule named policy cannot pass itself
// off as the policy that ran, and is still printed.
func (suite *EvaluatePolicyCommandTestSuite) TestAnOutputNamedPolicyStaysAnOutput() {
	server, _ := newFakeEvaluations(suite.T(), verdictAllowedWithAPolicyOutput)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL, "--output json"))
	require.NoError(suite.T(), err)
	require.JSONEq(suite.T(), verdictAllowedWithAPolicyOutput, combined)

	_, combined, _, _, err = executeCommandC(suite.identifierCmd(server.URL, ""))
	require.NoError(suite.T(), err)
	require.Contains(suite.T(), combined, "POLICY:  pr-approved, version 3 (sha256:abc123)\n")
	require.NotContains(suite.T(), combined, "forged")
}

// A refusal is reported in the API's own words, whatever it refused, so the
// command needs no opinion about each one.
func (suite *EvaluatePolicyCommandTestSuite) TestARefusalIsReportedAsTheServerPutIt() {
	for _, test := range []struct {
		name    string
		status  int
		message string
	}{
		{"an unknown control", 404, "Control 'SDLC-CTRL-0007' does not exist in org 'test-org'"},
		{"an unresolvable trail", 404, "These trails do not exist in org 'test-org': my-flow/my-trail"},
		{"an archived destination", 400, "Flow named 'release' has been archived for organization 'test-org'"},
		{"an organisation without the entitlement", 403,
			"Server-side evaluation is not enabled for this organization"},
	} {
		suite.Run(test.name, func() {
			server := newRefusingServer(suite.T(), test.status,
				fmt.Sprintf(`{"message":%q}`, test.message))

			_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
				"--control SDLC-CTRL-0007 --flow release --trail my-trail"))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), test.message)
			require.Contains(suite.T(), err.Error(), fmt.Sprintf("%d", test.status))
			require.NotContains(suite.T(), combined, "RESULT")
		})
	}
}

// A policy that could not run has decided nothing: it is never a denial, and
// nothing is recorded.
func (suite *EvaluatePolicyCommandTestSuite) TestAClassifiedFailureIsNotADenial() {
	server, _ := newFakeEvaluations(suite.T(),
		`{"id":"01EVAL","status":"failed","requested_at":1.0,"recorded_at":1.0,`+
			`"error":{"kind":"compile","message":"policy.rego:4: unexpected token"}}`)

	_, combined, _, _, err := executeCommandC(suite.identifierCmd(server.URL,
		"--control SDLC-CTRL-0007 --flow release --trail my-trail --assert"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "compile")
	require.Contains(suite.T(), err.Error(), "policy.rego:4: unexpected token")
	require.NotContains(suite.T(), err.Error(), "denied")
	require.NotContains(suite.T(), combined, "DENIED")
}
