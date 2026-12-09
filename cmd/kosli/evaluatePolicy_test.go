package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

// This repository's test environment has no evaluator, so every test drives
// the stub the server-side suite stands up.
type EvaluatePolicyCommandTestSuite struct {
	suite.Suite
}

func (suite *EvaluatePolicyCommandTestSuite) cmd(host, extra string) string {
	return policyCommandWithContext(host, "--path testdata/policies/allow-all.rego") + " " + extra
}

func (suite *EvaluatePolicyCommandTestSuite) identifierCmd(host, extra string) string {
	return policyCommandWithContext(host, "--identifier pr-approved") + " " + extra
}

func (suite *EvaluatePolicyCommandTestSuite) policyCmd(host string, roots ...string) string {
	policies := ""
	for _, root := range roots {
		policies += " --path " + root
	}
	return fmt.Sprintf("evaluate policy --context trail=my-flow/my-trail%s "+
		"--host %s --org test-org --api-token test-token --max-api-retries 0", policies, host)
}

func policyCommandWithContext(host, policyFlags string) string {
	return fmt.Sprintf("evaluate policy --context trail=my-flow/my-trail %s "+
		"--host %s --org test-org --api-token test-token --max-api-retries 0", policyFlags, host)
}

func TestEvaluatePolicyCommandTestSuite(t *testing.T) {
	suite.Run(t, new(EvaluatePolicyCommandTestSuite))
}
