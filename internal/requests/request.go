package requests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/kosli-dev/cli/internal/version"
)

type RequestParams struct {
	Method            string
	URL               string
	Payload           any
	Form              []FormItem
	AdditionalHeaders map[string]string
	Username          string
	Password          string
	Token             string
	DryRun            bool
	// DisableConflictRetry stops the client retrying on HTTP 409 for this
	// request. By default 409 is retried (it signals a transient lock
	// conflict), but some endpoints use 409 for a permanent client error
	// (e.g. a duplicate identifier) that should be surfaced immediately.
	DisableConflictRetry bool
}

func (p *RequestParams) newHTTPRequest() (*http.Request, map[string]any, error) {
	if len(p.AdditionalHeaders) == 0 {
		p.AdditionalHeaders = make(map[string]string)
	}
	body, jsonFields, err := p.encodeBody()
	if err != nil {
		return nil, nil, err
	}

	req, err := http.NewRequest(p.Method, p.URL, body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create %s request to %s : %v", p.Method, p.URL, err)
	}
	if p.DisableConflictRetry {
		req = req.WithContext(context.WithValue(req.Context(), disableConflictRetryKey, true))
	}
	p.setHeaders(req)
	return req, jsonFields, nil
}

func (p *RequestParams) encodeBody() (io.Reader, map[string]any, error) {
	if len(p.Form) > 0 {
		contentType, body, jsonFields, err := createMultipartRequestBody(p.Form)
		if err != nil {
			return nil, nil, err
		}
		p.AdditionalHeaders["Content-Type"] = contentType
		return body, jsonFields, nil
	}
	if p.Method == http.MethodGet {
		return nil, nil, nil
	}

	data, err := json.Marshal(p.Payload)
	if err != nil {
		return nil, nil, err
	}
	return bytes.NewBuffer(data), nil, nil
}

func (p *RequestParams) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "Kosli/"+version.GetVersion())

	if p.Token != "" {
		p.AdditionalHeaders["Authorization"] = fmt.Sprintf("Bearer %s", p.Token)
	} else if p.Username != "" || p.Password != "" {
		req.SetBasicAuth(p.Username, p.Password)
	}
	for name, value := range p.AdditionalHeaders {
		req.Header.Set(name, value)
	}
}
