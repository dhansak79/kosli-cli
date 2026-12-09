package requests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDoReturnsSuccessfulResponse(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		status   int
		body     string
		password string
	}{
		{name: "GET with basic authentication", method: http.MethodGet, status: http.StatusOK, body: `{"name":"environment"}`, password: "test-password"},
		{name: "PUT created", method: http.MethodPut, status: http.StatusCreated, body: `{"sha":"8b4fd747df6882b897aa514af7b40571a7508cc78a8d48ae2c12f9f4bcb1598f","name":"artifact"}`},
		{name: "202 returns its body", method: http.MethodPut, status: http.StatusAccepted, body: `{"status": "pending"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := newReplyServer(t, tc.status, tc.body)
			client, output := newOutputClient(t, false)
			response, err := client.Do(&RequestParams{Method: tc.method, URL: server.URL, Password: tc.password})

			require.NoError(t, err)
			require.Equal(t, tc.status, response.Resp.StatusCode)
			require.Equal(t, tc.body, response.Body)
			require.Empty(t, output.String())
		})
	}
}

func TestDoReportsAPIError(t *testing.T) {
	cases := []struct {
		name             string
		method           string
		status           int
		body             string
		message          string
		hasServerMessage bool
	}{
		{
			name: "204 has no answer body", method: http.MethodDelete, status: http.StatusNoContent,
			message: "HTTP 204 No Content",
		},
		{
			name: "206 has a partial answer", method: http.MethodGet, status: http.StatusPartialContent,
			body: `{"message": "partial`, message: "HTTP 206 Partial Content: the response is not JSON, rerun with --debug to log its body",
		},
		{
			name: "404 with a message", method: http.MethodGet, status: http.StatusNotFound,
			body: `{"message": "resource not found"}`, message: "resource not found", hasServerMessage: true,
		},
		{
			name: "404 with request detail after the message", method: http.MethodGet, status: http.StatusNotFound,
			body:    `{"message":"resource not found. You have requested a missing resource"}`,
			message: "resource not found. ", hasServerMessage: true,
		},
		{
			name: "400 with validation errors", method: http.MethodGet, status: http.StatusBadRequest,
			body:             `{"message": "Input payload validation failed", "errors": [{"name":"'123foo' does not match '^[a-zA-Z][a-zA-Z0-9\\-]*$'"}]}`,
			message:          "Input payload validation failed: [map[name:'123foo' does not match '^[a-zA-Z][a-zA-Z0-9\\-]*$']]",
			hasServerMessage: true,
		},
		{
			name: "400 with no message", method: http.MethodGet, status: http.StatusBadRequest,
			body: `{"error": "random error"}`, message: "map[error:random error]",
		},
		{
			name: "403 with a JSON string", method: http.MethodGet, status: http.StatusForbidden,
			body: `"Denied"`, message: "Denied",
		},
		{
			name: "404 without a body", method: http.MethodGet, status: http.StatusNotFound,
			message: "HTTP 404 Not Found",
		},
		{
			name: "401 with a whitespace-only body", method: http.MethodGet, status: http.StatusUnauthorized,
			body: "\r\n", message: "HTTP 401 Unauthorized",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := newReplyServer(t, tc.status, tc.body)
			client := newTestClient(t)
			_, err := client.Do(&RequestParams{Method: tc.method, URL: server.URL})

			var apiError *APIError
			require.ErrorAs(t, err, &apiError)
			require.Equal(t, tc.status, apiError.StatusCode)
			require.Equal(t, tc.hasServerMessage, apiError.HasServerMessage)
			require.EqualError(t, err, tc.message)
		})
	}
}

func TestDoRejectsAnInvalidRequestURL(t *testing.T) {
	invalidURL := "  " + requestTestURL
	client := newTestClient(t)
	_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: invalidURL})

	expected := fmt.Sprintf("failed to create a GET request to %s : failed to create GET request to %s : parse %q: first path segment in URL cannot contain colon",
		invalidURL, invalidURL, invalidURL)
	require.EqualError(t, err, expected)
}

func TestHTTPStatus(t *testing.T) {
	require.Equal(t, "HTTP 429 Too Many Requests", HTTPStatus(http.StatusTooManyRequests))
	require.Equal(t, "HTTP 599", HTTPStatus(599))
}

func newReplyServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}
