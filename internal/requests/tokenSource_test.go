package requests

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

// countingSource gives each token of tokens in turn, and counts its calls.
func countingSource(calls *int, tokens ...string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) {
		token := tokens[min(*calls, len(tokens)-1)]
		*calls++
		return token, nil
	}
}

func recordTokenSourceCalls(client *Client, tokens ...string) *int {
	calls := new(int)
	client.UseTokenSource("first-token", countingSource(calls, tokens...))
	return calls
}

func requireAuthorizationHeaders(t *testing.T, seen []http.Header, expected ...string) {
	t.Helper()
	authorizations := make([]string, len(seen))
	for i, headers := range seen {
		authorizations[i] = headers.Get("Authorization")
	}
	require.Equal(t, expected, authorizations)
}

func TestARequestWithTheSourcedTokenCarriesWhatTheSourceGivesWhenItIsSent(t *testing.T) {
	kosli, seen := recordingServer(t)
	client := newTestClient(t)
	recordTokenSourceCalls(client, "first-token", "refreshed-token")

	for range 2 {
		_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: kosli.URL, Token: "first-token"})
		require.NoError(t, err)
	}

	requireAuthorizationHeaders(t, *seen, "Bearer first-token", "Bearer refreshed-token")
}

func TestARequestWithAnotherTokenIsSentWithItAndTheSourceIsNotAsked(t *testing.T) {
	kosli, seen := recordingServer(t)
	client := newTestClient(t)
	calls := recordTokenSourceCalls(client, "refreshed-token")

	_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: kosli.URL, Token: "given-token"})
	require.NoError(t, err)
	_, err = client.Do(&RequestParams{Method: http.MethodGet, URL: kosli.URL})
	require.NoError(t, err)

	requireAuthorizationHeaders(t, *seen, "Bearer given-token", "")
	require.Zero(t, *calls)
}

func TestARequestWhoseSourceFailsIsNotSent(t *testing.T) {
	kosli, seen := recordingServer(t)
	client := newTestClient(t)
	client.UseTokenSource("first-token", func(context.Context) (string, error) {
		return "", errors.New("the login has ended")
	})

	_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: kosli.URL, Token: "first-token"})
	require.EqualError(t, err, "the login has ended")
	require.Empty(t, *seen)
}

func TestADryRunDoesNotAskTheSource(t *testing.T) {
	client := newTestClient(t)
	calls := recordTokenSourceCalls(client, "refreshed-token")

	_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: "https://kosli.example", Token: "first-token", DryRun: true})
	require.NoError(t, err)
	require.Zero(t, *calls)
}

// failingOnceServer answers the first request with 503, so the client retries,
// and every later one with 200. It records the headers of each.
func failingOnceServer(t *testing.T) (*httptest.Server, *[]http.Header) {
	t.Helper()
	var seen []http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Clone())
		if len(seen) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func newRetryingTestClient(t *testing.T) *Client {
	t.Helper()
	client, err := NewKosliClient("", 1, false, logger.NewStandardLogger())
	require.NoError(t, err)
	return client
}

// A retry can outlast a sourced token, so the next attempt checks the source.
func TestARetryUsesTheAppropriateToken(t *testing.T) {
	cases := []struct {
		name           string
		token          string
		authorizations []string
		sourceCalls    int
	}{
		{
			name:           "refresh a sourced token",
			token:          "first-token",
			authorizations: []string{"Bearer first-token", "Bearer refreshed-token"},
			sourceCalls:    2,
		},
		{
			name:           "reuse an explicit token",
			token:          "given-token",
			authorizations: []string{"Bearer given-token", "Bearer given-token"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kosli, seen := failingOnceServer(t)
			client := newRetryingTestClient(t)
			calls := recordTokenSourceCalls(client, "first-token", "refreshed-token")

			_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: kosli.URL, Token: tc.token})

			require.NoError(t, err)
			requireAuthorizationHeaders(t, *seen, tc.authorizations...)
			require.Equal(t, tc.sourceCalls, *calls)
		})
	}
}

func TestARetryWhoseSourceFailsIsNotSent(t *testing.T) {
	kosli, seen := failingOnceServer(t)
	client := newRetryingTestClient(t)
	calls := 0
	client.UseTokenSource("first-token", func(context.Context) (string, error) {
		calls++
		if calls > 1 {
			return "", errors.New("your Kosli login has expired")
		}
		return "first-token", nil
	})

	_, err := client.Do(&RequestParams{Method: http.MethodGet, URL: kosli.URL, Token: "first-token"})
	require.ErrorContains(t, err, "your Kosli login has expired")
	require.Len(t, *seen, 1)
}
