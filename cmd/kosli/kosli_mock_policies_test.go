package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gopkg.in/yaml.v3"
)

type mockPolicy struct {
	Name          string              `json:"name"`
	Description   string              `json:"description"`
	CreatedAt     int64               `json:"created_at"`
	ConsumingEnvs []string            `json:"consuming_envs"`
	Versions      []mockPolicyVersion `json:"versions"`
}

type mockPolicyVersion struct {
	YAML string `json:"policy_yaml"`
}

func (mock *kosliMock) registerPolicies(mux *http.ServeMux) {
	mux.HandleFunc("PUT /api/v2/policies/{org}", mock.putPolicy)
	mux.HandleFunc("GET /api/v2/policies/{org}", mock.listPolicies)
	mux.HandleFunc("GET /api/v2/policies/{org}/{name}", mock.getPolicy)
}

func (mock *kosliMock) putPolicy(w http.ResponseWriter, r *http.Request) {
	policy, err := readMockPolicy(r)
	if err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !mockResourceName.MatchString(policy.Name) {
		mockInvalidName(w, "name", policy.Name, mockResourceNamePattern)
		return
	}
	key := mockResourceKey{org: r.PathValue("org"), name: policy.Name}
	status := http.StatusCreated
	if previous := mock.policies[key]; previous != nil {
		policy.Versions = append(previous.Versions, policy.Versions...)
		status = http.StatusOK
	}
	mock.policies[key] = &policy
	mockJSON(w, status, policy)
}

func readMockPolicy(r *http.Request) (mockPolicy, error) {
	policy := mockPolicy{CreatedAt: mockTimestamp, ConsumingEnvs: []string{}}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return policy, err
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	if err := json.Unmarshal([]byte(r.FormValue("payload")), &policy); err != nil {
		return policy, err
	}
	file, _, err := r.FormFile("policy_file")
	if err != nil {
		return policy, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(file)
	if err != nil {
		return policy, err
	}
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return policy, err
	}
	policy.Versions = []mockPolicyVersion{{YAML: string(data)}}
	return policy, nil
}

func (mock *kosliMock) listPolicies(w http.ResponseWriter, r *http.Request) {
	policies := make([]*mockPolicy, 0)
	for key, policy := range mock.policies {
		if key.org == r.PathValue("org") {
			policies = append(policies, policy)
		}
	}
	mockSort(policies, func(policy *mockPolicy) string { return policy.Name }, "asc")
	mockJSON(w, http.StatusOK, policies)
}

func (mock *kosliMock) getPolicy(w http.ResponseWriter, r *http.Request) {
	key := mockKey(r)
	policy := mock.policies[key]
	if policy == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Policy '%s' does not exist in organization '%s'", key.name, key.org))
		return
	}
	mockJSON(w, http.StatusOK, policy)
}
