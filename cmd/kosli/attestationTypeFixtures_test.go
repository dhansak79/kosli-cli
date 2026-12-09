package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func ArchiveCustomAttestationType(typeName string, t *testing.T) {
	t.Helper()

	err := newArchiveAttestationTypeCmd(os.Stdout).RunE(nil, []string{typeName})
	require.NoError(t, err, "attestation type should be archived without error")
}

func CreateCustomAttestationType(typeName, schemaFilePath string, jqEvaluators []string, t *testing.T) {
	t.Helper()
	CreateCustomAttestationTypeWithSummary(typeName, attestationTypeFixture{
		schemaFilePath: schemaFilePath,
		jqEvaluators:   jqEvaluators,
	}, t)
}

type attestationTypeFixture struct {
	schemaFilePath string
	jqEvaluators   []string
	summaryJSON    string
}

// CreateCustomAttestationTypeWithSummary creates an attestation type whose summary
// uses the same JSON as the --summary-json flag. An empty summary creates a
// type without one.
func CreateCustomAttestationTypeWithSummary(typeName string, fixture attestationTypeFixture, t *testing.T) {
	t.Helper()
	o := &createAttestationTypeOptions{
		payload: CreateAttestationTypePayload{
			TypeName: typeName,
		},
		schemaFilePath: fixture.schemaFilePath,
		jqRules:        fixture.jqEvaluators,
		summaryJSON:    fixture.summaryJSON,
	}
	err := o.run([]string{typeName})
	require.NoError(t, err, "attestation type should be created without error")
}
