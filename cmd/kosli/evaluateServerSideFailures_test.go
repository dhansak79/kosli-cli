package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/kosli-dev/cli/internal/evaluations"
	"github.com/stretchr/testify/require"
)

// A policy that could not run has decided nothing. Reporting any of these as a
// denial would block a release over a typo in the policy.
func (suite *EvaluateServerSideTestSuite) TestABrokenPolicyIsNeverADenial() {
	for _, kind := range []string{
		"no_policy", "entrypoint", "compile", "result_shape",
		"input_shape", "evaluate", "enqueue_failed",
		// Not one of the agreed kinds. The set belongs to the evaluator, so an
		// unknown one has to reach the user rather than be flattened away.
		"future_kind",
	} {
		suite.Run(kind, func() {
			server, _ := newFakeEvaluations(suite.T(), fmt.Sprintf(
				`{"id":"01EVAL","status":"failed","requested_at":1.0,"recorded_at":1.0,`+
					`"error":{"kind":%q,"message":"policy.rego:4: something is wrong"}}`, kind))

			_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), kind)
			require.Contains(suite.T(), err.Error(), "policy.rego:4: something is wrong")
			require.NotContains(suite.T(), combined, "DENIED")
			require.NotContains(suite.T(), combined, "ALLOWED")
		})
	}
}

func (suite *EvaluateServerSideTestSuite) TestAFailureWithNoReasonIsStillNotADenial() {
	server, _ := newFakeEvaluations(suite.T(),
		`{"id":"01EVAL","status":"failed","requested_at":1.0,"recorded_at":1.0}`)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "01EVAL")
	require.NotContains(suite.T(), combined, "DENIED")
}

// Once the create has succeeded the evaluation exists and the server holds its
// answer, so a failure to read it back must name it. The create's own wording
// must not be reused either: it would blame a feature flag that has already let
// a create through, or deny support for a route the create just used.
func (suite *EvaluateServerSideTestSuite) TestAFailedReadNamesTheEvaluationAndNotTheRoute() {
	for _, test := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "the read is refused", status: http.StatusForbidden,
			body: `{"message":"Server-side evaluation is not enabled for this organization"}`},
		{name: "the read finds nothing", status: http.StatusNotFound, body: `{"detail":"Not Found"}`},
		{name: "the read keeps failing", status: http.StatusServiceUnavailable, body: `{}`},
	} {
		suite.Run(test.name, func() {
			server, fake := newFakeEvaluations(suite.T(), "")
			fake.readStatus, fake.verdict = test.status, test.body

			_, _, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), "01EVAL",
				"the evaluation exists, so say which one")
			require.NotContains(suite.T(), err.Error(), "does not support server-side evaluation",
				"the create just used this route")
			require.NotContains(suite.T(), err.Error(), "is-server-side-evaluation-enabled",
				"the flag already let the create through")
		})
	}
}

// The status decides, not what else the answer happens to carry.
func (suite *EvaluateServerSideTestSuite) TestAFailureCarryingAResultIsStillNotAVerdict() {
	server, _ := newFakeEvaluations(suite.T(),
		`{"id":"01EVAL","status":"failed","requested_at":1.0,"recorded_at":1.0,`+
			`"result":{"allow":true,"violations":[]},`+
			`"error":{"kind":"compile","message":"policy does not compile"}}`)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "compile")
	require.NotContains(suite.T(), combined, "ALLOWED", "a failure never prints a verdict")
	require.NotContains(suite.T(), combined, "DENIED")
}

// Without an id there is nothing to read the verdict back from, and asking
// anyway would fetch a different resource and then blame the answer.
func (suite *EvaluateServerSideTestSuite) TestAnEvaluationWithNoIdIsRefusedNotPolled() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)
	fake.createdBody = `{"status":"pending","requested_at":1.0,"recorded_at":1.0}`

	_, _, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "named no id")
	require.Equal(suite.T(), 0, fake.reads, "nothing to read back, so nothing is read")
}

// The shared HTTP client retries a 5xx, gives up and throws the body away, so
// the server's own sentence is gone by the time it reaches here.
func (suite *EvaluateServerSideTestSuite) TestAServerFaultGetsASentenceOfOurOwn() {
	server := newRefusingServer(suite.T(), http.StatusServiceUnavailable,
		`{"message":"Evaluation '01EVAL' could not be queued"}`)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "could not get a server-side evaluation")
	require.NotContains(suite.T(), err.Error(), "could not be queued", "the body is gone by now")
	require.NotContains(suite.T(), combined, "DENIED")
}

func (suite *EvaluateServerSideTestSuite) TestAWaitThatExpiresNamesTheEvaluationAndNoVerdict() {
	original := serverSideWaitOptions
	serverSideWaitOptions = evaluations.WaitOptions{
		Timeout: 20 * time.Millisecond,
		Initial: time.Millisecond,
		Max:     2 * time.Millisecond,
	}
	defer func() { serverSideWaitOptions = original }()

	server, _ := newFakeEvaluations(suite.T(), createdPending)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "still pending")
	require.Contains(suite.T(), err.Error(), "01EVAL", "name the evaluation still running")
	require.NotContains(suite.T(), err.Error(), "could not get a server-side evaluation",
		"the server answered, so this is not a transport failure")
	require.NotContains(suite.T(), combined, "DENIED")
	require.NotContains(suite.T(), combined, "ALLOWED")
}

// A refusal is reported as the status the API answered with, plus whatever it
// said about why. No advice, and no guessing at which kind of refusal it was.
func (suite *EvaluateServerSideTestSuite) TestARefusalIsReportedAsStatusAndMessage() {
	for _, test := range []struct {
		name   string
		status int
		body   string
		wants  string
		absent string
	}{
		{name: "a trail that does not exist", status: http.StatusNotFound,
			body:  `{"message":"These trails do not exist in org 'test-org': my-flow/my-trail"}`,
			wants: "These trails do not exist in org 'test-org': my-flow/my-trail"},
		{name: "an org that is not entitled", status: http.StatusForbidden,
			body:  `{"message":"Server-side evaluation is not enabled for this organization"}`,
			wants: "Server-side evaluation is not enabled for this organization"},
		{name: "a policy over the byte cap", status: http.StatusBadRequest,
			body:  `{"message":"policy bundle is 1048600 bytes, over the 1048576 byte limit"}`,
			wants: "policy bundle is 1048600 bytes, over the 1048576 byte limit"},

		// Nothing the API wrote, so the status is all there is to report, and
		// none of what did arrive should reach anybody.
		{name: "a proxy answering in html", status: http.StatusNotFound,
			body: `<html><body>404 Not Found</body></html>`, absent: "invalid character"},
		{name: "an answer with no body at all", status: http.StatusForbidden,
			body: ``, absent: "unexpected end of JSON input"},
		{name: "an object with no message", status: http.StatusNotFound,
			body: `{"detail":"Not Found"}`, absent: "map["},
		{name: "a message key holding nothing", status: http.StatusBadRequest,
			body: `{"message":""}`, absent: ": ."},
	} {
		suite.Run(test.name, func() {
			server := newRefusingServer(suite.T(), test.status, test.body)

			_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), fmt.Sprint(test.status),
				"the status the API answered with")
			if test.wants != "" {
				require.Contains(suite.T(), err.Error(), test.wants)
			}
			if test.absent != "" {
				require.NotContains(suite.T(), err.Error(), test.absent)
			}
			require.NotContains(suite.T(), combined, "DENIED")
		})
	}
}
