package requests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
)

// CustomLogger wraps log.Logger and implements the Printf method
// It is used as a custom logger for retryableClient
type CustomLogger struct {
	*log.Logger
}

// Printf intercepts the log message and removes the hardcoded [DEBUG] part
func (cl *CustomLogger) Printf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)

	// Remove the hardcoded [DEBUG] prefix if it exists
	msg = strings.TrimPrefix(msg, "[DEBUG]")
	msg = RedactSecurityToken(msg)

	// Call the underlying log.Logger's Printf method with the cleaned message
	cl.Print(msg)
}

var securityTokenInURL = regexp.MustCompile(`X-Amz-Security-Token=[^&\s]*`)

// RedactSecurityToken blanks the session token in any pre-signed URL in text,
// so a debug log can show where a request went without reproducing the
// credential it carried. The rest of the query stays for debugging.
func RedactSecurityToken(text string) string {
	return securityTokenInURL.ReplaceAllString(text, "X-Amz-Security-Token=<redacted>")
}

func (c *Client) logDryRun(req *http.Request, jsonFields map[string]any) error {
	c.Logger.Info("############### THIS IS A DRY-RUN  ###############")
	c.Logger.Info("the request would have been sent to: %s", req.URL)
	return c.PayloadOutput(req, jsonFields, "this is the payload that would be sent in a real run:")
}

func (c *Client) logOutgoingPayload(req *http.Request, jsonFields map[string]any) {
	if !c.Debug || req.Body == nil {
		return
	}
	c.Logger.Info("############### PAYLOAD ###############")
	c.Logger.Info("payload sent to: %s %s", req.Method, req.URL)
	if err := c.PayloadOutput(req, jsonFields, "this is the payload being sent:"); err != nil {
		// Logging a payload is diagnostic. Warn so the request can continue.
		c.Logger.Warn("failed to log payload: %v \nContinuing with the request...", err)
	}
}

func (c *Client) PayloadOutput(req *http.Request, jsonFields map[string]any, message string) error {
	if strings.Contains(req.Header.Get("Content-Type"), "multipart/form-data") {
		// Only log the JSON fields of a multipart request.
		c.Logger.Info("%s", message)
		for name, value := range jsonFields {
			c.Logger.Info("Field: %s, Value: %+v", name, prettyPayload(value.([]byte)))
		}
		return nil
	}
	if req.Body == nil {
		return nil
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body to %s : %v", req.URL, err)
	}
	// Restore what was read for logging before the request is sent.
	req.Body = io.NopCloser(bytes.NewBuffer(body))
	c.Logger.Info("%s \n %+v", message, prettyPayload(body))
	return nil
}

func prettyPayload(body []byte) string {
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, body, "", "    "); err != nil {
		return string(body)
	}
	return formatted.String()
}
