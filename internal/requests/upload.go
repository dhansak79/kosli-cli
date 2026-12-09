package requests

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/kosli-dev/cli/internal/version"
)

// FileBytes is a file the caller has already read. Uploading these bytes,
// rather than a path that would be opened again, is what lets a caller promise
// that a checksum it recorded describes the bytes the bucket received.
type FileBytes struct {
	Name string
	Data []byte
}

// UploadParams is a file sent to a pre-signed URL. The URL carries the
// credentials, so no Kosli token goes with it, and Headers are the signed ones
// the server handed back, sent exactly as given.
type UploadParams struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    io.ReadSeeker
	Size    int64
}

// seekCloser keeps Seek visible on a request body. http.NewRequest wraps a
// plain ReadSeeker in io.NopCloser, which hides it, and the retry client then
// copies the whole body into memory to be able to resend it; with Seek in
// view it rewinds instead.
type seekCloser struct{ io.ReadSeeker }

func (seekCloser) Close() error { return nil }

// Upload sends p.Body to p.URL. The body is streamed, not read into memory,
// and rewound on each retry. A transport error names the URL, so it is
// returned with the session token blanked.
func (c *Client) Upload(p *UploadParams) error {
	req, err := http.NewRequest(p.Method, p.URL, seekCloser{p.Body})
	if err != nil {
		return fmt.Errorf("failed to create %s request to %s : %v", p.Method, p.URL, err)
	}
	// The retry client rewinds a ReadSeeker on each attempt but leaves the
	// length unknown, and S3 refuses a PUT without Content-Length.
	req.ContentLength = p.Size
	req.Header.Set("User-Agent", "Kosli/"+version.GetVersion())
	for k, v := range p.Headers {
		req.Header.Set(k, v)
	}

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return errors.New(RedactSecurityToken(err.Error()))
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.Logger.Warn("failed to close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response from %s request to %s : %v", req.Method, RedactSecurityToken(req.URL.String()), err)
	}
	c.Logger.Debug("request made to %s and got status %d", RedactSecurityToken(req.URL.String()), resp.StatusCode)
	if !isSuccess(resp.StatusCode) {
		return &APIError{StatusCode: resp.StatusCode, Message: s3ErrorMessage(resp.StatusCode, body)}
	}
	return nil
}

// s3ErrorMessage renders an S3 error response, which is XML rather than the
// JSON the Kosli API answers with.
func s3ErrorMessage(status int, body []byte) string {
	var s3Error struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	}
	if err := xml.Unmarshal(body, &s3Error); err != nil || s3Error.Code == "" {
		return "upload refused with " + HTTPStatus(status)
	}
	return fmt.Sprintf("upload refused with %s: %s: %s", HTTPStatus(status), s3Error.Code, s3Error.Message)
}
