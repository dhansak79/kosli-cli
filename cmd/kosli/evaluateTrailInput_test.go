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
		case "/api/v2/trails/test-org/flow/my-trail":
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

	_, _, stdout, stderr, err := executeCommandC(fmt.Sprintf(
		"evaluate trail my-trail --flow flow --attestations kept,partial --policy testdata/policies/allow-all.rego "+
			"--show-input --output json --host %s --org test-org --api-token test-token --max-api-retries 0", server.URL))

	require.NoError(t, err, "%s", stderr)
	const statuses = "input.trail.compliance_status.attestations_statuses."
	goldenJsonContains(t, stdout, statuses+"kept.note", "enriched")
	goldenJsonContains(t, stdout, statuses+"kept.status", "from-trail")
	goldenJsonContains(t, stdout, statuses+"partial.status", "pending")
	require.NotContains(t, stdout, "excluded")
}
