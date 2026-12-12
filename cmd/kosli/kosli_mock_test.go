package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"

	log "github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/requests"
)

func runWithMutationKosliMock(run func() int) int {
	if os.Getenv("KOSLI_MUTATION_CI") != "true" {
		return run()
	}

	// Each Gremlins subprocess gets a fresh fixture on its own loopback port.
	server := httptest.NewServer(newKosliMock())
	defer server.Close()
	address := server.Listener.Addr().String()
	installKosliMockTransport(kosliClient, address)
	createClient := newKosliClient
	newKosliClient = func(proxy string, retries int, debug bool, logger *log.Logger) (*requests.Client, error) {
		client, err := createClient(proxy, retries, debug, logger)
		if err == nil {
			installKosliMockTransport(client, address)
		}
		return client, err
	}
	return run()
}

func installKosliMockTransport(client *requests.Client, address string) {
	client.HttpClient.Transport = &kosliMockTransport{address: address, next: client.HttpClient.Transport}
}

// Keep the fixture URL in command output and leave unrelated HTTP fixtures alone.
type kosliMockTransport struct {
	address string
	next    http.RoundTripper
}

func (mock *kosliMockTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme == "http" && request.URL.Host == "localhost:8001" {
		request = request.Clone(request.Context())
		request.URL.Host = mock.address
	}
	return mock.next.RoundTrip(request)
}

type kosliMock struct {
	artifactSequence int
	policies         map[mockResourceKey]*mockPolicy
	attestationTypes map[mockResourceKey]*mockAttestationType
	trails           map[mockTrailKey]*mockTrail
	artifacts        map[mockArtifactKey]mockArtifact
	flows            map[mockResourceKey]*mockFlow
	environments     map[mockResourceKey]*mockEnvironment
	controls         map[mockResourceKey]*mockControl
}

type mockResourceKey struct {
	org  string
	name string
}

func (key mockResourceKey) isCurrent(r *http.Request, currentName string) bool {
	return key.org == r.PathValue("org") && key.name == currentName
}

func mockKey(r *http.Request) mockResourceKey {
	return mockResourceKey{org: r.PathValue("org"), name: r.PathValue("name")}
}

func newKosliMock() http.Handler {
	mock := &kosliMock{
		policies:         make(map[mockResourceKey]*mockPolicy),
		attestationTypes: make(map[mockResourceKey]*mockAttestationType),
		trails:           make(map[mockTrailKey]*mockTrail),
		artifacts:        make(map[mockArtifactKey]mockArtifact),
		flows:            make(map[mockResourceKey]*mockFlow),
		environments:     make(map[mockResourceKey]*mockEnvironment),
		controls:         make(map[mockResourceKey]*mockControl),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, "OK")
	})
	mock.registerFlows(mux)
	mock.registerEnvironments(mux)
	mock.registerControls(mux)
	mock.registerTrails(mux)
	mock.registerArtifacts(mux)
	mock.registerSnapshots(mux)
	mock.registerPolicies(mux)
	mock.registerAttestationTypes(mux)
	mux.HandleFunc("PUT /api/v2/user/{org}", setMockDefaultOrg)
	mux.HandleFunc("PATCH /api/v2/tags/{org}/{resource}/{name}", mock.tagResource)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mockError(w, http.StatusNotImplemented, fmt.Sprintf("Kosli fixture does not implement %s %s", r.Method, r.URL.Path))
	})
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		mux.ServeHTTP(w, r)
	})
}

func mockJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func mockError(w http.ResponseWriter, status int, message string) {
	mockJSON(w, status, map[string]string{"message": message})
}

func mockPage[T any](items []T, page, limit int) ([]T, int) {
	pages := len(items) / limit
	if len(items)%limit > 0 {
		pages++
	}
	if page > pages {
		return items[:0], pages
	}
	start := (page - 1) * limit
	return items[start : start+min(limit, len(items)-start)], pages
}

func mockNamedPage[T any](w http.ResponseWriter, r *http.Request, key string, items []T) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	page, limit = max(page, 1), max(limit, 1)
	data, pages := mockPage(items, page, limit)
	mockJSON(w, http.StatusOK, map[string]any{
		key: data, "page": page, "per_page": limit, "total_pages": pages, "total_count": len(items),
	})
}

// The default organization command uses the seeded test account.
func setMockDefaultOrg(w http.ResponseWriter, r *http.Request) {
	org := r.PathValue("org")
	switch org {
	case "docs-cmd-test-user", "docs-cmd-test-user-shared":
		mockJSON(w, http.StatusOK, map[string]string{"default_org": org})
	default:
		mockError(w, http.StatusForbidden, "Access denied to "+r.URL.Path)
	}
}
