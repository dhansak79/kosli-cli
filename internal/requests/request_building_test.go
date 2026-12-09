package requests

import (
	"io"
	"net/http"
	"testing"

	"github.com/kosli-dev/cli/internal/version"
	"github.com/stretchr/testify/require"
)

const requestTestURL = "https://example.test/api/v2/example"

func TestNewHTTPRequestWithBearerToken(t *testing.T) {
	params := RequestParams{Method: http.MethodGet, URL: requestTestURL, Token: "test-token"}
	req := buildRequestForTest(t, params)

	require.Equal(t, "Bearer test-token", req.Header.Get("Authorization"))
	require.Equal(t, "application/json; charset=utf-8", req.Header.Get("Content-Type"))
	require.Nil(t, req.Body)
}

func TestNewHTTPRequestWithBasicAuth(t *testing.T) {
	cases := []struct {
		name     string
		username string
	}{
		{name: "username and password", username: "user"},
		{name: "password only"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			params := RequestParams{Method: http.MethodGet, URL: requestTestURL, Username: tc.username, Password: "password"}
			req := buildRequestForTest(t, params)

			requireBasicAuth(t, req, tc.username)
			require.Equal(t, "application/json; charset=utf-8", req.Header.Get("Content-Type"))
			require.Nil(t, req.Body)
		})
	}
}

func TestNewHTTPRequestWithAdditionalHeaders(t *testing.T) {
	headers := map[string]string{"HEADER1": "VALUE1", "HEADER2": "VALUE2"}
	params := RequestParams{
		Method:            http.MethodGet,
		URL:               requestTestURL,
		Username:          "user",
		Password:          "password",
		AdditionalHeaders: headers,
	}
	req := buildRequestForTest(t, params)

	requireBasicAuth(t, req, "user")
	require.Equal(t, "application/json; charset=utf-8", req.Header.Get("Content-Type"))
	require.Nil(t, req.Body)
	for name, want := range headers {
		require.Equal(t, want, req.Header.Get(name))
	}
}

func TestNewHTTPRequestWithJSONPayload(t *testing.T) {
	params := RequestParams{
		Method:   http.MethodPost,
		URL:      requestTestURL,
		Username: "user",
		Password: "password",
		Payload:  "test payload",
	}
	req := buildRequestForTest(t, params)

	requireBasicAuth(t, req, "user")
	require.Equal(t, "application/json; charset=utf-8", req.Header.Get("Content-Type"))
	body, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	require.Equal(t, `"test payload"`, string(body))
}

func TestNewHTTPRequestWithMultipartForm(t *testing.T) {
	params := RequestParams{
		Method: http.MethodPost,
		URL:    requestTestURL,
		Token:  "test-token",
		Form: []FormItem{
			{Type: "field", FieldName: "field1", Content: "some content"},
			{Type: "file", FieldName: "field2", Content: multipartFixturePath(t)},
		},
	}
	req := buildRequestForTest(t, params)

	require.Equal(t, "Bearer test-token", req.Header.Get("Authorization"))
	require.Contains(t, req.Header.Get("Content-Type"), "multipart/form-data; boundary=")
}

func TestNewHTTPRequestRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name   string
		params RequestParams
	}{
		{name: "leading space in URL", params: RequestParams{Method: http.MethodGet, URL: " " + requestTestURL}},
		{name: "unsupported JSON payload", params: RequestParams{Method: http.MethodPost, URL: requestTestURL, Payload: make(chan string)}},
		{
			name: "unsupported multipart field content",
			params: RequestParams{
				Method: http.MethodPost,
				URL:    requestTestURL,
				Form:   []FormItem{{Type: "field", FieldName: "field1", Content: make(chan string)}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := tc.params.newHTTPRequest()
			require.Error(t, err)
		})
	}
}

func TestNonMultipartJSON_IsCompact(t *testing.T) {
	params := RequestParams{
		Method:  http.MethodPut,
		URL:     requestTestURL,
		Payload: map[string]any{"key": "value", "nested": map[string]any{"a": 1}},
	}
	req := buildRequestForTest(t, params)

	body, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	require.NotContains(t, string(body), "    ", "non-multipart JSON body should not contain indentation")
	require.NotContains(t, string(body), "\n", "non-multipart JSON body should be on a single line")
}

func buildRequestForTest(t *testing.T, params RequestParams) *http.Request {
	t.Helper()
	req, _, err := params.newHTTPRequest()
	require.NoError(t, err)
	require.Equal(t, params.Method, req.Method)
	require.Equal(t, "Kosli/"+version.GetVersion(), req.UserAgent())
	return req
}

func requireBasicAuth(t *testing.T, req *http.Request, username string) {
	t.Helper()
	user, pass, ok := req.BasicAuth()
	require.True(t, ok)
	require.Equal(t, username, user)
	require.Equal(t, "password", pass)
}
