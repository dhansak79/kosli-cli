package login

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"testing"

	"github.com/kosli-dev/cli/internal/login/logintest"
	"github.com/stretchr/testify/require"
)

func TestListenSendsTheBrowserToTheAuthorizePageInTheServersMetadata(t *testing.T) {
	_, redirect := listen(t, logintest.Redirecting())

	asked, err := url.Parse(redirect.AuthorizeURL)
	require.NoError(t, err)
	require.Equal(t, logintest.AuthorizePage, asked.Scheme+"://"+asked.Host+asked.Path)
	query := asked.Query()
	require.Equal(t, "code", query.Get("response_type"))
	require.Equal(t, "kosli-cli", query.Get("client_id"))
	require.Equal(t, "S256", query.Get("code_challenge_method"))
	require.Len(t, query.Get("code_challenge"), 43)
	require.GreaterOrEqual(t, len(query.Get("state")), 22)
	require.Regexp(t, `^http://127\.0\.0\.1:[1-9][0-9]*/callback$`, query.Get("redirect_uri"))
	require.Empty(t, query.Get("scope"))
}

func TestListenMakesANewStateAndChallengeEachTime(t *testing.T) {
	_, first := listen(t, logintest.Redirecting())
	_, second := listen(t, logintest.Redirecting())

	require.NotEqual(t, authorizeQuery(t, first).Get("state"), authorizeQuery(t, second).Get("state"))
	require.NotEqual(t, authorizeQuery(t, first).Get("code_challenge"), authorizeQuery(t, second).Get("code_challenge"))
}

func metadataWith(fields string) logintest.Answer {
	return logintest.JSON(http.StatusOK, `{"issuer":"`+logintest.Host+`",`+fields+`}`)
}

func TestListenOnAServerWithoutTheFlow(t *testing.T) {
	for name, metadata := range map[string]logintest.Answer{
		"no metadata":                       logintest.HTML(http.StatusNotFound),
		"sign-in page after a redirect":     logintest.HTML(http.StatusOK),
		"metadata with no authorize page":   metadataWith(`"token_endpoint":"` + logintest.Host + `/oauth/token","code_challenge_methods_supported":["S256"]`),
		"an authorize page with no PKCE":    metadataWith(`"authorization_endpoint":"` + logintest.AuthorizePage + `"`),
		"an authorize page with plain only": metadataWith(`"authorization_endpoint":"` + logintest.AuthorizePage + `","code_challenge_methods_supported":["plain"]`),
		"an authorize page that is a file":  metadataWith(`"authorization_endpoint":"file:///Applications/Calculator.app","code_challenge_methods_supported":["S256"]`),
		"an authorize page with no host":    metadataWith(`"authorization_endpoint":"/settings/authorize","code_challenge_methods_supported":["S256"]`),
		"an empty authorize page":           metadataWith(`"authorization_endpoint":"","code_challenge_methods_supported":["S256"]`),
		"metadata of another shape":         logintest.JSON(http.StatusOK, `["authorization_endpoint"]`),
	} {
		t.Run(name, func(t *testing.T) {
			server := &logintest.Server{Metadata: metadata}

			redirect, err := NewFlow(logintest.Host, server.Client()).Listen(context.Background())

			var notOffered *RedirectNotOfferedError
			require.ErrorAs(t, err, &notOffered)
			require.EqualError(t, err, "https://kosli.example does not offer a login by redirect from the browser")
			require.Nil(t, redirect)
		})
	}
}

func TestListenWhenTheMetadataCannotBeRead(t *testing.T) {
	for name, tc := range map[string]struct {
		metadata logintest.Answer
		want     string
	}{
		"the server cannot be reached": {
			metadata: logintest.Unreachable("connection refused"),
			want:     `could not reach https://kosli.example: Get "https://kosli.example/.well-known/oauth-authorization-server": connection refused`,
		},
		"the server answers with an error": {
			metadata: logintest.HTML(http.StatusServiceUnavailable),
			want:     "https://kosli.example refused the login: HTTP 503 Service Unavailable",
		},
	} {
		t.Run(name, func(t *testing.T) {
			server := &logintest.Server{Metadata: tc.metadata}

			_, err := NewFlow(logintest.Host, server.Client()).Listen(context.Background())

			require.EqualError(t, err, tc.want)
		})
	}
}

func TestListenInterruptedAsksNothing(t *testing.T) {
	server := logintest.Redirecting()
	ctx, interrupt := context.WithCancel(context.Background())
	interrupt()

	_, err := NewFlow(logintest.Host, server.Client()).Listen(ctx)

	require.ErrorIs(t, err, ErrCancelled)
}

func TestListenOnAServerReachedOverHTTPTakesAnAuthorizePageOverHTTP(t *testing.T) {
	server := &logintest.Server{Metadata: metadataWith(
		`"authorization_endpoint":"http://localhost:8001/settings/authorize","code_challenge_methods_supported":["S256"]`)}

	redirect, err := NewFlow("http://localhost:8001", server.Client()).Listen(context.Background())

	require.NoError(t, err)
	t.Cleanup(func() { _ = redirect.Close() })
	require.Regexp(t, `^http://localhost:8001/settings/authorize\?`, redirect.AuthorizeURL)
}

func TestListenThatCannotOpenAPortSaysSo(t *testing.T) {
	original := listenLocal
	defer func() { listenLocal = original }()
	listenLocal = func() (net.Listener, error) { return nil, errors.New("bind: operation not permitted") }

	_, err := NewFlow(logintest.Host, logintest.Redirecting().Client()).Listen(context.Background())

	var listenErr *ListenError
	require.ErrorAs(t, err, &listenErr)
	require.EqualError(t, err, "could not listen on a port of this computer for the browser to come back to: bind: operation not permitted")
}

func TestAFlowAsksForTheMetadataOnce(t *testing.T) {
	server := &logintest.Server{
		Metadata: logintest.JSON(http.StatusOK, `{"device_authorization_endpoint":"`+logintest.Host+`/oauth/device_authorization"}`),
		Device:   logintest.DeviceAuthorization,
	}
	flow := NewFlow(logintest.Host, server.Client())

	_, err := flow.Listen(context.Background())
	var notOffered *RedirectNotOfferedError
	require.ErrorAs(t, err, &notOffered)
	_, err = flow.Start(context.Background())

	require.NoError(t, err)
	require.Len(t, server.UserAgents(logintest.MetadataPath), 1)
}

func TestAFlowAsksAgainForMetadataItCouldNotReach(t *testing.T) {
	server := &logintest.Server{Metadata: logintest.Unreachable("connection refused"), Device: logintest.DeviceAuthorization}
	flow := NewFlow(logintest.Host, server.Client())

	_, err := flow.Listen(context.Background())
	require.Error(t, err)
	server.Metadata = logintest.Metadata
	_, err = flow.Start(context.Background())

	require.NoError(t, err)
}

func TestListenNeverSendsTheBrowserToAnotherHost(t *testing.T) {
	for name, tc := range map[string]struct {
		metadata, elsewhere string
	}{
		"another host": {
			metadata:  `"authorization_endpoint":"https://other.example/settings/authorize","code_challenge_methods_supported":["S256"]`,
			elsewhere: "https://other.example",
		},
		"plain http": {
			metadata:  `"authorization_endpoint":"http://kosli.example/settings/authorize","code_challenge_methods_supported":["S256"]`,
			elsewhere: "http://kosli.example",
		},
		"another port": {
			metadata:  `"authorization_endpoint":"https://kosli.example:8443/settings/authorize","code_challenge_methods_supported":["S256"]`,
			elsewhere: "https://kosli.example:8443",
		},
		"a user's host": {
			metadata:  `"authorization_endpoint":"https://kosli.example@other.example/settings/authorize","code_challenge_methods_supported":["S256"]`,
			elsewhere: "https://other.example",
		},
		"another host that takes no S256 challenge": {
			metadata:  `"authorization_endpoint":"https://other.example/settings/authorize"`,
			elsewhere: "https://other.example",
		},
	} {
		t.Run(name, func(t *testing.T) {
			server := &logintest.Server{Metadata: metadataWith(tc.metadata)}

			redirect, err := NewFlow(logintest.Host, server.Client()).Listen(context.Background())

			var notOffered *NotOfferedError
			require.ErrorAs(t, err, &notOffered)
			require.EqualError(t, err,
				"https://kosli.example does not offer 'kosli login' itself: its metadata sends a login to "+tc.elsewhere+", which is another address")
			var fallBack *RedirectNotOfferedError
			require.False(t, errors.As(err, &fallBack), "a caller would log in with a one-time code")
			require.Nil(t, redirect)
		})
	}
}

func TestListenTakesAnAuthorizePageOnTheHostWrittenAnotherWay(t *testing.T) {
	server := &logintest.Server{Metadata: metadataWith(
		`"authorization_endpoint":"HTTPS://KOSLI.example:443/settings/authorize","code_challenge_methods_supported":["S256"]`)}

	redirect, err := NewFlow(logintest.Host, server.Client()).Listen(context.Background())

	require.NoError(t, err)
	t.Cleanup(func() { _ = redirect.Close() })
}
