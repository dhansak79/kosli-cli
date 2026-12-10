package main

import (
	"fmt"

	"github.com/stretchr/testify/require"
)

func (suite *EvaluateServerSideTestSuite) TestItSendsThePolicyAndTheTrailAndPrintsTheVerdict() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, ""))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+ALLOWED`, combined)

	require.Len(suite.T(), fake.created, 1, "one evaluation, not one per trail")
	require.Equal(suite.T(), 0, fake.trailReads, "the server reads the trail, not us")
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

// Without the flag nothing about the command changes, which is the promise the
// whole ticket rests on.
func (suite *EvaluateServerSideTestSuite) TestWithoutTheFlagNoEvaluationIsCreated() {
	server, fake := newFakeEvaluations(suite.T(), verdictDenied)

	_, combined, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate trail my-trail --flow my-flow --policy testdata/policies/allow-all.rego "+
			"--host %s --org test-org --api-token test-token --max-api-retries 0", server.URL))

	require.NoError(suite.T(), err)
	require.Regexp(suite.T(), `RESULT:\s+ALLOWED`, combined)
	require.Equal(suite.T(), 1, fake.trailReads, "the trail is read locally, as before")
	require.Empty(suite.T(), fake.created, "no evaluation is created")
	require.Equal(suite.T(), 0, fake.reads)
}

// The evaluate commands carry no --dry-run flag of their own, because until
// now they only ever read. The sentinel API token is the way in, and it has to
// keep working: a dry run must reach the network no more than any other.
func (suite *EvaluateServerSideTestSuite) TestADryRunSendsNothing() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(fmt.Sprintf(
		"evaluate trail my-trail --flow my-flow --policy testdata/policies/allow-all.rego "+
			"--server-side --host %s --org test-org --api-token DRY_RUN --max-api-retries 0", server.URL))

	require.NoError(suite.T(), err)
	require.Empty(suite.T(), fake.created)
	require.Equal(suite.T(), 0, fake.reads, "nothing was created, so there is nothing to wait for")
	require.Equal(suite.T(), 0, fake.unexpected)
}

// Two flags have no server-side answer. Refusing them is kinder than
// accepting them and quietly doing something else: a filter that is ignored
// would evaluate more than the caller asked about, and an input shown from
// here would not be the input the server judged.
func (suite *EvaluateServerSideTestSuite) TestItRefusesWhatTheServerCannotDo() {
	for _, test := range []struct {
		name    string
		extra   string
		message string
	}{
		{
			name:    "filtering attestations",
			extra:   "--attestations some-attestation",
			message: "--attestations is not supported with --server-side",
		},
		{
			name:    "showing the policy input",
			extra:   "--show-input",
			message: "--show-input is not supported with --server-side",
		},
		{
			name:    "adding policy rules to the output",
			extra:   "--output-rule report",
			message: "--output-rule is not supported with --server-side; the server returns what the policy annotates",
		},
	} {
		suite.Run(test.name, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, combined, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, test.extra))

			require.Error(suite.T(), err)
			require.Contains(suite.T(), err.Error(), test.message)
			require.Empty(suite.T(), fake.created, "refused before anything is sent")
			require.Equal(suite.T(), 0, fake.reads)
			require.NotContains(suite.T(), combined, "ALLOWED")
		})
	}
}

func (suite *EvaluateServerSideTestSuite) TestPolicyParametersTravelUnchanged() {
	for _, test := range []struct {
		name  string
		extra string
		want  map[string]any
	}{
		{
			name:  "given inline",
			extra: `--params '{"threshold":2}'`,
			want:  map[string]any{"threshold": float64(2)},
		},
		{
			name:  "read from a file",
			extra: "--params @testdata/evaluate/params-low-threshold.json",
			want:  map[string]any{"threshold": float64(3)},
		},
		{
			name:  "not given at all",
			extra: "",
			want:  map[string]any{},
		},
	} {
		suite.Run(test.name, func() {
			server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

			_, _, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, test.extra))

			require.NoError(suite.T(), err)
			require.Equal(suite.T(), test.want, fake.created[0]["params"])
		})
	}
}

func (suite *EvaluateServerSideTestSuite) TestUnreadableParametersAreRefusedBeforeAnythingIsSent() {
	server, fake := newFakeEvaluations(suite.T(), verdictAllowed)

	_, _, _, _, err := executeCommandC(suite.serverSideCmd(server.URL, "--params not-json"))

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "failed to parse --params")
	require.Empty(suite.T(), fake.created)
}
