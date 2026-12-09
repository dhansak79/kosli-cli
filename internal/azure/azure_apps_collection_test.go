package azure

import (
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestGetAzureAppsDataReturnsAnEmptySnapshotWhenNoAppsAreRunning(t *testing.T) {
	standin := newAzureStandin(t)
	standin.sites = []map[string]any{{
		"name":       "stopped-app",
		"kind":       "app",
		"properties": map[string]any{"state": "Stopped"},
	}}
	credentials := standinCredentials("public")
	credentials.AuthorityHost = standin.srv.URL
	credentials.ResourceManagerURL = standin.srv.URL

	apps, err := credentials.getAzureAppsData(nil, standin.srv.Client(), logger.NewStandardLogger())

	require.NoError(t, err)
	require.Equal(t, []*AppData{}, apps)
	for _, request := range standin.received() {
		require.NotEqual(t, "/api/zip/site/wwwroot/", request.Path)
	}
}
