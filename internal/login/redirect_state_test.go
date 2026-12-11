package login

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/kosli-dev/cli/internal/login/logintest"
	"github.com/stretchr/testify/require"
)

// wrongStates are redirects sent by a page other than the Kosli server.
func wrongStates() map[string]url.Values {
	return map[string]url.Values{
		"another state":               {"code": {logintest.AuthorizationCode}, "state": {"another-login's-state"}},
		"an empty state":              {"code": {logintest.AuthorizationCode}, "state": {""}},
		"another state with an error": {"error": {"access_denied"}, "state": {"another-login's-state"}},
	}
}

func requireRefusedWithNoDetail(t *testing.T, browser browserReturn) {
	t.Helper()
	require.NoError(t, browser.err)
	require.Equal(t, http.StatusBadRequest, browser.page.Status)
	require.Equal(t, "Bad Request\n", browser.page.Body)
}

func TestReceiveRefusesARedirectWithAnotherStateAndGoesOnWaiting(t *testing.T) {
	for name, answer := range wrongStates() {
		t.Run(name, func(t *testing.T) {
			server := logintest.Redirecting()
			flow, redirect := listen(t, server)
			ended := receive(flow, redirect)

			requireRefusedWithNoDetail(t, <-returning(redirect, answer))
			require.Empty(t, server.TokenForms())
			require.Empty(t, ended, "the login ended")

			returned := returning(redirect, authorized())
			outcome := <-ended
			require.NoError(t, outcome.err)
			require.Equal(t, logintest.AccessToken, outcome.login.AccessToken)
			require.Equal(t, http.StatusOK, (<-returned).page.Status)
			require.Len(t, server.TokenForms(), 1)
			require.Equal(t, logintest.AuthorizationCode, server.TokenForms()[0].Get("code"))
		})
	}
}

func TestReceiveThatSawOnlyAnotherStateSaysSoWhenTheWaitEnds(t *testing.T) {
	for name, answer := range wrongStates() {
		t.Run(name, func(t *testing.T) {
			server := logintest.Redirecting()
			flow, redirect := listen(t, server)
			ended := receiveFor(flow, redirect, 300*time.Millisecond)

			requireRefusedWithNoDetail(t, <-returning(redirect, answer))
			outcome := <-ended

			require.ErrorIs(t, outcome.err, ErrStateMismatch)
			require.ErrorIs(t, outcome.err, ErrNoRedirect)
			require.EqualError(t, outcome.err,
				"the browser did not come back with a login in time, and a redirect with a 'state' that is not this login's was refused")
			require.Nil(t, outcome.login)
			require.Empty(t, server.TokenForms())
			requirePortClosed(t, redirect)
		})
	}
}

func TestReceiveThatTimesOutWithNoRedirectAtAllSaysNothingOfAState(t *testing.T) {
	flow, redirect := listen(t, logintest.Redirecting())

	_, err := flow.Receive(context.Background(), redirect, 50*time.Millisecond)

	require.ErrorIs(t, err, ErrNoRedirect)
	require.NotErrorIs(t, err, ErrStateMismatch)
}

func TestReceiveInterruptedAfterAnotherStateIsCancelled(t *testing.T) {
	flow, redirect := listen(t, logintest.Redirecting())
	ctx, interrupt := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() {
		_, err := flow.Receive(ctx, redirect, redirectWait)
		ended <- err
	}()

	requireRefusedWithNoDetail(t, <-returning(redirect, url.Values{"code": {"x"}, "state": {"another"}}))
	interrupt()

	require.ErrorIs(t, <-ended, ErrCancelled)
}

func TestReceiveCompletesAfterAFloodOfRedirectsWithAnotherState(t *testing.T) {
	server := logintest.Redirecting()
	flow, redirect := listen(t, server)
	ended := receive(flow, redirect)
	forged := url.Values{"code": {logintest.AuthorizationCode}, "state": {"another"}}

	sendConcurrentRedirects(redirect, forged, func(browser browserReturn) {
		if browser.err != nil || browser.page.Status != http.StatusBadRequest {
			t.Errorf("a redirect with another state was not refused: %+v", browser)
		}
	}).Wait()
	require.Empty(t, ended, "the login ended")
	require.Empty(t, server.TokenForms())

	// The real redirect arrives while more of them are still coming. Once it
	// is answered the port closes, so those that come later are not answered.
	flood := sendConcurrentRedirects(redirect, forged, func(browser browserReturn) {
		if browser.err == nil && browser.page.Status == http.StatusOK {
			t.Errorf("a redirect with another state was answered as a login")
		}
	})
	returned := returning(redirect, authorized())

	outcome := <-ended
	flood.Wait()
	require.NoError(t, outcome.err)
	require.Equal(t, logintest.AccessToken, outcome.login.AccessToken)
	require.Equal(t, http.StatusOK, (<-returned).page.Status)
	require.Len(t, server.TokenForms(), 1)
	require.Equal(t, logintest.AuthorizationCode, server.TokenForms()[0].Get("code"))
}

func sendConcurrentRedirects(redirect *Redirect, query url.Values, check func(browserReturn)) *sync.WaitGroup {
	group := new(sync.WaitGroup)
	for range 8 {
		group.Go(func() {
			for range 50 {
				check(<-returning(redirect, query))
			}
		})
	}
	return group
}
