package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

/* The attest sonar command is used to attest scans from both SonarQube Server and SonarQube Cloud.
 * The sonar API token for SonarQube Server and Cloud will always be different, so we need
 * to have a separate test suite for each version of the command. This means we can easily
 * skip the SonarQube Server tests when we're testing SonarQube Cloud (with the SonarQube Cloud API token),
 * and vice-versa.
 *
 * Note that SonarQube Cloud regularly deletes older scans (see https://docs.sonarsource.com/sonarcloud/digging-deeper/housekeeping/ )
 * so the current report-task.txt files and the revisions used in the tests may not be valid in the future.
 * If/when this happens, they will need to be updated. There is an instruction file at testdata/sonar/update-sonarqube-test-data.txt
 *
 * Note also that if you want to run the SonarQube Server tests, there are a few steps to take:
 * 1. Set the environment variable SONARQUBE to something (value doesn't matter)
 * so we know which test suite to use.
 * 2. Set up an instance of SonarQube Server (or SonarQube Community on localhost), with a project that has been
 * scanned at least once.
 * 3. Replace testdata/sonar/sonarqube/.scannerwork/report-task.txt with the report-task.txt
 * from your SonarQube project (this should be located in a .scannerwork folder in
 * the base directory of your project) */

// In order for 'go test' to run this suite, we need to create
// a normal test function and pass our suite to suite.Run
func TestAttestSonarCommandTestSuite(t *testing.T) {
	suite.Run(t, new(AttestSonarCommandTestSuite))
	suite.Run(t, new(AttestSonarQubeCommandTestSuite))
}

func prepareSonarAttestation(t *testing.T) string {
	t.Helper()
	flowName := "attest-sonar"
	trailName := "test-123"
	artifactFingerprint := "7509e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9"
	global = &GlobalOpts{
		ApiToken: "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJpZCI6ImNkNzg4OTg5In0.e8i_lA_QrEhFncb05Xw6E_tkCHU9QfcY4OLTVUCHffY",
		Org:      "docs-cmd-test-user",
		Host:     "http://localhost:8001",
	}
	defaultKosliArguments := fmt.Sprintf(" --flow %s --trail %s --repo-root ../.. --host %s --org %s --api-token %s", flowName, trailName, global.Host, global.Org, global.ApiToken)
	CreateFlowWithTemplate(flowName, "testdata/valid_template.yml", t)
	BeginTrail(trailName, flowName, "", t)
	CreateArtifactOnTrail(trailFixture{flow: flowName, name: trailName}, "cli",
		artifactFixture{name: "file1", fingerprint: artifactFingerprint}, t)
	return defaultKosliArguments
}
