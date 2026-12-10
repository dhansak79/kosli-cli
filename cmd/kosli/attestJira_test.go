package main

import (
	"fmt"
	"os"
	"testing"

	billy "github.com/go-git/go-billy/v5"
	git "github.com/go-git/go-git/v5"
	"github.com/kosli-dev/cli/internal/testHelpers"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type jiraTestsAdditionalConfig struct {
	commitMessage string
	branchName    string
}

// Define the suite, and absorb the built-in basic suite
// functionality from testify - including a T() method which
// returns the current testing context
type AttestJiraCommandTestSuite struct {
	suite.Suite
	flowName              string
	trailName             string
	artifactFingerprint   string
	tmpDir                string
	workTree              *git.Worktree
	fs                    billy.Filesystem
	defaultKosliArguments string
}

func (suite *AttestJiraCommandTestSuite) SetupTest() {
	testHelpers.SkipIfEnvVarUnset(suite.T(), []string{"KOSLI_JIRA_API_TOKEN", "KOSLI_JIRA_USERNAME"})
	suite.flowName = "attest-jira"
	suite.trailName = "test-123"
	suite.artifactFingerprint = "7509e5bda0c762d2bac7f90d758b5b2263fa01ccbc542ab5e3df163be08e6ca9"
	global = &GlobalOpts{
		ApiToken: "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJpZCI6ImNkNzg4OTg5In0.e8i_lA_QrEhFncb05Xw6E_tkCHU9QfcY4OLTVUCHffY",
		Org:      "docs-cmd-test-user",
		Host:     "http://localhost:8001",
	}
	suite.defaultKosliArguments = fmt.Sprintf(" --flow %s --trail %s --host %s --org %s --api-token %s", suite.flowName, suite.trailName, global.Host, global.Org, global.ApiToken)

	var err error
	suite.tmpDir, err = os.MkdirTemp("", "testDir")
	require.NoError(suite.T(), err)
	_, suite.workTree, suite.fs, err = testHelpers.InitializeGitRepo(suite.tmpDir)
	require.NoError(suite.T(), err)

	CreateFlowWithTemplate(suite.flowName, "testdata/valid_template.yml", suite.T())
	BeginTrail(suite.trailName, suite.flowName, "", suite.T())
	CreateArtifactOnTrail(trailFixture{flow: suite.flowName, name: suite.trailName}, "cli",
		artifactFixture{name: "file1", fingerprint: suite.artifactFingerprint}, suite.T())
}

func (suite *AttestJiraCommandTestSuite) TearDownSuite() {
	err := os.RemoveAll(suite.tmpDir)
	require.NoError(suite.T(), err, "failed to remove temp dir %s", suite.tmpDir)
}

func (suite *AttestJiraCommandTestSuite) TestAttestJiraCmd() {
	groups := [][]cmdTestCase{
		suite.jiraArgumentCases(),
		suite.jiraIssueAndArtifactCases(),
		suite.jiraTrailAndTemplateCases(),
		suite.jiraAttachmentCases(),
		suite.jiraProjectKeyCases(),
		suite.jiraAssertionCases(),
		{suite.jiraInvalidAttestationNameCase()},
		suite.jiraTrailerSourceCases(),
		suite.jiraTrailerWarningCases(),
	}
	for _, cases := range groups {
		for _, test := range cases {
			execJiraTestCase(test, suite)
		}
	}
}

func execJiraTestCase(test cmdTestCase, suite *AttestJiraCommandTestSuite) {
	if test.additionalConfig != nil {
		branchName := test.additionalConfig.(jiraTestsAdditionalConfig).branchName
		if branchName != "" {
			err := testHelpers.CheckoutNewBranch(suite.workTree, branchName)
			require.NoError(suite.T(), err)
			defer testHelpers.CheckoutMaster(suite.workTree, suite.T())
		}
		msg := test.additionalConfig.(jiraTestsAdditionalConfig).commitMessage
		commitSha, err := testHelpers.CommitToRepo(suite.workTree, suite.fs, msg)
		require.NoError(suite.T(), err)

		test.cmd = test.cmd + " --commit " + commitSha
	}

	runTestCmd(suite.T(), []cmdTestCase{test})
}

// In order for 'go test' to run this suite, we need to create
// a normal test function and pass our suite to suite.Run
func TestAttestJiraCommandTestSuite(t *testing.T) {
	suite.Run(t, new(AttestJiraCommandTestSuite))
}
