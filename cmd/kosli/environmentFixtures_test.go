package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CreateEnv creates an env on the server
func CreateEnv(org, envName, envType string, t *testing.T) {
	t.Helper()
	o := &createEnvOptions{
		payload: CreateEnvironmentPayload{
			Name:        envName,
			Type:        envType,
			Description: "test env",
		},
	}

	err := o.run([]string{envName})
	require.NoError(t, err, "env should be created without error")
}

// ReportServerArtifactToEnv reports files/dirs in paths as server env artifacts
func ReportServerArtifactToEnv(paths []string, envName string, t *testing.T) {
	t.Helper()
	o := &snapshotServerOptions{
		paths: paths,
	}
	err := o.run([]string{envName})
	require.NoError(t, err, "server env should be reported without error")
}
