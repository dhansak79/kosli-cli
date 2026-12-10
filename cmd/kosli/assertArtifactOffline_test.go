package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssertArtifactOffline(t *testing.T) {
	const allowed = `{
	  "scope": "environment", "compliant": true, "environment": "prod",
	  "policy_evaluations": [{"policy_name":"release","status":"COMPLIANT"}],
	  "flows": [{
	    "flow":"build", "trail":"release-42", "compliance_status":{
	      "attestations_statuses":[
	        {"attestation_name":"tests","attestation_type":"junit","status":"OK","is_compliant":true},
	        {"attestation_name":"extra","attestation_type":"generic","status":"EXTRA","unexpected":true}
	      ]
	    }
	  }],
	  "html_url":"https://example.com/artifact"
	}`
	const denied = `{"scope":"policy","compliant":false,"policy_evaluations":["raw value"]}`
	artifact := filepath.Join(t.TempDir(), "artifact.txt")
	content := []byte("release candidate")
	require.NoError(t, os.WriteFile(artifact, content, 0600))
	provided := strings.Repeat("a", 64)

	for _, tc := range []struct {
		name        string
		extra       string
		fingerprint string
		query       url.Values
		response    string
		wantOutput  []string
		wantError   string
	}{
		{
			name:        "environment and flow render a compliant table",
			extra:       "--fingerprint " + provided + " --environment prod --flow build",
			fingerprint: provided,
			query:       url.Values{"environment_name": {"prod"}, "flow_name": {"build"}},
			response:    allowed,
			wantOutput:  []string{"Environment: prod", "release", "Flow: build\n  Trail: release-42", "tests", "unexpected", "See more details at https://example.com/artifact"},
		},
		{
			name:        "policy order is preserved and a denial still prints JSON",
			extra:       fmt.Sprintf("%q --artifact-type file --policy 'release,base' --policy 'prod+gate' --output json", artifact),
			fingerprint: fmt.Sprintf("%x", sha256.Sum256(content)),
			query:       url.Values{"policy_name": {"release", "base", "prod+gate"}},
			response:    denied,
			wantError:   "Artifact is not compliant",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/api/v2/asserts/test-org/fingerprint/"+tc.fingerprint, r.URL.Path)
				assert.Equal(t, tc.query, r.URL.Query())
				assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tc.response)
			}))
			t.Cleanup(server.Close)
			_, _, stdout, _, err := executeCommandC("assert artifact " + tc.extra +
				" --host " + server.URL + " --org test-org --api-token test-token --max-api-retries 0")

			require.EqualValues(t, 1, requests.Load())
			if tc.wantError != "" {
				require.EqualError(t, err, tc.wantError)
				require.JSONEq(t, tc.response, stdout)
				return
			}
			require.NoError(t, err)
			require.Regexp(t, `(?m)^COMPLIANT$`, stdout)
			for _, fragment := range tc.wantOutput {
				require.Contains(t, stdout, fragment)
			}
		})
	}
}

func TestPolicyFailureMessages(t *testing.T) {
	const raw = `{
	  "rule_evaluations": [
	    {"ignored":true,"resolutions":[{"type":"legacy_flow"}]},
	    {"satisfied":true,"resolutions":[{"type":"legacy_flow"}]},
	    {"rule":{"definition":{"name":"scan","type":"snyk"}},"resolutions":[
	      {"type":"legacy_flow"},
	      {"type":"missing_attestation"},
	      {"type":"missing_attestation","context":{"for_control":"ctl-1"}},
	      {"type":"unrecognized"},
	      {"type":"non_compliant_attestation"},
	      {"type":"non_compliant_attestation","context":{"for_control":"ctl-2"}},
	      {"type":"non_compliant_in_trail"}
	    ]}
	  ]
	}`
	var policy policyEvaluation
	require.NoError(t, json.Unmarshal([]byte(raw), &policy))
	require.Equal(t, []string{
		"artifact comes from a legacy flow and does not have the new attestations",
		"artifact is missing required 'scan' (type: snyk) attestation in trail",
		"artifact is missing required snyk for control 'ctl-1'",
		"attestation 'scan' is non-compliant in trail",
		"decision for control 'ctl-2' is non-compliant in trail",
		"artifact is not compliant in trail",
	}, policyFailures(policy))
}
