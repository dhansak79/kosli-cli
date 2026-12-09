package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEvaluateTrailEnrichesOnlySelectedAttestations(t *testing.T) {
	server := newTrailEnrichmentTestServer(t)

	tests := []struct {
		name       string
		args       string
		trailPaths []string
	}{
		{name: "one trail", args: "trail my-trail", trailPaths: []string{"input.trail"}},
		{name: "two trails", args: "trails my-trail another-trail", trailPaths: []string{"input.trails.[0]", "input.trails.[1]"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, stdout, stderr, err := executeCommandC(fmt.Sprintf(
				"evaluate %s --flow flow --attestations kept,partial --policy testdata/policies/allow-all.rego "+
					"--show-input --output json --host %s --org test-org --api-token test-token --max-api-retries 0", tt.args, server.URL))

			require.NoError(t, err, "%s", stderr)
			for _, trailPath := range tt.trailPaths {
				checkEnrichedTrailInput(t, stdout, trailPath)
			}
			require.NotContains(t, stdout, "excluded")
		})
	}
}

func checkEnrichedTrailInput(t *testing.T, stdout, trailPath string) {
	t.Helper()
	statuses := trailPath + ".compliance_status.attestations_statuses."
	goldenJsonContains(t, stdout, statuses+"kept.note", "enriched")
	goldenJsonContains(t, stdout, statuses+"kept.status", "from-trail")
	goldenJsonContains(t, stdout, statuses+"partial.status", "pending")
}

func newTrailEnrichmentTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	const trail = `{
		"compliance_status": {
			"attestations_statuses": [
				{"attestation_name":"kept","attestation_id":"detail","status":"from-trail"},
				{"attestation_name":"partial","attestation_id":"missing","status":"pending"},
				{"attestation_name":"excluded","attestation_id":"excluded"}
			]
		}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/trails/test-org/flow/my-trail", "/api/v2/trails/test-org/flow/another-trail":
			_, _ = io.WriteString(w, trail)
		case "/api/v2/attestations/test-org":
			switch r.URL.Query().Get("attestation_id") {
			case "detail":
				_, _ = io.WriteString(w, `{"data":[{"status":"from-detail","note":"enriched"}]}`)
			case "missing":
				_, _ = io.WriteString(w, `{"data":[]}`)
			default:
				t.Errorf("unexpected attestation lookup: %s", r.URL)
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}
