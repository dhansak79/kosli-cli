package requests

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	retryablehttp "github.com/hashicorp/go-retryablehttp"
)

type contextKey string

const disableConflictRetryKey contextKey = "disableConflictRetry"

// GaveUpError reports that retries ran out. Status is the last answer's HTTP
// status, or zero when no answer came back, so a caller can tell a server that
// kept refusing from one it could not reach.
type GaveUpError struct {
	Attempts int
	Status   int
	Err      error
}

func (e *GaveUpError) Error() string {
	msg := fmt.Sprintf("giving up after %d attempt(s)", e.Attempts)
	if e.Status != 0 {
		msg += ": " + HTTPStatus(e.Status)
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *GaveUpError) Unwrap() error { return e.Err }

// giveUpErrorHandler keeps the last response's status, which retryablehttp's
// default handler drops. The *url.Error that http.Client wraps it in names the
// method and URL.
func giveUpErrorHandler(resp *http.Response, err error, numTries int) (*http.Response, error) {
	gaveUp := &GaveUpError{Attempts: numTries, Err: err}
	if resp != nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		gaveUp.Status = resp.StatusCode
	}
	return nil, gaveUp
}

// jitteredBackoff stretches each wait by a random 0-50%, so clients that failed
// together do not retry in lockstep, without shortening the time before giving up.
// A wait that differs from the plain exponential one came from Retry-After and
// is kept as is.
func jitteredBackoff(minWait, maxWait time.Duration, attempt int, resp *http.Response) time.Duration {
	if wait, ok := conflictRetryAfter(resp); ok {
		wait = min(wait, maxConflictRetryAfter)
		return wait + rand.N(wait/2+1)
	}
	exponential := retryablehttp.DefaultBackoff(minWait, maxWait, attempt, nil)
	if wait := retryablehttp.DefaultBackoff(minWait, maxWait, attempt, resp); wait != exponential {
		return wait
	}
	return min(exponential+rand.N(exponential/2+1), maxWait)
}

// maxConflictRetryAfter bounds the Retry-After of a 409, so a huge value from a
// proxy cannot stall a job, while any wait a server could reasonably ask for is
// honoured.
const maxConflictRetryAfter = time.Minute

// conflictRetryAfter reads the Retry-After the Kosli server sends, in whole
// seconds, with a 409 for a trail it could not lock. retryablehttp reads the
// header only on a 429 or 503. Zero is refused too, since retrying at once is
// what a contended lock can least use.
func conflictRetryAfter(resp *http.Response) (time.Duration, bool) {
	if resp == nil || resp.StatusCode != http.StatusConflict {
		return 0, false
	}
	seconds, err := strconv.Atoi(resp.Header.Get("Retry-After"))
	if err != nil || seconds <= 0 {
		return 0, false
	}
	return time.Duration(seconds) * time.Second, true
}

func customCheckRetry(ctx context.Context, resp *http.Response, err error) (bool, error) {
	// Get the default retry policy for errors and certain status codes.
	// It will retry on 5xx, 429 (rate limit) and we add 409 (lock conflict) via a custom check.
	if isNonLoopbackDialError(err) {
		return false, err
	}
	shouldRetry, retryErr := retryablehttp.DefaultRetryPolicy(ctx, resp, err)
	if retryErr != nil {
		return false, retryErr
	}
	if shouldRetry {
		return true, nil
	}
	// The server gives 409 if we have a lock conflict, so retry — unless the
	// request opted out (some endpoints use 409 for a permanent client error).
	if resp != nil && resp.StatusCode == 409 {
		if disable, ok := ctx.Value(disableConflictRetryKey).(bool); ok && disable {
			return false, nil
		}
		return true, nil
	}
	return false, nil
}
