package main

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/kosli-dev/cli/internal/requests"
	"github.com/stretchr/testify/require"
)

func TagControl(org, identifier string, tags map[string]string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/tags", org, "control", identifier)
	require.NoError(t, err, "control tag URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method:  http.MethodPatch,
		URL:     u,
		Payload: TagResourcePayload{SetTags: tags},
		Token:   global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "control should be tagged without error")
}

// TagRepo sets tags on a repo identified by its inner id via the API.
func TagRepo(org, innerID string, tags map[string]string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/tags", org, "repo", innerID)
	require.NoError(t, err, "repo tag URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method:  http.MethodPatch,
		URL:     u,
		Payload: TagResourcePayload{SetTags: tags},
		Token:   global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "repo should be tagged without error")
}

// TagFlow tags a flow with a key-value pair
func TagFlow(flowName, tagKey, tagValue string, t *testing.T) {
	t.Helper()
	o := &tagOptions{
		payload: TagResourcePayload{
			SetTags: map[string]string{tagKey: tagValue},
		},
	}
	err := o.run([]string{"flow", flowName})
	require.NoError(t, err, "flow should be tagged without error")
}

// TagEnv tags an environment with a key-value pair
func TagEnv(envName, tagKey, tagValue string, t *testing.T) {
	t.Helper()
	o := &tagOptions{
		payload: TagResourcePayload{
			SetTags: map[string]string{tagKey: tagValue},
		},
	}
	err := o.run([]string{"env", envName})
	require.NoError(t, err, "env should be tagged without error")
}
