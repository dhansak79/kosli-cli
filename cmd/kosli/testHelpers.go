package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"testing"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/kosli-dev/cli/internal/requests"
	"github.com/stretchr/testify/require"
)

func ArchiveCustomAttestationType(typeName string, t *testing.T) {
	t.Helper()

	err := newArchiveAttestationTypeCmd(os.Stdout).RunE(nil, []string{typeName})
	require.NoError(t, err, "attestation type should be archived without error")
}

func CreateCustomAttestationType(typeName, schemaFilePath string, jqEvaluators []string, t *testing.T) {
	t.Helper()
	CreateCustomAttestationTypeWithSummary(typeName, schemaFilePath, jqEvaluators, "", t)
}

// CreateCustomAttestationTypeWithSummary creates an attestation type whose summary
// is set from summaryJSON, in the same form the --summary-json flag takes. An empty
// summaryJSON creates a type without a summary.
func CreateCustomAttestationTypeWithSummary(typeName, schemaFilePath string, jqEvaluators []string, summaryJSON string, t *testing.T) {
	t.Helper()
	o := &createAttestationTypeOptions{
		payload: CreateAttestationTypePayload{
			TypeName: typeName,
		},
		schemaFilePath: schemaFilePath,
		jqRules:        jqEvaluators,
		summaryJSON:    summaryJSON,
	}
	err := o.run([]string{typeName})
	require.NoError(t, err, "attestation type should be created without error")
}

// CreateFlow creates a flow on the server
func CreateFlow(flowName string, t *testing.T) {
	t.Helper()
	o := &createFlowOptions{
		payload: FlowPayload{
			Name:        flowName,
			Description: "test flow",
		},
		UseEmptyTemplate: true,
	}

	err := o.run([]string{flowName})
	require.NoError(t, err, "flow should be created without error")
}

// CreateFlowWithTemplate creates a flow with a yaml template on the server
func CreateFlowWithTemplate(flowName, templatePath string, t *testing.T) {
	t.Helper()
	o := &createFlowOptions{
		payload: FlowPayload{
			Name:        flowName,
			Description: "test flow",
		},
		TemplateFile: templatePath,
	}

	err := o.run([]string{flowName})
	require.NoError(t, err, "flow should be created without error")
}

// BeginTrail creates a trail with a yaml template on the server
func BeginTrail(trailName, flowName, templatePath string, t *testing.T) {
	t.Helper()
	o := &beginTrailOptions{
		payload: TrailPayload{
			Name:        trailName,
			Description: "test trail",
			GitRepoInfo: &gitview.GitRepoInfo{
				URL:         "https://github.com/kosli-dev/cli",
				Name:        "main",
				ID:          "1234567890",
				Description: "test description",
				Provider:    "github",
			},
		},
		templateFile: templatePath,
		flow:         flowName,
	}

	err := o.run([]string{trailName})
	require.NoError(t, err, "trail should be begun without error")
}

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

// CreateArtifactOnTrail creates an artifact on a trail on the server
func CreateArtifactOnTrail(flowName, trailName, stepName, artifactFingerprint, artifactName string, t *testing.T) {
	t.Helper()
	o := &attestArtifactOptions{
		srcRepoRoot:  "../..",
		flowName:     flowName,
		gitReference: "0fc1ba9876f91b215679f3649b8668085d820ab5",
		payload: AttestArtifactPayload{
			Fingerprint: artifactFingerprint,
			GitCommit:   "0fc1ba9876f91b215679f3649b8668085d820ab5",
			BuildUrl:    "https://www.yr.no",
			CommitUrl:   "https://www.nrk.no",
			TrailName:   trailName,
			Name:        stepName,
		},
	}

	o.fingerprintOptions = new(fingerprintOptions)

	err := o.run([]string{artifactName})
	require.NoError(t, err, "artifact should be created without error")
}

func CreateArtifactWithCommit(flowName, artifactFingerprint, artifactName string, gitCommit string, t *testing.T) {
	t.Helper()
	o := &reportArtifactOptions{
		srcRepoRoot: "../..",
		flowName:    flowName,
		// name:         "",
		gitReference: gitCommit,
		payload: ArtifactPayload{
			Fingerprint: artifactFingerprint,
			GitCommit:   gitCommit,
			BuildUrl:    "https://www.yr.no",
			CommitUrl:   "https://www.nrk.no",
		},
	}

	o.fingerprintOptions = new(fingerprintOptions)

	err := o.run([]string{artifactName})
	require.NoError(t, err, "artifact should be created without error")
}

// EnableBeta enables beta features for the org
func EnableBeta(t *testing.T) {
	t.Helper()
	o := &betaOptions{}
	o.payload.Enabled = true
	err := o.run([]string{})
	require.NoError(t, err, "beta should be enabled without error")
}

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

func SetEnvVars(envVars map[string]string, t *testing.T) {
	for key, value := range envVars {
		err := os.Setenv(key, value)
		require.NoErrorf(t, err, "error setting env variable %s", key)
	}
}

func UnSetEnvVars(envVars map[string]string, t *testing.T) {
	for key := range envVars {
		err := os.Unsetenv(key)
		require.NoErrorf(t, err, "error unsetting env variable %s", key)
	}
}

// CreateControl creates a control in the org via the API.
func CreateControl(org, identifier, name string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/controls", org)
	require.NoError(t, err, "control URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method:  http.MethodPost,
		URL:     u,
		Payload: map[string]string{"identifier": identifier, "name": name},
		Token:   global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "control should be created without error")
}

// GetRepoInnerID fetches a repo by name and returns its Kosli inner id
// (the `id` field), which is the identifier used to tag the repo.
func GetRepoInnerID(org, repoName string, t *testing.T) string {
	t.Helper()
	id, err := fetchRepoInnerID(org, repoName, "")
	require.NoError(t, err, "repo inner id should be resolved without error")
	return id
}

func ArchiveControl(org, identifier string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/controls", org, identifier, "archive")
	require.NoError(t, err, "control archive URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method: http.MethodPost,
		URL:    u,
		Token:  global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "control should be archived without error")
}

func TagControl(org, identifier string, tags map[string]string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/tags", org, "control", identifier)
	require.NoError(t, err, "control tag URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method:  http.MethodPatch,
		URL:     u,
		Payload: TagResourcePayload{SetTags: tags},
		Token:   global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "control should be tagged without error")
}

// TagRepo sets tags on a repo identified by its inner id via the API.
func TagRepo(org, innerID string, tags map[string]string, t *testing.T) {
	t.Helper()
	u, err := url.JoinPath(global.Host, "api/v2/tags", org, "repo", innerID)
	require.NoError(t, err, "repo tag URL should be constructed without error")

	reqParams := &requests.RequestParams{
		Method:  http.MethodPatch,
		URL:     u,
		Payload: TagResourcePayload{SetTags: tags},
		Token:   global.ApiToken,
	}
	_, err = kosliClient.Do(reqParams)
	require.NoError(t, err, "repo should be tagged without error")
}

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

// CreateDecisionAttestation records a decision attestation against a trail.
func CreateDecisionAttestation(flowName, trailName, controlID, attestationName string, compliant bool, t *testing.T) {
	t.Helper()
	o := &attestDecisionOptions{
		CommonAttestationOptions: &CommonAttestationOptions{
			flowName:                flowName,
			trailName:               trailName,
			fingerprintOptions:      &fingerprintOptions{},
			attestationNameTemplate: attestationName,
		},
		payload: DecisionAttestationPayload{
			CommonAttestationPayload: &CommonAttestationPayload{},
			TypeName:                 "decision",
			Control:                  controlID,
			AttestationData: DecisionAttestationData{
				Compliant: compliant,
			},
		},
	}
	err := o.run([]string{})
	require.NoError(t, err, "decision attestation should be created without error")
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

func CreateGenericArtifactAttestation(flowName, trailName, fingerprint, attestationName string, compliant bool, t *testing.T) {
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
				ArtifactFingerprint: fingerprint,
			},
			Compliant: compliant,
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

// TagFlow tags a flow with a key-value pair
func TagFlow(flowName, tagKey, tagValue string, t *testing.T) {
	t.Helper()
	o := &tagOptions{
		payload: TagResourcePayload{
			SetTags: map[string]string{tagKey: tagValue},
		},
	}
	err := o.run([]string{"flow", flowName})
	require.NoError(t, err, "flow should be tagged without error")
}

// TagEnv tags an environment with a key-value pair
func TagEnv(envName, tagKey, tagValue string, t *testing.T) {
	t.Helper()
	o := &tagOptions{
		payload: TagResourcePayload{
			SetTags: map[string]string{tagKey: tagValue},
		},
	}
	err := o.run([]string{"env", envName})
	require.NoError(t, err, "env should be tagged without error")
}
