package requests

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDebugPayloadOutput(t *testing.T) {
	type environment struct {
		Name              string `json:"name"`
		Type              string `json:"type"`
		Description       string `json:"description"`
		IncludeScaling    bool   `json:"include_scaling"`
		RequireProvenance bool   `json:"require_provenance"`
	}
	const expectedJSON = `{
    "name": "test-environment",
    "type": "K8S",
    "description": "test-environment",
    "include_scaling": true,
    "require_provenance": true
}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, http.MethodPut, r.Method)
		assert.JSONEq(t, expectedJSON, string(body))
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	endpoint := server.URL + "/api/v2/environments/test-org/test-environment"

	client, output := newOutputClient(t, true)
	response, err := client.Do(&RequestParams{
		Method: http.MethodPut,
		URL:    endpoint,
		Token:  "test-token",
		Payload: environment{
			Name:              "test-environment",
			Type:              "K8S",
			Description:       "test-environment",
			IncludeScaling:    true,
			RequireProvenance: true,
		},
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.Resp.StatusCode)

	// The empty-flag audit uses the method and URL to identify the request
	// whose payload it inspects.
	expected := fmt.Sprintf("############### PAYLOAD ###############\npayload sent to: PUT %s\nthis is the payload being sent: \n %s\n",
		endpoint, expectedJSON)
	require.Equal(t, expected, output.String())
}

func TestDebugDoesNotLogAnAbsentRequestBody(t *testing.T) {
	server := newReplyServer(t, http.StatusOK, `{"name":"test-environment"}`)
	client, output := newOutputClient(t, true)
	_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: server.URL})

	require.NoError(t, err)
	require.Empty(t, output.String())
}

func TestDebugLogsNonJSONErrorBody(t *testing.T) {
	const body = `<!DOCTYPE html><html><body><h1>403 Forbidden</h1><p>Blocked by proxy</p></body></html>`
	server := newReplyServer(t, http.StatusForbidden, body)
	var output bytes.Buffer
	client, err := NewKosliClient("", 1, true, logger.NewLogger(&output, &output, true))
	require.NoError(t, err)

	_, err = client.Do(&RequestParams{Method: http.MethodGet, URL: server.URL})
	require.EqualError(t, err, "HTTP 403 Forbidden: the response is not JSON, its body is logged above")
	require.Contains(t, output.String(), body)
}

func TestDryRunLogsRequestWithoutSendingIt(t *testing.T) {
	server := rejectUnexpectedRequests(t)
	cases := []struct {
		name       string
		method     string
		payload    any
		payloadLog string
	}{
		{name: "PUT with payload", method: http.MethodPut, payload: "some payload", payloadLog: "this is the payload that would be sent in a real run: \n \"some payload\"\n"},
		{name: "GET without payload", method: http.MethodGet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, output := newOutputClient(t, false)
			_, err := client.Do(&RequestParams{
				Method:   tc.method,
				URL:      server.URL,
				Password: "test-password",
				DryRun:   true,
				Payload:  tc.payload,
			})

			require.NoError(t, err)
			const header = "############### THIS IS A DRY-RUN  ###############\nthe request would have been sent to: "
			require.Equal(t, header+server.URL+"\n"+tc.payloadLog, output.String())
		})
	}
}

func TestMultipartDryRunOutput_IsPrettyPrinted(t *testing.T) {
	server := rejectUnexpectedRequests(t)
	client, output := newOutputClient(t, false)
	_, err := client.Do(&RequestParams{
		Method: http.MethodPut,
		URL:    server.URL,
		DryRun: true,
		Form: []FormItem{{
			Type:      "field",
			FieldName: "data_json",
			Content:   map[string]any{"key": "value", "nested": map[string]any{"a": 1}},
		}},
	})

	require.NoError(t, err)
	require.Contains(t, output.String(), "    \"key\": \"value\"", "dry-run output should pretty-print JSON fields")
	require.Contains(t, output.String(), "    \"nested\": {", "dry-run output should pretty-print nested JSON")
}

// The retry client logs each attempt with its full URL. Blank the session token
// on a pre-signed upload and keep the rest of the URL for debugging.
func TestCustomLoggerRedactsTheSecurityToken(t *testing.T) {
	var output bytes.Buffer
	cl := &CustomLogger{Logger: log.New(&output, "", 0)}

	cl.Printf("[DEBUG] %s %s", "PUT", "https://uploads.example.test/object?X-Amz-Credential=fixture%2Fs3&X-Amz-Security-Token=fixture-token%2F%2F&X-Amz-Signature=fixture")

	require.Equal(t, " PUT https://uploads.example.test/object?X-Amz-Credential=fixture%2Fs3&X-Amz-Security-Token=<redacted>&X-Amz-Signature=fixture\n", output.String())
}

func TestPayloadOutputPreservesUnformattedBody(t *testing.T) {
	const body = "plain-text request"
	req, err := http.NewRequest(http.MethodPut, requestTestURL, strings.NewReader(body))
	require.NoError(t, err)
	client, output := newOutputClient(t, false)

	require.NoError(t, client.PayloadOutput(req, nil, "request payload"))

	require.Contains(t, output.String(), body)
	restored, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	require.Equal(t, body, string(restored))
}

func TestPayloadOutputLogsUnformattedMultipartFields(t *testing.T) {
	req, err := http.NewRequest(http.MethodPut, requestTestURL, nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=fixture")
	client, output := newOutputClient(t, false)

	err = client.PayloadOutput(req, map[string]any{"data": []byte("plain-text field")}, "request payload")

	require.NoError(t, err)
	require.Equal(t, "request payload\nField: data, Value: plain-text field\n", output.String())
}

func TestPayloadOutputReportsBodyReadErrors(t *testing.T) {
	reader := iotest.ErrReader(errors.New("request body read failed"))
	req, err := http.NewRequest(http.MethodPut, requestTestURL, reader)
	require.NoError(t, err)
	client, _ := newOutputClient(t, false)

	err = client.PayloadOutput(req, nil, "request payload")

	require.ErrorContains(t, err, "failed to read request body")
	require.ErrorContains(t, err, "request body read failed")
}

func newOutputClient(t *testing.T, debug bool) (*Client, *bytes.Buffer) {
	t.Helper()
	var output bytes.Buffer
	client, err := NewKosliClient("", 1, debug, logger.NewLogger(&output, &output, false))
	require.NoError(t, err)
	return client, &output
}

func rejectUnexpectedRequests(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("dry run sent %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	return server
}
