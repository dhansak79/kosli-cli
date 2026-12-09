package requests

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUploadRetriesWithTheSameBytesAndHeaders(t *testing.T) {
	const content = "report fixture\n"
	headers := map[string]string{
		"Content-Type":       "application/octet-stream",
		"X-Amz-Meta-Fixture": "report",
	}
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := attempts.Add(1)
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, http.MethodPut, r.Method)
		assert.EqualValues(t, len(content), r.ContentLength)
		assert.Equal(t, content, string(body))
		for name, value := range headers {
			assert.Equal(t, value, r.Header.Get(name))
		}
		assert.Empty(t, r.Header.Get("Authorization"))
		if attempt == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	var output bytes.Buffer
	client, err := NewKosliClient("", 1, false, logger.NewLogger(&output, &output, true))
	require.NoError(t, err)

	err = client.Upload(&UploadParams{
		Method:  http.MethodPut,
		URL:     server.URL + "/report?X-Amz-Security-Token=fixture-token",
		Headers: headers,
		Body:    strings.NewReader(content),
		Size:    int64(len(content)),
	})

	require.NoError(t, err)
	require.EqualValues(t, 2, attempts.Load())
	require.Contains(t, output.String(), "X-Amz-Security-Token=<redacted>")
	require.NotContains(t, output.String(), "fixture-token")
}

func TestUploadReportsStorageErrors(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		message string
	}{
		{
			name:    "an XML error has a code and message",
			body:    `<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>`,
			message: "upload refused with HTTP 403 Forbidden: AccessDenied: Access Denied",
		},
		{
			name:    "a non-XML error reports the status",
			body:    "proxy refused the request",
			message: "upload refused with HTTP 403 Forbidden",
		},
		{
			name:    "an XML error without a code reports the status",
			body:    `<Error><Message>Access Denied</Message></Error>`,
			message: "upload refused with HTTP 403 Forbidden",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := newReplyServer(t, http.StatusForbidden, tc.body)
			client := newTestClient(t)

			err := client.Upload(reportUpload(server.URL))

			var apiError *APIError
			require.ErrorAs(t, err, &apiError)
			require.Equal(t, http.StatusForbidden, apiError.StatusCode)
			require.EqualError(t, err, tc.message)
		})
	}
}

func TestUploadRejectsAnInvalidURL(t *testing.T) {
	client := newTestClient(t)

	err := client.Upload(reportUpload(" " + requestTestURL))

	require.ErrorContains(t, err, "failed to create PUT request")
}

func TestUploadRedactsTheSessionTokenFromTransportErrors(t *testing.T) {
	client := &Client{HttpClient: &http.Client{Transport: testRoundTripper(func(r *http.Request) (*http.Response, error) {
		_ = r.Body.Close()
		return nil, errors.New("storage connection failed")
	})}}

	err := client.Upload(reportUpload(requestTestURL + "?X-Amz-Security-Token=fixture-token"))

	require.ErrorContains(t, err, "storage connection failed")
	require.ErrorContains(t, err, "X-Amz-Security-Token=<redacted>")
	require.NotContains(t, err.Error(), "fixture-token")
}

func reportUpload(endpoint string) *UploadParams {
	const content = "report fixture\n"
	return &UploadParams{
		Method: http.MethodPut,
		URL:    endpoint,
		Body:   strings.NewReader(content),
		Size:   int64(len(content)),
	}
}
