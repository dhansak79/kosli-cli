package sonar_test

import (
	"testing"

	"github.com/kosli-dev/cli/internal/sonar"
)

func newTaskScanConfig(t *testing.T, taskURL string) *sonar.SonarConfig {
	t.Helper()
	return &sonar.SonarConfig{
		APIToken:   "tok",
		WorkingDir: t.TempDir(),
		CETaskURL:  taskURL,
		MaxWait:    5,
	}
}

func newProjectScanConfig(t *testing.T, serverURL string) *sonar.SonarConfig {
	t.Helper()
	return &sonar.SonarConfig{
		APIToken:   "tok",
		WorkingDir: t.TempDir(),
		ProjectKey: revProjectKey,
		ServerURL:  serverURL,
		MaxWait:    5,
	}
}
