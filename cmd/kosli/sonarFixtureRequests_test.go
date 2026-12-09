package main

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type sonarFixtureClient struct {
	httpClient http.Client
	token      string
}

// open returns the response body for the caller to close.
func (c *sonarFixtureClient) open(t *testing.T, url string) io.ReadCloser {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoErrorf(t, err, "create fixture request for %s", url)
	req.Header.Set("Authorization", "Bearer "+c.token)

	response, err := c.httpClient.Do(req)
	require.NoErrorf(t, err, "fetch fixture from %s", url)
	if response.StatusCode != http.StatusOK {
		_ = response.Body.Close()
		t.Fatalf("fixture request to %s returned status %d", url, response.StatusCode)
	}
	return response.Body
}

func (c *sonarFixtureClient) getJSON(t *testing.T, url string, value any) {
	t.Helper()
	body := c.open(t, url)
	defer func() { _ = body.Close() }()
	require.NoErrorf(t, json.NewDecoder(body).Decode(value), "decode fixture response from %s", url)
}
