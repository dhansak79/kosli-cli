package login

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/kosli-dev/cli/internal/login/logintest"
	"github.com/stretchr/testify/require"
)

func TestReceiveReportsALoginDeniedInTheBrowser(t *testing.T) {
	server := logintest.Redirecting()
	flow, redirect := listen(t, server)
	returned := returning(redirect, url.Values{"error": {"access_denied"}, "error_description": {"The login was cancelled"}})

	login, err := flow.Receive(context.Background(), redirect, redirectWait)

	require.ErrorIs(t, err, ErrDenied)
	require.Nil(t, login)
	require.Empty(t, server.TokenForms())
	browser := <-returned
	require.NoError(t, browser.err)
	require.Equal(t, http.StatusOK, browser.page.Status)
	require.Contains(t, browser.page.Body, "The login did not complete")
	require.NotContains(t, browser.page.Body, "The login was cancelled")
}

func TestReceiveReportsWhyTheServerRefusedTheRequest(t *testing.T) {
	for name, tc := range map[string]struct {
		answer url.Values
		want   string
	}{
		"an error and why": {
			answer: url.Values{"error": {"invalid_request"}, "error_description": {"The 'code_challenge_method' must be S256"}},
			want:   "https://kosli.example refused the login: invalid_request (The 'code_challenge_method' must be S256)",
		},
		"an error alone": {
			answer: url.Values{"error": {"server_error"}},
			want:   "https://kosli.example refused the login: server_error",
		},
		"an error that comes with a code is still an error": {
			answer: url.Values{"error": {"server_error"}, "code": {logintest.AuthorizationCode}},
			want:   "https://kosli.example refused the login: server_error",
		},
		"a description that would write to the terminal": {
			answer: url.Values{"error": {"invalid_request"}, "error_description": {"\x1b]8;;http://evil.example\x07click"}},
			want:   "https://kosli.example refused the login: invalid_request",
		},
		"an error that is not an error code": {
			answer: url.Values{"error": {"\x1b[2Jlogged in"}, "error_description": {"all is well"}},
			want:   "https://kosli.example refused the login: it gave an answer that is not a login",
		},
		"an empty code": {
			answer: url.Values{"code": {""}},
			want:   "https://kosli.example refused the login: it gave an answer that is not a login",
		},
	} {
		t.Run(name, func(t *testing.T) {
			server := logintest.Redirecting()
			flow, redirect := listen(t, server)
			returned := returning(redirect, tc.answer)

			_, err := flow.Receive(context.Background(), redirect, redirectWait)

			var refused *RefusedError
			require.ErrorAs(t, err, &refused)
			require.EqualError(t, err, tc.want)
			require.Empty(t, server.TokenForms())
			browser := <-returned
			require.NoError(t, browser.err)
			require.Contains(t, browser.page.Body, "The login did not complete")
			require.NotContains(t, browser.page.Body, "evil.example")
		})
	}
}

func TestReceiveReportsASwapThatDidNotGiveALogin(t *testing.T) {
	for name, tc := range map[string]struct {
		token logintest.Answer
		want  string
	}{
		"the code is refused": {
			token: logintest.JSON(http.StatusBadRequest, `{"error":"invalid_grant","error_description":"The authorization code was refused"}`),
			want:  "https://kosli.example refused the login: invalid_grant (The authorization code was refused)",
		},
		"an answer that is a web page": {
			token: logintest.HTML(http.StatusOK),
			want:  "https://kosli.example refused the login: it gave an answer that is not a login",
		},
		"no answer": {
			token: logintest.Unreachable("connection reset by peer"),
			want:  `could not reach https://kosli.example: Post "https://kosli.example/oauth/token": connection reset by peer`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			server := logintest.Redirecting()
			server.Tokens = []logintest.Answer{tc.token}
			flow, redirect := listen(t, server)
			returned := returning(redirect, authorized())

			login, err := flow.Receive(context.Background(), redirect, redirectWait)

			require.EqualError(t, err, tc.want)
			require.Nil(t, login)
			require.NotContains(t, err.Error(), logintest.AuthorizationCode)
			browser := <-returned
			require.NoError(t, browser.err)
			require.Contains(t, browser.page.Body, "The login did not complete")
			require.NotContains(t, browser.page.Body, "You are logged in")
		})
	}
}
