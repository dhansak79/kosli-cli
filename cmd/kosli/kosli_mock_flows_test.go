package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const mockResourceNamePattern = `^[a-zA-Z0-9][a-zA-Z0-9\.\-_~]*$`

var mockResourceName = regexp.MustCompile(mockResourceNamePattern)

type mockFlow struct {
	Name             string            `json:"name"`
	Description      string            `json:"description"`
	Template         string            `json:"template"`
	LastDeploymentAt *int64            `json:"last_deployment_at"`
	Tags             map[string]string `json:"tags,omitempty"`
	archived         bool
	org              string
}

func (mock *kosliMock) registerFlows(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v2/flows/{org}", mock.listFlows)
	mux.HandleFunc("GET /api/v2/flows/{org}/{name}", mock.getFlow)
	mux.HandleFunc("PUT /api/v2/flows/{org}", mock.putFlow)
	mux.HandleFunc("PUT /api/v2/flows/{org}/template_file", mock.putFlow)
	mux.HandleFunc("PUT /api/v2/flows/{org}/{name}/archive", mock.archiveFlow)
	mux.HandleFunc("PUT /api/v2/flows/{org}/{name}/rename", mock.renameFlow)
}

func (mock *kosliMock) putFlow(w http.ResponseWriter, r *http.Request) {
	flow, err := readMockFlow(r)
	if err != nil {
		mockError(w, http.StatusUnprocessableEntity, "Input payload validation failed: "+err.Error())
		return
	}
	if !mockResourceName.MatchString(flow.Name) {
		mockInvalidName(w, "name", flow.Name, mockResourceNamePattern)
		return
	}
	flow.org = r.PathValue("org")
	key := mockResourceKey{org: flow.org, name: flow.Name}
	status := http.StatusCreated
	if existing := mock.flows[key]; existing != nil && existing.Name == key.name {
		status = http.StatusOK
		flow.Tags = existing.Tags
		*existing = flow
	} else {
		mock.flows[key] = &flow
	}
	mockJSON(w, status, flow)
}

func readMockFlow(r *http.Request) (mockFlow, error) {
	var payload struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Template    []string `json:"template"`
	}
	if !strings.HasSuffix(r.URL.Path, "/template_file") {
		err := json.NewDecoder(r.Body).Decode(&payload)
		return mockFlow{Name: payload.Name, Description: payload.Description, Template: strings.Join(payload.Template, " ")}, err
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return mockFlow{}, err
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	if err := json.Unmarshal([]byte(r.FormValue("data_json")), &payload); err != nil {
		return mockFlow{}, err
	}
	template, err := readMockTemplate(r)
	return mockFlow{Name: payload.Name, Description: payload.Description, Template: template}, err
}

func readMockTemplate(r *http.Request) (string, error) {
	file, _, err := r.FormFile("template_file")
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	var template struct {
		Version int `yaml:"version"`
		Trail   struct {
			Attestations []struct{ Type string } `yaml:"attestations"`
		} `yaml:"trail"`
	}
	if err := yaml.Unmarshal(data, &template); err != nil {
		return "", err
	}
	if template.Version != 1 {
		return "", fmt.Errorf("expected template version 1")
	}
	for _, attestation := range template.Trail.Attestations {
		switch attestation.Type {
		case "generic", "decision":
		default:
			return "", fmt.Errorf("unsupported attestation type %q", attestation.Type)
		}
	}
	return string(data), nil
}

func (mock *kosliMock) listFlows(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	search := query.Get("search_by_name")
	ignoreCase := query.Get("case_sensitive") == "false"
	flows := make([]*mockFlow, 0)
	for key, flow := range mock.flows {
		if !key.isCurrent(r, flow.Name) || flow.archived {
			continue
		}
		if mockSearchMatches(flow.Name, search, ignoreCase) {
			flows = append(flows, flow)
		}
	}
	mockSort(flows, func(flow *mockFlow) string { return flow.Name }, "asc")
	mockListJSON(w, r, flows)
}

func mockSearchMatches(name, query string, ignoreCase bool) bool {
	if ignoreCase {
		return strings.Contains(strings.ToLower(name), strings.ToLower(query))
	}
	return strings.Contains(name, query)
}

func mockListJSON[T any](w http.ResponseWriter, r *http.Request, items []T) {
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("per_page"))
	if limit <= 0 {
		mockJSON(w, http.StatusOK, items)
		return
	}
	page, _ := strconv.Atoi(query.Get("page"))
	page = max(page, 1)
	items, pages := mockPage(items, page, limit)
	mockJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"pagination": map[string]int{
			"page": page, "page_count": pages, "total": len(items),
		},
	})
}

func (mock *kosliMock) getFlow(w http.ResponseWriter, r *http.Request) {
	if flow := mock.findFlow(w, r); flow != nil {
		mockJSON(w, http.StatusOK, flow)
	}
}

func (mock *kosliMock) archiveFlow(w http.ResponseWriter, r *http.Request) {
	if flow := mock.findFlow(w, r); flow != nil {
		flow.archived = true
		mockJSON(w, http.StatusOK, flow)
	}
}

func (mock *kosliMock) renameFlow(w http.ResponseWriter, r *http.Request) {
	flow := mock.findFlow(w, r)
	if flow == nil {
		return
	}
	name, ok := mockRename(w, r, mockResourceName)
	if !ok {
		return
	}
	destination := mockResourceKey{org: flow.org, name: name}
	if occupied := mock.flows[destination]; occupied != nil && occupied != flow {
		mockError(w, http.StatusConflict, fmt.Sprintf("Flow named '%s' already exists for organization '%s'", name, flow.org))
		return
	}
	flow.Name = name
	mock.flows[destination] = flow
	mockJSON(w, http.StatusOK, flow)
}

func (mock *kosliMock) findFlow(w http.ResponseWriter, r *http.Request) *mockFlow {
	key := mockKey(r)
	flow := mock.flows[key]
	if flow == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Flow named '%s' does not exist for organization '%s'", key.name, key.org))
	}
	return flow
}

func mockInvalidName(w http.ResponseWriter, field, name, pattern string) {
	mockJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"message": "Input payload validation failed",
		"errors":  map[string]string{field: fmt.Sprintf("String should match pattern '%s' [input: %s]", pattern, name)},
	})
}
