package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type mockAttestationType struct {
	Name           string                       `json:"name"`
	Org            string                       `json:"org"`
	Description    string                       `json:"description,omitempty"`
	Archived       bool                         `json:"archived"`
	CreatedAt      int64                        `json:"created_at,omitempty"`
	LastModifiedAt int64                        `json:"last_modified_at,omitempty"`
	CreatedBy      string                       `json:"created_by,omitempty"`
	Versions       []mockAttestationTypeVersion `json:"versions"`
}

type mockAttestationTypeVersion struct {
	Version   int             `json:"version"`
	Timestamp int64           `json:"timestamp"`
	CreatedBy string          `json:"created_by"`
	Schema    map[string]any  `json:"type_schema,omitempty"`
	Evaluator json.RawMessage `json:"evaluator,omitempty"`
	Summary   json.RawMessage `json:"summary,omitempty"`
}

func (mock *kosliMock) registerAttestationTypes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v2/custom-attestation-types/{org}", mock.createAttestationType)
	mux.HandleFunc("GET /api/v2/custom-attestation-types/{org}", mock.listAttestationTypes)
	mux.HandleFunc("GET /api/v2/custom-attestation-types/{org}/{name}", mock.getAttestationType)
	mux.HandleFunc("PUT /api/v2/custom-attestation-types/{org}/{name}/archive", mock.archiveAttestationType)
}

func (mock *kosliMock) createAttestationType(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		mockAttestationTypeVersion
	}

	if err := r.ParseMultipartForm(1 << 20); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	if err := json.Unmarshal([]byte(r.FormValue("data_json")), &payload); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !mockResourceName.MatchString(payload.Name) {
		mockInvalidName(w, "name", payload.Name, mockResourceNamePattern)
		return
	}
	if err := readMockTypeSchema(r, &payload.mockAttestationTypeVersion); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	key := mockResourceKey{org: r.PathValue("org"), name: payload.Name}
	attestationType := mock.attestationTypes[key]
	if attestationType == nil {
		attestationType = &mockAttestationType{Name: key.name, Org: key.org, CreatedAt: mockTimestamp, CreatedBy: "docs-cmd-test-user"}
		mock.attestationTypes[key] = attestationType
	}
	attestationType.Description = payload.Description
	attestationType.LastModifiedAt = mockTimestamp
	version := payload.mockAttestationTypeVersion
	version.Version = len(attestationType.Versions) + 1
	version.Timestamp, version.CreatedBy = mockTimestamp, attestationType.CreatedBy
	attestationType.Versions = append(attestationType.Versions, version)
	mockJSON(w, http.StatusCreated, attestationType)
}

func readMockTypeSchema(r *http.Request, version *mockAttestationTypeVersion) error {
	if len(r.MultipartForm.File["type_schema"]) == 0 {
		return nil
	}
	file, _, err := r.FormFile("type_schema")
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	if err := json.NewDecoder(file).Decode(&version.Schema); err != nil {
		return err
	}
	if version.Schema == nil {
		return fmt.Errorf("Attestation type schema must be a JSON object")
	}
	if _, exists := version.Schema["additionalProperties"]; !exists {
		version.Schema["additionalProperties"] = true
	}
	return nil
}

func (mock *kosliMock) listAttestationTypes(w http.ResponseWriter, r *http.Request) {
	types := make([]*mockAttestationType, 0)
	for key, value := range mock.attestationTypes {
		if key.org == r.PathValue("org") && !value.Archived {
			types = append(types, value)
		}
	}
	mockSort(types, func(value *mockAttestationType) string { return value.Name }, "asc")
	mockJSON(w, http.StatusOK, types)
}

func (mock *kosliMock) findAttestationType(w http.ResponseWriter, r *http.Request) *mockAttestationType {
	key := mockKey(r)
	value := mock.attestationTypes[key]
	if value == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Custom attestation type '%s' does not exist for org '%s'", key.name, key.org))
	}
	return value
}

func (mock *kosliMock) getAttestationType(w http.ResponseWriter, r *http.Request) {
	value := mock.findAttestationType(w, r)
	if value == nil {
		return
	}
	if selected := r.URL.Query().Get("version"); selected != "" {
		version, _ := strconv.Atoi(selected)
		if version < 1 || version > len(value.Versions) {
			mockError(w, http.StatusNotFound, fmt.Sprintf("version %s does not exist for custom attestation type '%s'", selected, value.Name))
			return
		}
		filtered := mockAttestationType{
			Name: value.Name, Org: value.Org, Description: value.Description, Archived: value.Archived,
			Versions: value.Versions[version-1 : version],
		}
		value = &filtered
	}
	mockJSON(w, http.StatusOK, value)
}

func (mock *kosliMock) archiveAttestationType(w http.ResponseWriter, r *http.Request) {
	if value := mock.findAttestationType(w, r); value != nil {
		value.Archived = true
		mockJSON(w, http.StatusOK, value)
	}
}
