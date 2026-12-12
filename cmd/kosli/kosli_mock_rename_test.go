package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKosliMockFlowRenamePreservesArtifactsAndTrails(t *testing.T) {
	const flows = "/api/v2/flows/example"
	const artifacts = "/api/v2/artifacts/example"
	payload := fmt.Sprintf(`{"filename":"package","fingerprint":%q,"trail_name":"build"}`, file1Fingerprint)
	checkMockRequests(t, []mockRequest{
		{http.MethodPut, flows, `{"name":"old","description":"original flow"}`, http.StatusCreated, ""},
		{http.MethodPut, flows, `{"name":"occupied","description":"existing flow"}`, http.StatusCreated, ""},
		{http.MethodPost, artifacts + "/old", payload, http.StatusCreated, ""},
		{http.MethodPut, flows + "/old/rename", `{"new_name":"occupied"}`, http.StatusConflict, "already exists"},
		{http.MethodGet, flows + "/occupied", "", http.StatusOK, `"description":"existing flow"`},
		{http.MethodGet, flows + "/old", "", http.StatusOK, `"description":"original flow"`},
		{http.MethodPut, flows + "/old/rename", `{"new_name":"new"}`, http.StatusOK, `"name":"new"`},
		{http.MethodPut, flows + "/new/rename", `{"new_name":"new"}`, http.StatusOK, `"name":"new"`},
		{http.MethodGet, artifacts + "/new/fingerprint/" + file1Fingerprint, "", http.StatusOK, `"filename":"package"`},
		{http.MethodGet, artifacts + "/old/fingerprint/" + file1Fingerprint, "", http.StatusOK, `"flow_name":"new"`},
		{http.MethodGet, artifacts + "?flow_name=new", "", http.StatusOK, `"flow_name":"new"`},
		{http.MethodGet, "/api/v2/trails/example/new/build", "", http.StatusOK, `"name":"build"`},
	})
}

func TestKosliMockEnvironmentRenameRejectsAnOccupiedName(t *testing.T) {
	const envs = "/api/v2/environments/example"
	checkMockRequests(t, []mockRequest{
		{http.MethodPut, envs, `{"name":"old","type":"server"}`, http.StatusOK, ""},
		{http.MethodPut, envs, `{"name":"occupied","type":"docker"}`, http.StatusOK, ""},
		{http.MethodPut, envs + "/old/rename", `{"new_name":"occupied"}`, http.StatusConflict, "already exists"},
		{http.MethodGet, envs + "/occupied", "", http.StatusOK, `"type":"docker"`},
		{http.MethodGet, envs + "/old", "", http.StatusOK, `"type":"server"`},
		{http.MethodPut, envs + "/old/rename", `{"new_name":"new"}`, http.StatusOK, `"name":"new"`},
		{http.MethodPut, envs + "/new/rename", `{"new_name":"new"}`, http.StatusOK, `"name":"new"`},
	})
}

type mockRequest struct {
	method, path, payload string
	status                int
	bodyContains          string
}

func checkMockRequests(t *testing.T, requests []mockRequest) {
	t.Helper()
	server := newKosliMock()
	for _, request := range requests {
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(request.method, request.path, strings.NewReader(request.payload)))
		require.Equalf(t, request.status, response.Code, "%s %s returned %s", request.method, request.path, response.Body)
		require.Containsf(t, response.Body.String(), request.bodyContains, "%s %s", request.method, request.path)
	}
}
