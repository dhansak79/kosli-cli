package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type EvaluateServerSideTestSuite struct {
	suite.Suite
}

func (suite *EvaluateServerSideTestSuite) serverSideCmd(host, extra string) string {
	return fmt.Sprintf(
		"evaluate trail my-trail --flow my-flow --policy testdata/policies/allow-all.rego "+
			"--server-side --host %s --org test-org --api-token test-token --max-api-retries 0 %s",
		host, extra)
}

func (suite *EvaluateServerSideTestSuite) TestTheFlagIsInHelp() {
	for _, command := range []string{"trail", "trails"} {
		suite.Run(command, func() {
			_, combined, _, _, err := executeCommandC("evaluate " + command + " --help")

			require.NoError(suite.T(), err)
			require.Contains(suite.T(), combined, "--server-side")
		})
	}
}

// Both commands are deprecated, and the notice must stay off stdout so that
// --output json can still be piped into another tool.
func (suite *EvaluateServerSideTestSuite) TestTheDeprecationNoticeNamesEvaluatePolicyOnStderr() {
	for _, command := range []string{"trail", "trails"} {
		suite.Run(command, func() {
			server, _ := newFakeEvaluations(suite.T(), verdictAllowed)
			cmd := strings.Replace(suite.serverSideCmd(server.URL, "--output json"),
				"evaluate trail ", "evaluate "+command+" ", 1)

			_, _, stdout, stderr, err := executeCommandC(cmd)

			require.NoError(suite.T(), err)
			require.Contains(suite.T(), stderr,
				fmt.Sprintf("Command %q is deprecated, use 'kosli evaluate policy", command))
			require.Equal(suite.T(), localAllowedJSON, stdout)
		})
	}
}

// `evaluate input` names no trails, so there is no evaluation to create from
// it and the flag must not be there to reach for.
func (suite *EvaluateServerSideTestSuite) TestEvaluateInputHasNoSuchFlag() {
	_, combined, _, _, err := executeCommandC(
		"evaluate input --input-file testdata/evaluate/trail-input.json " +
			"--policy testdata/policies/allow-all.rego --server-side")

	require.Error(suite.T(), err)
	require.Contains(suite.T(), err.Error(), "unknown flag: --server-side")
	require.NotContains(suite.T(), combined, "ALLOWED")
}

func TestEvaluateServerSideTestSuite(t *testing.T) {
	suite.Run(t, new(EvaluateServerSideTestSuite))
}
