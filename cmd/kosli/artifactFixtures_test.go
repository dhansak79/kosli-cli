package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CreateArtifact creates an artifact on the server
func CreateArtifact(flowName, artifactFingerprint, artifactName string, t *testing.T) {
	t.Helper()
	o := &reportArtifactOptions{
		srcRepoRoot: "../..",
		flowName:    flowName,
		// name:         "",
		gitReference: "0fc1ba9876f91b215679f3649b8668085d820ab5",
		payload: ArtifactPayload{
			Fingerprint: artifactFingerprint,
			GitCommit:   "0fc1ba9876f91b215679f3649b8668085d820ab5",
			BuildUrl:    "https://www.yr.no",
			CommitUrl:   "https://www.nrk.no",
		},
	}

	o.fingerprintOptions = new(fingerprintOptions)

	err := o.run([]string{artifactName})
	require.NoError(t, err, "artifact should be created without error")
}

type artifactFixture struct {
	name        string
	fingerprint string
}

// CreateArtifactOnTrail creates an artifact on a trail on the server.
func CreateArtifactOnTrail(trail trailFixture, stepName string, artifact artifactFixture, t *testing.T) {
	t.Helper()
	o := &attestArtifactOptions{
		srcRepoRoot:  "../..",
		flowName:     trail.flow,
		gitReference: "0fc1ba9876f91b215679f3649b8668085d820ab5",
		payload: AttestArtifactPayload{
			Fingerprint: artifact.fingerprint,
			GitCommit:   "0fc1ba9876f91b215679f3649b8668085d820ab5",
			BuildUrl:    "https://www.yr.no",
			CommitUrl:   "https://www.nrk.no",
			TrailName:   trail.name,
			Name:        stepName,
		},
	}

	o.fingerprintOptions = new(fingerprintOptions)

	err := o.run([]string{artifact.name})
	require.NoError(t, err, "artifact should be created without error")
}
