package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

const mockEnvironmentNamePattern = `^[a-zA-Z0-9][a-zA-Z0-9\.\-_]*$`

var mockEnvironmentName = regexp.MustCompile(mockEnvironmentNamePattern)

type mockEnvironment struct {
	Name                 string            `json:"name"`
	Type                 string            `json:"type"`
	Description          string            `json:"description"`
	IncludedEnvironments []string          `json:"included_environments,omitempty"`
	Tags                 map[string]string `json:"tags"`
	Archived             bool              `json:"archived"`
	snapshots            []mockSnapshot
}

func (mock *kosliMock) registerEnvironments(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v2/environments/{org}", mock.listEnvironments)
	mux.HandleFunc("GET /api/v2/environments/{org}/{name}", mock.getEnvironment)
	mux.HandleFunc("PUT /api/v2/environments/{org}", mock.putEnvironment)
	mux.HandleFunc("PUT /api/v2/environments/{org}/{name}/archive", mock.archiveEnvironment)
	mux.HandleFunc("PUT /api/v2/environments/{org}/{name}/rename", mock.renameEnvironment)
	mux.HandleFunc("PUT /api/v2/environments/{org}/{name}/join", mock.joinEnvironment)
}

func (mock *kosliMock) putEnvironment(w http.ResponseWriter, r *http.Request) {
	var env mockEnvironment
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !mockEnvironmentName.MatchString(env.Name) {
		mockInvalidName(w, "name", env.Name, mockEnvironmentNamePattern)
		return
	}
	switch env.Type {
	case "K8S", "ECS", "GKE", "s3", "lambda", "docker", "azure-apps", "cloud-run", "server", "logical":
	default:
		mockError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Input payload validation failed: unknown environment type %q", env.Type))
		return
	}
	key := mockResourceKey{org: r.PathValue("org"), name: env.Name}
	if existing := mock.environments[key]; existing != nil {
		env.Tags = maps.Clone(existing.Tags)
		env.snapshots = existing.snapshots
	}
	mock.environments[key] = &env
	mockJSON(w, http.StatusOK, env)
}

func (mock *kosliMock) findEnvironment(w http.ResponseWriter, r *http.Request) *mockEnvironment {
	key := mockKey(r)
	env := mock.environments[key]
	if env == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Environment named '%s' does not exist for organization '%s'", key.name, key.org))
	}
	return env
}

func (mock *kosliMock) getEnvironment(w http.ResponseWriter, r *http.Request) {
	if env := mock.findEnvironment(w, r); env != nil {
		mockJSON(w, http.StatusOK, env)
	}
}

func (mock *kosliMock) archiveEnvironment(w http.ResponseWriter, r *http.Request) {
	if env := mock.findEnvironment(w, r); env != nil {
		env.Archived = true
		mockJSON(w, http.StatusOK, env)
	}
}

func (mock *kosliMock) renameEnvironment(w http.ResponseWriter, r *http.Request) {
	env := mock.findEnvironment(w, r)
	if env == nil {
		return
	}
	name, ok := mockRename(w, r, mockEnvironmentName)
	if !ok {
		return
	}
	destination := mockResourceKey{org: r.PathValue("org"), name: name}
	if occupied := mock.environments[destination]; occupied != nil && occupied != env {
		mockError(w, http.StatusConflict, fmt.Sprintf("Environment named '%s' already exists for organization '%s'", name, destination.org))
		return
	}
	env.Name = name
	mock.environments[destination] = env
	mockJSON(w, http.StatusOK, env)
}

func (mock *kosliMock) listEnvironments(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if sort := query.Get("sort"); sort != "" && sort != "name" {
		mockError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Unknown environment sort field %q", sort))
		return
	}
	envs := make([]*mockEnvironment, 0)
	for key, env := range mock.environments {
		if key.isCurrent(r, env.Name) && env.matches(query) {
			envs = append(envs, env)
		}
	}
	mockSort(envs, func(env *mockEnvironment) string { return env.Name }, query.Get("sort_direction"))
	if query.Get("per_page") == "" {
		mockJSON(w, http.StatusOK, envs)
		return
	}
	mockNamedPage(w, r, "environments", envs)
}

func (env *mockEnvironment) matches(query url.Values) bool {
	if env.Archived || !mockSearchMatches(env.Name, query.Get("name"), true) {
		return false
	}
	if types := query["type"]; len(types) > 0 && !slices.Contains(types, env.Type) {
		return false
	}
	return mockMatchesTags(env.Tags, query["tag"])
}

func mockSort[T any](items []T, name func(T) string, direction string) {
	slices.SortFunc(items, func(a, b T) int { return strings.Compare(name(a), name(b)) })
	if direction == "desc" {
		slices.Reverse(items)
	}
}

func (mock *kosliMock) joinEnvironment(w http.ResponseWriter, r *http.Request) {
	env := mock.findEnvironment(w, r)
	if env == nil {
		return
	}
	var payload struct {
		Physical string `json:"physical_env_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	physical := mock.environments[mockResourceKey{org: r.PathValue("org"), name: payload.Physical}]
	if env.Type != "logical" || !physical.isPhysical() {
		mockError(w, http.StatusUnprocessableEntity, "Expected a logical environment and an existing physical environment")
		return
	}
	if !slices.Contains(env.IncludedEnvironments, payload.Physical) {
		env.IncludedEnvironments = append(env.IncludedEnvironments, payload.Physical)
	}
	mockJSON(w, http.StatusOK, env)
}

func (env *mockEnvironment) isPhysical() bool {
	return env != nil && env.Type != "logical"
}
