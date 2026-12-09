package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	keyring "github.com/zalando/go-keyring"
)

// MockConfigGetter is a mock implementation of the ConfigGetter interface
type MockConfigGetter struct {
	mock.Mock
}

// defaultConfigFilePath is a method that satisfies the ConfigGetter interface
func (m *MockConfigGetter) defaultConfigFilePath() string {
	args := m.Called()
	return args.String(0)
}

// Define the suite, and absorb the built-in basic suite
// functionality from testify - including a T() method which
// returns the current testing context
type ConfigCommandTestSuite struct {
	suite.Suite
}

func (suite *ConfigCommandTestSuite) SetupTest() {
	configPath := filepath.Join(suite.T().TempDir(), defaultConfigFilename)
	mockConfigGetter := new(MockConfigGetter)
	mockConfigGetter.Mock.On("defaultConfigFilePath").Return(configPath)
	defaultConfigFilePathFunc = mockConfigGetter.defaultConfigFilePath
	keyring.MockInit()
}

func (suite *ConfigCommandTestSuite) TearDownTest() {
	defaultConfigFilePathFunc = (&RealConfigGetter{}).defaultConfigFilePath
	global = new(GlobalOpts)
}

func (suite *ConfigCommandTestSuite) TestConfigCmd() {
	tests := []cmdTestCase{
		{
			wantError: true,
			name:      "cannot use --config-file with config command",
			cmd:       "config --config-file xyz",
			golden:    "Error: cannot use --config-file with config command\n",
		},
		{
			name:   "can configure org",
			cmd:    "config --org foo",
			golden: fmt.Sprintf("default config file [%s] updated successfully.\n", defaultConfigFilePathFunc()),
		},
		{
			name:   "can configure host",
			cmd:    "config --host https://foo.com",
			golden: fmt.Sprintf("default config file [%s] updated successfully.\n", defaultConfigFilePathFunc()),
		},
		{
			name:   "can configure max api retries",
			cmd:    "config --max-api-retries 1",
			golden: fmt.Sprintf("default config file [%s] updated successfully.\n", defaultConfigFilePathFunc()),
		},
		{
			name:   "can configure api token",
			cmd:    "config --api-token top-secret",
			golden: fmt.Sprintf("default config file [%s] updated successfully.\n", defaultConfigFilePathFunc()),
		},
		{
			name:   "can configure a non-global flag",
			cmd:    "config --set flow=bar",
			golden: fmt.Sprintf("default config file [%s] updated successfully.\n", defaultConfigFilePathFunc()),
		},
		{
			name:   "can unset a configured flag",
			cmd:    "config --unset flow",
			golden: fmt.Sprintf("default config file [%s] updated successfully.\n", defaultConfigFilePathFunc()),
		},
	}

	runTestCmd(suite.T(), tests)
}

func (suite *ConfigCommandTestSuite) TestEncryptedAPITokenRoundTrip() {
	const token = "round-trip-token"
	suite.T().Setenv("KOSLI_API_TOKEN", "")
	_, _, _, _, err := executeCommandC("config --api-token " + token)
	suite.Require().NoError(err)

	_, _, _, stderr, err := executeCommandC("version")
	suite.Require().NoError(err)
	suite.Equal(token, global.ApiToken)
	suite.NotContains(stderr, "as plain text")
}

// In order for 'go test' to run this suite, we need to create
// a normal test function and pass our suite to suite.Run
func TestConfigCommandTestSuite(t *testing.T) {
	suite.Run(t, new(ConfigCommandTestSuite))
}
