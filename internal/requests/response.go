package requests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// HTTPResponse is a wrapper of http.Response with ready-extracted string body
type HTTPResponse struct {
	Body string
	Resp *http.Response
}

// APIError is returned by Do for a non-2xx HTTP response. It carries the HTTP
// status code so callers can distinguish, for example, a 404 from an auth or
// server failure. Its Error() preserves the cleaned server error message, so
// callers that only print the error keep the same behaviour as before.
type APIError struct {
	StatusCode int
	Message    string
	// HasServerMessage records whether the body carried a message the API
	// wrote. False means Message was salvaged from something else, such as a
	// body that was not JSON at all, so it is a rendering rather than a
	// sentence anyone wrote. Only knowable where the body is decoded.
	HasServerMessage bool
	// sentToken belongs to the attempt that got this answer. A retry may have
	// used a newer token than the request started with.
	sentToken string
}

func (e *APIError) Error() string {
	return e.Message
}

func (c *Client) readResponse(req *http.Request, resp *http.Response, token string) (*HTTPResponse, error) {
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.Logger.Warn("failed to close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response from %s request to %s : %v", req.Method, req.URL, err)
	}

	c.Logger.Debug("request made to %s and got status %d", req.URL, resp.StatusCode)
	if isSuccess(resp.StatusCode) {
		return &HTTPResponse{Body: string(body), Resp: resp}, nil
	}
	apiErr := c.responseError(req, resp, body)
	apiErr.sentToken = bearerSent(resp, token)
	return nil, apiErr
}

func (c *Client) responseError(req *http.Request, resp *http.Response, body []byte) *APIError {
	apiError := &APIError{StatusCode: resp.StatusCode}
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		c.Logger.Debug("response body from %s (status %d):\n%s", req.URL, resp.StatusCode, string(body))
		apiError.Message = nonJSONErrorMessage(resp.StatusCode, body, c.Debug)
		return apiError
	}

	switch decoded := decoded.(type) {
	case string:
		apiError.Message = decoded
	case map[string]any:
		apiError.Message, apiError.HasServerMessage = jsonAPIErrorMessage(decoded)
	}
	return apiError
}

func jsonAPIErrorMessage(body map[string]any) (string, bool) {
	// Only text counts as a server message. A message field can also be
	// null, a number or an object, which the error output still represents.
	text, ok := body["message"].(string)
	if !ok {
		return fmt.Sprintf("%s", body), false
	}

	message, _, _ := strings.Cut(text, "You have requested")
	if details, ok := body["errors"]; ok {
		return fmt.Sprintf("%s: %v", message, details), true
	}
	return message, true
}

// isSuccess accepts only statuses whose body is the whole answer, as every caller
// reads it: a 204 has no body, and a 206 or 207 only part of one.
func isSuccess(status int) bool {
	switch status {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted:
		return true
	}
	return false
}

// nonJSONErrorMessage reports an error response whose body is not JSON, such as
// a proxy's HTML page, by its status: the decoder's complaint about the body
// tells the user nothing.
func nonJSONErrorMessage(status int, body []byte, debug bool) string {
	switch {
	case len(bytes.TrimSpace(body)) == 0:
		return HTTPStatus(status)
	case debug:
		return HTTPStatus(status) + ": the response is not JSON, its body is logged above"
	default:
		return HTTPStatus(status) + ": the response is not JSON, rerun with --debug to log its body"
	}
}

// HTTPStatus renders a code as "HTTP 409 Conflict", or "HTTP 599" for a code
// with no standard text.
func HTTPStatus(code int) string {
	return strings.TrimSpace(fmt.Sprintf("HTTP %d %s", code, http.StatusText(code)))
}
