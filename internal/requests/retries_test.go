package requests

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestRetryPolicyHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	retry, err := customCheckRetry(ctx, &http.Response{StatusCode: http.StatusConflict}, nil)

	require.ErrorIs(t, err, context.Canceled)
	require.False(t, retry)
}

func TestDoRetriesConflictAndServerError(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		message string
	}{
		{name: "409 lock conflict", status: http.StatusConflict, body: "resource temporarily locked", message: "HTTP 409 Conflict"},
		{name: "500 server failure", status: http.StatusInternalServerError, body: "server broken", message: "HTTP 500 Internal Server Error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, attempts := newRetryReplyServer(t, tc.status, tc.body)
			client, err := NewKosliClient("", 1, false, logger.NewStandardLogger())
			require.NoError(t, err)
			_, err = client.Do(&RequestParams{Method: http.MethodGet, URL: server.URL})

			require.EqualError(t, err, fmt.Sprintf("Get %q: giving up after 2 attempt(s): %s", server.URL, tc.message))
			require.EqualValues(t, 2, attempts.Load())
		})
	}
}

func TestDoCanDisableConflictRetry(t *testing.T) {
	server, attempts := newRetryReplyServer(t, http.StatusConflict, `{"message":"already exists"}`)
	client, err := NewKosliClient("", 1, false, logger.NewStandardLogger())
	require.NoError(t, err)

	_, err = client.Do(&RequestParams{Method: http.MethodGet, URL: server.URL, DisableConflictRetry: true})

	require.EqualError(t, err, "already exists")
	require.EqualValues(t, 1, attempts.Load())
}

func newRetryReplyServer(t *testing.T, status int, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server, &attempts
}

func TestDoKeepsTheTransportErrorWhenRetriesRunOut(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	url := "http://" + listener.Addr().String() + "/closed/"
	require.NoError(t, listener.Close())

	client, err := NewKosliClient("", 1, false, logger.NewStandardLogger())
	require.NoError(t, err)
	_, err = client.Do(&RequestParams{Method: http.MethodGet, URL: url})

	require.Error(t, err)
	require.Contains(t, err.Error(), "giving up after 2 attempt(s): ")
	require.Contains(t, err.Error(), "connection refused")
	require.NotContains(t, err.Error(), "HTTP ")
}

// The retained status lets callers distinguish an HTTP error from a transport error.
func TestGivingUpKeepsTheLastStatusForCallers(t *testing.T) {
	_, answered := giveUpErrorHandler(&http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil, 3)
	transportErr := errors.New("connection refused")
	_, unanswered := giveUpErrorHandler(nil, transportErr, 3)

	var gaveUp *GaveUpError
	require.ErrorAs(t, answered, &gaveUp)
	require.Equal(t, http.StatusServiceUnavailable, gaveUp.Status)
	require.EqualError(t, answered, "giving up after 3 attempt(s): HTTP 503 Service Unavailable")
	require.ErrorAs(t, unanswered, &gaveUp)
	require.Zero(t, gaveUp.Status)
	require.EqualError(t, unanswered, "giving up after 3 attempt(s): connection refused")
	require.ErrorIs(t, unanswered, transportErr)
}
