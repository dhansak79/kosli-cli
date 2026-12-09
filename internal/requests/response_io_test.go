package requests

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

type testRoundTripper func(*http.Request) (*http.Response, error)

func (roundTrip testRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return roundTrip(r)
}

type responseIOOperation struct {
	name   string
	method string
	send   func(*Client, string) error
}

var responseIOOperations = []responseIOOperation{
	{
		name:   "API request",
		method: http.MethodGet,
		send: func(client *Client, endpoint string) error {
			_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: endpoint})
			return err
		},
	},
	{
		name:   "upload",
		method: http.MethodPut,
		send: func(client *Client, endpoint string) error {
			return client.Upload(reportUpload(endpoint))
		},
	},
}

func TestClientReportsResponseBodyReadErrors(t *testing.T) {
	for _, operation := range responseIOOperations {
		t.Run(operation.name, func(t *testing.T) {
			body := &trackedResponseBody{Reader: iotest.ErrReader(errors.New("response read failed"))}
			client := clientWithResponseBody(body, logger.NewStandardLogger())

			err := operation.send(client, requestTestURL)

			require.ErrorContains(t, err, "failed to read response from "+operation.method+" request to "+requestTestURL)
			require.ErrorContains(t, err, "response read failed")
			require.True(t, body.closed)
		})
	}
}

func TestClientWarnsWhenClosingAResponseBodyFails(t *testing.T) {
	for _, operation := range responseIOOperations {
		t.Run(operation.name, func(t *testing.T) {
			var output bytes.Buffer
			body := &trackedResponseBody{Reader: strings.NewReader(`{}`), closeErr: errors.New("response close failed")}
			client := clientWithResponseBody(body, logger.NewLogger(&output, &output, false))

			require.NoError(t, operation.send(client, requestTestURL))
			require.Contains(t, output.String(), "failed to close response body: response close failed")
		})
	}
}

func clientWithResponseBody(body io.ReadCloser, log *logger.Logger) *Client {
	return &Client{
		Logger: log,
		HttpClient: &http.Client{Transport: testRoundTripper(func(r *http.Request) (*http.Response, error) {
			if r.Body != nil {
				_ = r.Body.Close()
			}
			return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
		})},
	}
}

type trackedResponseBody struct {
	io.Reader
	closed   bool
	closeErr error
}

func (body *trackedResponseBody) Close() error {
	body.closed = true
	return body.closeErr
}
