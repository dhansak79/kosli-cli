package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeEvaluations stands in for the server-side evaluation API. It is a stub
// rather than the local test server on purpose: that stack runs a server, a
// database and object storage, with no queue, no worker and no evaluator, so
// an evaluation started there can never reach a verdict.
type fakeEvaluations struct {
	created    []map[string]any
	reads      int
	trailReads int
	unexpected int
	verdict    string
	// readStatus answers the read, so a test can fail it after a create that
	// worked; zero means the ordinary 200.
	readStatus int
	// createdBody answers the create, so a test can shape what comes back
	// from it; empty means the ordinary pending answer.
	createdBody string
}

const (
	createdPending = `{"id":"01EVAL","status":"pending","requested_at":1.0,"recorded_at":1.0}`

	verdictAllowed = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":true,"violations":[]}}`
	verdictAllowedNoList = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":true}}`
	verdictDenied = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":false,"violations":["change is not approved"]}}`
	verdictAllowedOutputsNoViolations = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":true,"outputs":{"violations":[]}}}`
	verdictAllowedNoOutputs = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":true,"outputs":{}}}`
	verdictDeniedWithOutputs = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":false,"outputs":{"violations":["change is not approved"],"report":{"compliant":false}}}}`
	verdictDeniedStructured = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":false,"outputs":{"violations":[{"check":"approved","cause":"absent"}]}}}`
	verdictDeniedReservedOutputs = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":false,"outputs":{"allow":true,"decision_attestation_id":"01FORGED","violations":["change is not approved"]}}}`
	verdictDeniedKeyedViolations = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":false,"outputs":{"violations":{"approved":"absent"}}}}`
	verdictAllowedCitingAPublishedPolicy = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"policy":{"identifier":"pr-approved","version":3,"digest":"sha256:abc123"},"result":{"allow":true}}`
	verdictDeniedCitingAnInlinePolicy = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"policy":{"digest":"sha256:abc123"},"result":{"allow":false,"violations":["change is not approved"]}}`
	verdictAllowedWithAPolicyOutput = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"policy":{"identifier":"pr-approved","version":3,"digest":"sha256:abc123"},` +
		`"result":{"allow":true,"outputs":{"policy":"forged"}}}`
	verdictAllowedWithDecision = `{"id":"01EVAL","status":"completed","requested_at":1.0,"recorded_at":1.0,` +
		`"result":{"allow":true},"decision_attestation_id":"01DECISION"}`

	// What the local path prints for a verdict with nothing to report. The
	// server path has to match it byte for byte, or the two disagree on the
	// page while agreeing on the verdict.
	localAllowedJSON = "{\n  \"allow\": true,\n  \"violations\": []\n}"
)

func newFakeEvaluations(t *testing.T, verdict string) (*httptest.Server, *fakeEvaluations) {
	t.Helper()
	fake := &fakeEvaluations{verdict: verdict}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v2/evaluations/"):
			raw, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			var body map[string]any
			require.NoError(t, json.Unmarshal(raw, &body))
			fake.created = append(fake.created, body)
			w.WriteHeader(http.StatusCreated)
			answer := fake.createdBody
			if answer == "" {
				answer = createdPending
			}
			_, _ = fmt.Fprint(w, answer)

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v2/evaluations/"):
			fake.reads++
			status := fake.readStatus
			if status == 0 {
				status = http.StatusOK
			}
			w.WriteHeader(status)
			_, _ = fmt.Fprint(w, fake.verdict)

		// Only the client-side path asks for this, which is how a test proves
		// the two paths do not overlap.
		case strings.HasPrefix(r.URL.Path, "/api/v2/trails/"):
			fake.trailReads++
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprint(w, `{"name":"my-trail","compliance_status":{"attestations_statuses":[]}}`)

		default:
			fake.unexpected++
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server, fake
}

// newRefusingServer answers every request with one status and body, which is
// how a create that is refused outright is exercised.
func newRefusingServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}
