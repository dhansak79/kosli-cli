package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"gopkg.in/yaml.v3"
)

type mockTrailKey struct {
	flow *mockFlow // Flow names can change while stored trails and artifacts keep their identity.
	name string
}

type mockTrail struct {
	Name             string           `json:"name"`
	Description      string           `json:"description"`
	OriginURL        string           `json:"origin_url,omitempty"`
	Commit           json.RawMessage  `json:"git_commit_info,omitempty"`
	LastModifiedAt   int64            `json:"last_modified_at"`
	ComplianceState  string           `json:"compliance_state"`
	ComplianceStatus map[string]any   `json:"compliance_status"`
	Events           []map[string]any `json:"events"`
}

const mockTimestamp = 1452902400

func (mock *kosliMock) registerTrails(mux *http.ServeMux) {
	mux.HandleFunc("PUT /api/v2/trails/{org}/{flow}", mock.putTrail)
	mux.HandleFunc("GET /api/v2/trails/{org}", mock.listTrails)
	mux.HandleFunc("GET /api/v2/trails/{org}/{flow}/{name}", mock.getTrail)
}

func (mock *kosliMock) putTrail(w http.ResponseWriter, r *http.Request) {
	flowKey := mockResourceKey{org: r.PathValue("org"), name: r.PathValue("flow")}
	flow := mock.flows[flowKey]
	if flow == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Flow named '%s' does not exist for organization '%s'", flowKey.name, flowKey.org))
		return
	}
	trail, err := readMockTrail(r, flow.Template)
	if err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !mockResourceName.MatchString(trail.Name) {
		mockInvalidName(w, "name", trail.Name, mockResourceNamePattern)
		return
	}

	key := mockTrailKey{flow: flow, name: trail.Name}
	status := http.StatusCreated
	if existing := mock.trails[key]; existing != nil {
		status = http.StatusOK
		if trail.Description == "" {
			trail.Description = existing.Description
		}
		trail.Events = existing.Events
	}
	mock.trails[key] = &trail
	mockJSON(w, status, trail)
}

func readMockTrail(r *http.Request, template string) (mockTrail, error) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return mockTrail{}, err
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	var trail mockTrail
	if err := json.Unmarshal([]byte(r.FormValue("data_json")), &trail); err != nil {
		return trail, err
	}
	if len(r.MultipartForm.File["template_file"]) > 0 {
		var err error
		template, err = readMockTemplate(r)
		if err != nil {
			return trail, fmt.Errorf("1 validation errors for Template\n%w", err)
		}
	}
	trail.LastModifiedAt = mockTimestamp
	trail.ComplianceState = "INCOMPLETE"
	trail.ComplianceStatus = mockMissingAttestations(template)
	trail.Events = []map[string]any{{"type": "trail_reported", "timestamp": mockTimestamp}}
	return trail, nil
}

type mockTemplateAttestation struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}

func mockMissingAttestations(raw string) map[string]any {
	var template struct {
		Trail struct {
			Attestations []mockTemplateAttestation `yaml:"attestations"`
			Artifacts    []struct {
				Name         string                    `yaml:"name"`
				Attestations []mockTemplateAttestation `yaml:"attestations"`
			} `yaml:"artifacts"`
		} `yaml:"trail"`
	}
	// Legacy flows can have a list of requirements instead of a YAML template.
	if err := yaml.Unmarshal([]byte(raw), &template); err != nil {
		return nil
	}
	artifacts := make(map[string]any)
	for _, artifact := range template.Trail.Artifacts {
		artifacts[artifact.Name] = map[string]any{
			"status": "MISSING", "attestations_statuses": mockAttestationStatuses(artifact.Attestations),
		}
	}
	return map[string]any{
		"status": "INCOMPLETE", "is_compliant": false, "attestations_statuses": mockAttestationStatuses(template.Trail.Attestations),
		"artifacts_statuses": artifacts,
	}
}

func mockAttestationStatuses(attestations []mockTemplateAttestation) []map[string]any {
	statuses := make([]map[string]any, 0, len(attestations))
	for _, attestation := range attestations {
		statuses = append(statuses, map[string]any{
			"attestation_name": attestation.Name, "attestation_type": attestation.Type, "status": "MISSING",
		})
	}
	return statuses
}

func (mock *kosliMock) getTrail(w http.ResponseWriter, r *http.Request) {
	flow := mockResourceKey{org: r.PathValue("org"), name: r.PathValue("flow")}
	name := r.PathValue("name")
	trail := mock.trails[mockTrailKey{flow: mock.flows[flow], name: name}]
	if trail == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Trail with name '%s' does not exist for Organization '%s' and Flow '%s'", name, flow.org, flow.name))
		return
	}
	mockJSON(w, http.StatusOK, trail)
}

func (mock *kosliMock) listTrails(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	trails := make([]*mockTrail, 0)
	for key, trail := range mock.trails {
		if key.flow.org == r.PathValue("org") && mock.trailMatches(key, query) {
			trails = append(trails, trail)
		}
	}
	mockSort(trails, func(trail *mockTrail) string { return trail.Name }, "asc")
	mockListJSON(w, r, trails)
}

func (mock *kosliMock) trailMatches(key mockTrailKey, query url.Values) bool {
	if flow := query.Get("flow"); flow != "" && mock.flows[mockResourceKey{org: key.flow.org, name: flow}] != key.flow {
		return false
	}
	if tag, value, exists := strings.Cut(query.Get("flow_tag"), "="); exists && key.flow.Tags[tag] != value {
		return false
	}
	fingerprint := query.Get("fingerprint")
	return fingerprint == "" || mock.trailHasArtifact(key, fingerprint)
}
