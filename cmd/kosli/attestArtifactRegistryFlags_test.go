package main

import "testing"

func TestAttestArtifactRegistryFlagValidation(t *testing.T) {
	const args = " --name bar --commit HEAD --build-url https://example.invalid/build --commit-url https://example.invalid/commit" +
		" --flow attest-artifact --trail test-123 --repo-root ../.. --host http://127.0.0.1:1 --org example --api-token fixture-token"
	tests := []cmdTestCase{
		{
			wantError: true,
			name:      "fails when --registry-username is set without --registry-password for an oci artifact",
			cmd:       "attest artifact example.invalid/demo:tag --artifact-type oci --registry-username example" + args,
			golden:    "Error: --registry-username and --registry-password must both be set\nUsage: kosli attest artifact {IMAGE-NAME | FILE-PATH | DIR-PATH} [-- BUILD-COMMAND...] [flags]\n",
		},
		{
			wantError: true,
			name:      "fails when --registry-password is set without --registry-username for an oci artifact",
			cmd:       "attest artifact example.invalid/demo:tag --artifact-type oci --registry-password example" + args,
			golden:    "Error: --registry-username and --registry-password must both be set\nUsage: kosli attest artifact {IMAGE-NAME | FILE-PATH | DIR-PATH} [-- BUILD-COMMAND...] [flags]\n",
		},
		{
			wantError: true,
			name:      "fails when registry credentials are set for a file artifact",
			cmd:       "attest artifact testdata/file1 --artifact-type file --registry-username example --registry-password example" + args,
			golden:    "Error: --registry-username and --registry-password are only applicable when --artifact-type is 'docker' or 'oci'\nUsage: kosli attest artifact {IMAGE-NAME | FILE-PATH | DIR-PATH} [-- BUILD-COMMAND...] [flags]\n",
		},
	}
	runTestCmd(t, tests)
}
