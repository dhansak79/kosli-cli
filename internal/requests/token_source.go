package requests

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"strings"
)

// UseTokenSource gets a fresh access token as each request using the supplied
// token is sent, so long-running commands can keep using the stored login.
func (c *Client) UseTokenSource(token string, source func(context.Context) (string, error)) {
	c.sourcedToken, c.tokenSource = token, source
}

// RenewSourcedToken retries a request once when its sourced token is rejected.
// The renewal function receives the token that was rejected. On success it
// updates the source so later attempts can pick up the replacement token.
func (c *Client) RenewSourcedToken(renew func(ctx context.Context, rejected string) (string, error)) {
	c.renewToken = renew
}

func (c *Client) withSourcedToken(params *RequestParams) (*RequestParams, bool, error) {
	switch {
	case c.tokenSource == nil, params.DryRun, params.Token == "", params.Token != c.sourcedToken:
		return params, false, nil
	}
	token, err := c.tokenSource(context.Background())
	if err != nil {
		return nil, false, err
	}
	sourced := *params
	sourced.Token = token
	return &sourced, true, nil
}

// sourcedTokenKey marks a request that carries a token from the source.
type sourcedTokenKey struct{}

// prepareRetry checks the source again because the wait before a retry can
// outlast the access token sent in the previous attempt.
func (c *Client) prepareRetry(req *http.Request) error {
	sourced, _ := req.Context().Value(sourcedTokenKey{}).(bool)
	if !sourced || c.tokenSource == nil {
		return nil
	}
	token, err := c.tokenSource(req.Context())
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return nil
}

func (c *Client) renewableTokenError(sourced bool, err error) *APIError {
	if !sourced || c.renewToken == nil {
		return nil
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return nil
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		return nil
	}
	return apiErr
}

func (c *Client) resendWithRenewedToken(params *RequestParams, rejected string) (*HTTPResponse, error) {
	token, err := c.renewToken(context.Background(), rejected)
	if err != nil {
		return nil, err
	}
	renewed := *params
	renewed.Token = token
	// The existing headers hold the rejected token and belong to the caller.
	renewed.AdditionalHeaders = maps.Clone(params.AdditionalHeaders)
	return c.do(&renewed, true)
}

// bearerSent returns the token attached to the attempt the server answered.
func bearerSent(resp *http.Response, fallback string) string {
	if resp.Request == nil {
		return fallback
	}
	if token, ok := strings.CutPrefix(resp.Request.Header.Get("Authorization"), "Bearer "); ok {
		return token
	}
	return fallback
}
