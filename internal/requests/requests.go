package requests

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"

	retryablehttp "github.com/hashicorp/go-retryablehttp"
	"github.com/kosli-dev/cli/internal/logger"
)

type Client struct {
	MaxAPIRetries int
	Debug         bool
	Logger        *logger.Logger
	HttpClient    *http.Client
	usageHost     *url.URL
	usageHeaders  map[string]string
	sourcedToken  string
	tokenSource   func(context.Context) (string, error)
	renewToken    func(ctx context.Context, rejected string) (string, error)
}

func NewKosliClient(httpProxyURL string, maxAPIRetries int, debug bool, logger *logger.Logger) (*Client, error) {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = maxAPIRetries
	retryClient.CheckRetry = customCheckRetry
	retryClient.ErrorHandler = giveUpErrorHandler
	retryClient.Backoff = jitteredBackoff
	if debug {
		retryClient.Logger = &CustomLogger{
			Logger: log.New(os.Stderr, "[debug]", log.Lmsgprefix),
		}
	} else {
		retryClient.Logger = nil // Silence the log for individual attempts.
	}

	transport := retryClient.HTTPClient.Transport.(*http.Transport)
	transport.DialContext = loopbackGuardDialer().DialContext
	if httpProxyURL != "" {
		proxyURL, err := url.Parse(httpProxyURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse proxy URL when creating a Kosli http client: %s", err)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	client := &Client{
		MaxAPIRetries: maxAPIRetries,
		Debug:         debug,
		Logger:        logger,
		HttpClient:    retryClient.StandardClient(),
	}
	retryClient.PrepareRetry = client.prepareRetry
	// Wrap below the retry client, since its inner HTTP client follows redirects.
	retryClient.HTTPClient.Transport = &loopbackOnlyTransport{
		next: &usageHeaderTransport{next: transport, client: client},
	}
	return client, nil
}

func (c *Client) Do(params *RequestParams) (*HTTPResponse, error) {
	sent, sourced, err := c.withSourcedToken(params)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(sent, sourced)
	rejected := c.renewableTokenError(sourced, err)
	if rejected == nil {
		return resp, err
	}
	return c.resendWithRenewedToken(sent, rejected.sentToken)
}

func (c *Client) do(params *RequestParams, sourced bool) (*HTTPResponse, error) {
	req, jsonFields, err := params.newHTTPRequest()
	if err != nil {
		return nil, fmt.Errorf("failed to create a %s request to %s : %v", params.Method, params.URL, err)
	}
	if sourced {
		req = req.WithContext(context.WithValue(req.Context(), sourcedTokenKey{}, true))
	}
	if params.DryRun {
		return nil, c.logDryRun(req, jsonFields)
	}

	c.logOutgoingPayload(req, jsonFields)
	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%v", err)
	}
	return c.readResponse(req, resp, params.Token)
}
