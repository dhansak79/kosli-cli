package github

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// debugTransport is an http.RoundTripper that logs each request and
// response to its writer. Used when --debug is enabled to make GitHub
// auth/permission failures debuggable.
type debugTransport struct {
	base http.RoundTripper
	out  io.Writer
	// proxyFunc resolves the proxy URL for a request. Override in tests;
	// nil means use http.ProxyFromEnvironment, whose cache makes it
	// effectively impossible to set via t.Setenv after process start.
	proxyFunc func(*http.Request) (*url.URL, error)
}

// logf writes debug output and intentionally ignores write errors —
// failures writing to stderr are not actionable from a debug transport.
func (d *debugTransport) logf(format string, args ...any) {
	_, _ = fmt.Fprintf(d.out, format, args...)
}

func (d *debugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	d.logf("[debug-github] --> %s %s\n", req.Method, req.URL)
	d.logProxy(req)
	d.logHeaders(req.Header)
	d.logRequestBody(req)

	resp, err := d.base.RoundTrip(req)
	if err != nil {
		d.logf("[debug-github] <-- transport error: %v\n", err)
	}
	if resp != nil {
		d.logResponse(resp, req)
	}
	return resp, err
}

func (d *debugTransport) logProxy(req *http.Request) {
	proxyFunc := d.proxyFunc
	if proxyFunc == nil {
		proxyFunc = http.ProxyFromEnvironment
	}
	if proxyURL, proxyErr := proxyFunc(req); proxyErr != nil {
		d.logf("[debug-github]     <proxy lookup error: %v>\n", proxyErr)
	} else if proxyURL != nil {
		d.logf("[debug-github]     <via proxy %s>\n", proxyURL.Redacted())
	}
}

func (d *debugTransport) logHeaders(headers http.Header) {
	for name, values := range headers {
		for _, value := range values {
			d.logf("[debug-github]     %s: %s\n", name, redactSensitiveHeader(name, value))
		}
	}
}

func (d *debugTransport) logRequestBody(req *http.Request) {
	if req.Body == nil {
		return
	}
	body, err := readDebugBody(req.Body)
	if err != nil {
		d.logf("[debug-github]     <failed to read request body: %v>\n", err)
		return
	}
	d.logBody(body)
	req.Body = io.NopCloser(bytes.NewReader(body))
}

func (d *debugTransport) logResponse(resp *http.Response, req *http.Request) {
	d.logf("[debug-github] <-- %d %s (%s %s)\n", resp.StatusCode, resp.Status, req.Method, req.URL)
	d.logHeaders(resp.Header)
	if resp.Body == nil {
		return
	}
	body, err := readDebugBody(resp.Body)
	if err != nil {
		d.logf("[debug-github]     <failed to read response body: %v>\n", err)
		body = nil
	}
	d.logBody(body)
	resp.Body = io.NopCloser(bytes.NewReader(body))
}

func readDebugBody(body io.ReadCloser) ([]byte, error) {
	data, err := io.ReadAll(body)
	_ = body.Close()
	return data, err
}

func (d *debugTransport) logBody(body []byte) {
	if len(body) > 0 {
		d.logf("[debug-github]     body: %s\n", string(body))
	}
}

// redactSensitiveHeader hides credentials in headers that commonly carry
// them so debug output is safe to paste into bug reports. Authorization
// keeps the last 4 chars of the token so the user can spot truncation
// or whitespace issues; cookie/proxy-auth values are fully replaced.
func redactSensitiveHeader(name, value string) string {
	switch strings.ToLower(name) {
	case "authorization":
		return redactAuthHeader(value)
	case "cookie", "set-cookie", "proxy-authorization":
		return "***"
	default:
		return value
	}
}

// redactAuthHeader hides all but the last 4 chars of the credential so
// debug output is safe to paste into bug reports while still letting the
// user spot truncation/whitespace issues.
func redactAuthHeader(value string) string {
	scheme, token, hasScheme := strings.Cut(value, " ")
	if !hasScheme {
		return redactToken(value)
	}
	return scheme + " " + redactToken(token)
}

func redactToken(token string) string {
	const visibleBytes = 4
	if len(token) <= visibleBytes {
		return "***"
	}
	return "***" + token[len(token)-visibleBytes:]
}
