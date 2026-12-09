package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/stretchr/testify/require"
)

type attestationFixture struct {
	name      string
	compliant bool
}

// CreateDecisionAttestation records a decision attestation against a trail.
func CreateDecisionAttestation(trail trailFixture, controlID string, fixture attestationFixture, t *testing.T) {
	t.Helper()
	o := &attestDecisionOptions{
		CommonAttestationOptions: &CommonAttestationOptions{
			flowName:                trail.flow,
			trailName:               trail.name,
			fingerprintOptions:      &fingerprintOptions{},
			attestationNameTemplate: fixture.name,
		},
		payload: DecisionAttestationPayload{
			CommonAttestationPayload: &CommonAttestationPayload{},
			TypeName:                 "decision",
			Control:                  controlID,
			AttestationData: DecisionAttestationData{
				Compliant: fixture.compliant,
			},
		},
	}
	err := o.run([]string{})
	require.NoError(t, err, "decision attestation should be created without error")
}

func CreateGenericArtifactAttestation(trail trailFixture, fingerprint string, fixture attestationFixture, t *testing.T) {
	t.Helper()
	o := &attestGenericOptions{
		CommonAttestationOptions: &CommonAttestationOptions{
			flowName:                trail.flow,
			trailName:               trail.name,
			fingerprintOptions:      &fingerprintOptions{},
			attestationNameTemplate: fixture.name,
		},
		payload: GenericAttestationPayload{
			CommonAttestationPayload: &CommonAttestationPayload{
				ArtifactFingerprint: fingerprint,
			},
			Compliant: fixture.compliant,
		},
	}
	err := o.run([]string{})
	require.NoError(t, err, "generic artifact attestation should be created without error")
}

func CreateGenericTrailAttestation(flowName, trailName, attestationName string, t *testing.T) {
	t.Helper()

	o := &attestGenericOptions{
		CommonAttestationOptions: &CommonAttestationOptions{
			flowName:                flowName,
			trailName:               trailName,
			fingerprintOptions:      &fingerprintOptions{},
			attestationNameTemplate: attestationName,
		},
		payload: GenericAttestationPayload{
			CommonAttestationPayload: &CommonAttestationPayload{
				Commit: &gitview.BasicCommitInfo{
					Sha1:      "0fc1ba9876f91b215679f3649b8668085d820ab5",
					Message:   "test commit",
					Author:    "test author",
					Timestamp: 1234567890,
					Branch:    "test branch",
				},
			},
			Compliant: true,
		},
	}
	err := o.run([]string{})
	require.NoError(t, err, "generic artifact attestation should be created without error")
}

func GetAttestationId(flowName, trailName, attestationName string, t *testing.T) string {
	t.Helper()
	o := &getAttestationOptions{
		flow:   flowName,
		trail:  trailName,
		output: "json",
	}
	buffer := new(bytes.Buffer)
	err := o.run(buffer, []string{attestationName})
	require.NoError(t, err, "attestation should be retrieved without error")

	var data []map[string]any
	err = json.Unmarshal(buffer.Bytes(), &data)
	require.NoError(t, err, "failed to parse attestation JSON: %s", buffer.String())
	require.Greater(t, len(data), 0, "expected at least one attestation")

	id, ok := data[0]["attestation_id"].(string)
	require.True(t, ok, "attestation_id field not found or not a string")
	return id
}
