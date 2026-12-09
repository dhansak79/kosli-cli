package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttestArtifactBuildReportsDeliveryFailuresInHostOrder(t *testing.T) {
	first := newFakeKosliHost(t, http.StatusUnauthorized)
	second := newFakeKosliHost(t, http.StatusForbidden)
	cmd := fmt.Sprintf(
		"attest artifact testdata/file1 --artifact-type file --name cli --commit HEAD "+
			"--build-url https://example.invalid/build --commit-url https://example.invalid/commit "+
			"--flow attest-artifact --trail test-123 --repo-root ../.. --org example --max-api-retries 0 "+
			"--host %s,%s --api-token token-one,token-two -- true",
		first.url, second.url,
	)

	_, _, _, _, err := executeCommandC(cmd)

	require.Equal(t, 1, first.requests())
	require.Equal(t, 1, second.requests(), "the second host must be tried even if the first fails")
	firstLabel, secondLabel := "["+first.url+"]\n", "["+second.url+"]\n"
	require.ErrorContains(t, err, firstLabel)
	require.ErrorContains(t, err, secondLabel)
	require.Less(t, strings.Index(err.Error(), firstLabel), strings.Index(err.Error(), secondLabel))
}
