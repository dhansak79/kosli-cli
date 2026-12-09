package main

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/kosli-dev/cli/internal/requests"
	"github.com/stretchr/testify/require"
)

// CreateControl creates a control in the org via the API.
func CreateControl(org, identifier, name string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/controls", org)
	require.NoError(t, err, "control URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method:  http.MethodPost,
		URL:     u,
		Payload: map[string]string{"identifier": identifier, "name": name},
		Token:   global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "control should be created without error")
}

func ArchiveControl(org, identifier string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/controls", org, identifier, "archive")
	require.NoError(t, err, "control archive URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method: http.MethodPost,
		URL:    u,
		Token:  global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "control should be archived without error")
}
