package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
)

var mockSHA256 = regexp.MustCompile(`^[a-f0-9]{64}$`)

type mockArtifact struct {
	Fingerprint string `json:"fingerprint"`
	Filename    string `json:"filename"`
	Name        string `json:"template_reference_name"`
	TrailName   string `json:"trail_name"`
	Commit      string `json:"git_commit"`
	CommitURL   string `json:"commit_url"`
	BuildURL    string `json:"build_url"`
	RepoInfo    struct {
		Name string `json:"name"`
	} `json:"repo_info"`
	sequence     int
	state        string
	ExternalURLs map[string]struct {
		URL         string `json:"href"`
		Fingerprint string `json:"fingerprint"`
	} `json:"external_urls"`
}

type mockArtifactKey struct {
	trail mockTrailKey
	name  string
}

func (mock *kosliMock) registerArtifacts(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v2/artifacts/{org}/{flow}", mock.reportArtifact)
	mux.HandleFunc("GET /api/v2/artifacts/{org}/{flow}/{kind}/{identity}", mock.lookupArtifact)
	mux.HandleFunc("GET /api/v2/artifacts/{org}", mock.listArtifacts)
	mux.HandleFunc("GET /api/v2/search/{org}/sha/{identity}", mock.searchArtifacts)
}

func (mock *kosliMock) reportArtifact(w http.ResponseWriter, r *http.Request) {
	var artifact mockArtifact
	if err := json.NewDecoder(r.Body).Decode(&artifact); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := artifact.validate(); err != nil {
		mockError(w, http.StatusUnprocessableEntity, "Input payload validation failed: "+err.Error())
		return
	}
	flowKey := mockResourceKey{org: r.PathValue("org"), name: r.PathValue("flow")}
	flow := mock.flows[flowKey]
	if flow == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Flow named '%s' does not exist for organization '%s'", flowKey.name, flowKey.org))
		return
	}
	trail := mockTrailKey{flow: flow, name: artifact.TrailName}
	artifact.state = mockArtifactState(flow.Template)
	if artifact.TrailName != "" && mock.trails[trail] == nil {
		mock.trails[trail] = &mockTrail{
			Name:             trail.name,
			LastModifiedAt:   mockTimestamp,
			ComplianceState:  artifact.state,
			ComplianceStatus: mockMissingAttestations(flow.Template),
			Events:           []map[string]any{{"type": "trail_reported", "timestamp": mockTimestamp}},
		}
	}
	mock.artifactSequence++
	artifact.sequence = mock.artifactSequence
	name := artifact.Name
	if name == "" {
		name = artifact.Fingerprint
	}
	mock.artifacts[mockArtifactKey{trail: trail, name: name}] = artifact
	mockJSON(w, http.StatusCreated, artifact)
}

func (artifact mockArtifact) validate() error {
	if !mockSHA256.MatchString(artifact.Fingerprint) || artifact.Filename == "" {
		return fmt.Errorf("artifact requires a filename and a SHA256 fingerprint")
	}
	for name, external := range artifact.ExternalURLs {
		if _, err := url.ParseRequestURI(external.URL); err != nil {
			return fmt.Errorf("invalid external URL for %q", name)
		}
		if external.Fingerprint != "" && !mockSHA256.MatchString(external.Fingerprint) {
			return fmt.Errorf("invalid SHA256 fingerprint %q for %q", external.Fingerprint, name)
		}
	}
	return nil
}

func (mock *kosliMock) trailHasArtifact(trail mockTrailKey, fingerprint string) bool {
	for key, artifact := range mock.artifacts {
		if key.trail == trail && artifact.Fingerprint == fingerprint {
			return true
		}
	}
	return false
}
