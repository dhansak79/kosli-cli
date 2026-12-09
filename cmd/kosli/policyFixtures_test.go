package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CreatePolicy creates a policy on the server
func CreatePolicy(org, policyName string, t *testing.T) {
	t.Helper()
	CreatePolicyWithFile(org, policyName, "testdata/policy-files/test-policy.yml", t)
}

// CreatePolicyWithFile creates a policy on the server using the given policy file.
func CreatePolicyWithFile(org, policyName, policyFilePath string, t *testing.T) {
	t.Helper()
	o := &createPolicyOptions{
		payload: PolicyPayload{
			Name:        policyName,
			Type:        "env",
			Description: "test policy",
		},
	}

	err := o.run([]string{policyName, policyFilePath})
	require.NoError(t, err, "policy should be created without error")
}

func AttachPolicy(envNames []string, policyName string, t *testing.T) {
	t.Helper()
	o := &attachPolicyOptions{
		payload: AttachPolicyPayload{
			PolicyNames: []string{policyName},
		},
		environments: envNames,
	}

	err := o.run([]string{policyName})
	require.NoError(t, err, "policies should be attached without error")
}
