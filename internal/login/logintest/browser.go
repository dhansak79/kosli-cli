package logintest

import (
	"io"
	"net/http"
	"net/url"
	"time"
)

// Shown is the page a browser was shown.
type Shown struct {
	Status int
	Body   string
}

// Return does what a browser does once the person has decided at the
// authorize page it was opened at: it follows the server's redirect to the
// redirect address in authorizeURL, with answer as the query. The state of
// authorizeURL is added unless answer has a state of its own.
func Return(authorizeURL string, answer url.Values) (*Shown, error) {
	asked, err := url.Parse(authorizeURL)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	for name, values := range answer {
		query[name] = values
	}
	if !query.Has("state") {
		query.Set("state", asked.Query().Get("state"))
	}
	return Get(asked.Query().Get("redirect_uri") + "?" + query.Encode())
}

// Get is a browser asking for address.
func Get(address string) (*Shown, error) {
	// A transport of its own, so that no proxy named in the environment is
	// asked for a port of this computer.
	browser := &http.Client{Transport: &http.Transport{}, Timeout: 10 * time.Second}
	defer browser.CloseIdleConnections()
	response, err := browser.Get(address)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return &Shown{Status: response.StatusCode, Body: string(body)}, nil
}
