package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/require"
)

func TestCommonAttestationRunPreparesPayload(t *testing.T) {
	const content = `{"result":"passed"}`
	path := writeAttestationDataFile(t, "report.json", content)
	options := CommonAttestationOptions{
		attestationNameTemplate: "image.check",
		fingerprintOptions:      &fingerprintOptions{artifactType: "file"},
		userDataFilePath:        path,
		noCommitInfo:            true,
		externalURLs:            map[string]string{"report": "https://example.com/report"},
		externalFingerprints:    map[string]string{"report": "abc123"},
		annotations:             map[string]string{"test_status": "passed"},
	}
	var payload CommonAttestationPayload

	require.NoError(t, options.run([]string{path}, &payload))
	require.Equal(t, CommonAttestationPayload{
		ArtifactFingerprint: fmt.Sprintf("%x", sha256.Sum256([]byte(content))),
		AttestationName:     "check",
		TargetArtifacts:     []string{"image"},
		UserData:            map[string]any{"result": "passed"},
		ExternalURLs:        map[string]*URLInfo{"report": {Href: "https://example.com/report", Fingerprint: "abc123"}},
		Annotations:         map[string]string{"test_status": "passed"},
	}, payload)
}

func TestCommonAttestationRunReportsPreparationErrors(t *testing.T) {
	flags := pflag.NewFlagSet("attest", pflag.ContinueOnError)
	flags.String("repo-url", "", "")
	require.NoError(t, flags.Set("repo-url", "not-a-url"))
	missingFile := filepath.Join(t.TempDir(), "missing.json")

	tests := []struct {
		name    string
		options CommonAttestationOptions
		want    string
	}{
		{
			name:    "invalid name wins over fingerprint failure",
			options: CommonAttestationOptions{attestationNameTemplate: "image.", fingerprintOptions: &fingerprintOptions{artifactType: "file"}},
			want:    "failed to parse attestation name: invalid attestation name format: image.",
		},
		{
			name:    "fingerprint failure",
			options: CommonAttestationOptions{fingerprintOptions: &fingerprintOptions{artifactType: "file"}},
			want:    "failed to calculate artifact fingerprint:",
		},
		{
			name:    "invalid explicit repo URL without commit info",
			options: CommonAttestationOptions{noCommitInfo: true, repoURL: "not-a-url", flags: flags},
			want:    "--repo-url 'not-a-url' is not a valid URL",
		},
		{
			name:    "missing user data file",
			options: CommonAttestationOptions{noCommitInfo: true, userDataFilePath: missingFile},
			want:    "failed to load user data.",
		},
		{
			name:    "more fingerprints than URLs",
			options: CommonAttestationOptions{noCommitInfo: true, externalFingerprints: map[string]string{"report": "abc123"}},
			want:    "--external-fingerprints have labels that don't have a URL in --external-url",
		},
		{
			name: "fingerprint label without a matching URL",
			options: CommonAttestationOptions{
				noCommitInfo:         true,
				externalURLs:         map[string]string{"report": "https://example.com/report"},
				externalFingerprints: map[string]string{"other": "abc123"},
			},
			want: "other in --external-fingerprint does not match any labels in --external-url",
		},
		{
			name:    "invalid annotation key",
			options: CommonAttestationOptions{noCommitInfo: true, annotations: map[string]string{"test-status": "passed"}},
			want:    "Invalid key: 'test-status'",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := test.options
			if options.fingerprintOptions == nil {
				options.fingerprintOptions = &fingerprintOptions{}
			}
			require.ErrorContains(t, options.run([]string{missingFile}, &CommonAttestationPayload{}), test.want)
		})
	}
}

func TestCommonAttestationRunWarnsAndUsesRepoFlagsOnUnsupportedCI(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("TEAMCITY_VERSION", "1")
	var diagnostics bytes.Buffer
	t.Cleanup(restoreLogger(newTestLoggerWithErr(&diagnostics)))
	options := CommonAttestationOptions{
		fingerprintOptions:      &fingerprintOptions{},
		attestationNameTemplate: "check",
		repoID:                  "123",
		repoName:                "team/project",
		repoURL:                 "https://example.com/team/project",
		repoProvider:            "git",
	}
	var payload CommonAttestationPayload

	require.NoError(t, options.run(nil, &payload))
	require.Contains(t, diagnostics.String(), "failed to get git repo info. unsupported CI: Teamcity")
	require.Equal(t, &gitview.GitRepoInfo{ID: "123", Name: "team/project", URL: "https://example.com/team/project", Provider: "git"}, payload.GitRepoInfo)
}
