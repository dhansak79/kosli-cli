package requests

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/stretchr/testify/require"
)

const (
	initialTestBackoff = time.Second
	maxTestBackoff     = 30 * time.Second
)

func TestJitteredBackoffStaysWithinTheDefaultBounds(t *testing.T) {
	for attempt := range 4 {
		wait := retryablehttp.DefaultBackoff(initialTestBackoff, maxTestBackoff, attempt, nil)
		assertJitterSamples(t, jitterSamples{attempt: attempt, base: wait, count: 1000})
	}
}

func TestJitteredBackoffSpreadsConcurrentRetries(t *testing.T) {
	seen := map[time.Duration]bool{}
	for range 100 {
		seen[jitteredBackoff(initialTestBackoff, maxTestBackoff, 2, nil)] = true
	}
	require.Greater(t, len(seen), 1)
}

func TestJitteredBackoffCapsTheDefaultDelay(t *testing.T) {
	for range 1000 {
		require.Equal(t, maxTestBackoff, jitteredBackoff(initialTestBackoff, maxTestBackoff, 10, nil))
	}
}

func TestJitteredBackoffUsesDefaultBoundsWhenRetryAfterDoesNotApply(t *testing.T) {
	cases := []struct {
		status     int
		retryAfter string
	}{
		{status: http.StatusConflict, retryAfter: "soon"},
		{status: http.StatusConflict, retryAfter: "0"},
		{status: http.StatusConflict, retryAfter: "-1"},
		{status: http.StatusTooManyRequests, retryAfter: "soon"},
		{status: http.StatusInternalServerError, retryAfter: "7"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d with Retry-After %s", tc.status, tc.retryAfter), func(t *testing.T) {
			resp := retryAfterResponse(tc.status, tc.retryAfter)
			wait := retryablehttp.DefaultBackoff(initialTestBackoff, maxTestBackoff, 1, nil)
			distinct := assertJitterSamples(t, jitterSamples{response: resp, attempt: 1, base: wait, count: 100})
			require.Greater(t, distinct, 1)
		})
	}
}

func TestJitteredBackoffKeepsTheDelayFor429(t *testing.T) {
	resp := retryAfterResponse(http.StatusTooManyRequests, "7")
	require.Equal(t, 7*time.Second, jitteredBackoff(initialTestBackoff, maxTestBackoff, 0, resp))
}

func TestJitteredBackoffSpreadsTheDelayFor409(t *testing.T) {
	resp := retryAfterResponse(http.StatusConflict, "7")
	distinct := assertJitterSamples(t, jitterSamples{response: resp, base: 7 * time.Second, count: 100})
	require.Greater(t, distinct, 1)
}

func TestJitteredBackoffBoundsRetryAfterFor409(t *testing.T) {
	cases := []struct {
		name       string
		retryAfter string
		base       time.Duration
	}{
		{name: "honours a wait above the default maximum", retryAfter: "45", base: 45 * time.Second},
		{name: "caps the requested wait before adding jitter", retryAfter: "86400", base: time.Minute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := retryAfterResponse(http.StatusConflict, tc.retryAfter)
			assertJitterSamples(t, jitterSamples{response: resp, base: tc.base, count: 100})
		})
	}
}

type jitterSamples struct {
	response *http.Response
	attempt  int
	base     time.Duration
	count    int
}

func assertJitterSamples(t *testing.T, samples jitterSamples) int {
	t.Helper()
	seen := map[time.Duration]bool{}
	for range samples.count {
		got := jitteredBackoff(initialTestBackoff, maxTestBackoff, samples.attempt, samples.response)
		require.GreaterOrEqual(t, got, samples.base)
		require.LessOrEqual(t, got, samples.base+samples.base/2)
		seen[got] = true
	}
	return len(seen)
}

func retryAfterResponse(status int, delay string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Retry-After": []string{delay}}}
}
