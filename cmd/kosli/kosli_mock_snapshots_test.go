package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

type mockSnapshot struct {
	Index     int                    `json:"index"`
	From      int64                  `json:"from"`
	To        int64                  `json:"to"`
	Duration  int64                  `json:"duration"`
	Type      string                 `json:"type"`
	Compliant bool                   `json:"compliant"`
	Artifacts []mockSnapshotArtifact `json:"artifacts"`
}

type mockSnapshotArtifact struct {
	Name              string         `json:"name"`
	Fingerprint       string         `json:"fingerprint"`
	CreationTimestamp []int64        `json:"creationTimestamp"`
	Annotation        map[string]int `json:"annotation"`
}

func (mock *kosliMock) registerSnapshots(mux *http.ServeMux) {
	mux.HandleFunc("PUT /api/v2/environments/{org}/{name}/report/{type}", mock.reportSnapshot)
	mux.HandleFunc("GET /api/v2/snapshots/{org}/{name}", mock.listSnapshots)
	mux.HandleFunc("GET /api/v2/snapshots/{org}/{name}/{selector}", mock.getSnapshot)
}

func (mock *kosliMock) reportSnapshot(w http.ResponseWriter, r *http.Request) {
	env := mock.findEnvironment(w, r)
	if env == nil {
		return
	}
	if env.Type != r.PathValue("type") {
		mockError(w, http.StatusUnprocessableEntity, "Snapshot type does not match environment type")
		return
	}
	artifacts, err := readMockSnapshotArtifacts(r)
	if err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	index := len(env.snapshots) + 1
	timestamp := int64(mockTimestamp + index)
	if index > 1 {
		previous := &env.snapshots[index-2]
		previous.To, previous.Duration = timestamp, timestamp-previous.From
	}
	env.snapshots = append(env.snapshots, mockSnapshot{Index: index, From: timestamp, Type: env.Type, Artifacts: artifacts})
	mockJSON(w, http.StatusOK, env.snapshots[index-1])
}

func readMockSnapshotArtifacts(r *http.Request) ([]mockSnapshotArtifact, error) {
	var report struct {
		Artifacts []struct {
			Digests   map[string]string `json:"digests"`
			CreatedAt int64             `json:"creationTimestamp"`
		} `json:"artifacts"`
	}
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		return nil, err
	}
	if report.Artifacts == nil {
		return nil, fmt.Errorf("Snapshot artifacts are required")
	}
	artifacts := make([]mockSnapshotArtifact, 0, len(report.Artifacts))
	for _, item := range report.Artifacts {
		for _, name := range slices.Sorted(maps.Keys(item.Digests)) {
			fingerprint := item.Digests[name]
			if !mockSHA256.MatchString(fingerprint) {
				return nil, fmt.Errorf("Invalid snapshot artifact fingerprint %q", fingerprint)
			}
			artifacts = append(artifacts, mockSnapshotArtifact{
				Name: name, Fingerprint: fingerprint, CreationTimestamp: []int64{item.CreatedAt},
				Annotation: map[string]int{"now": 1},
			})
		}
	}
	return artifacts, nil
}

func (mock *kosliMock) listSnapshots(w http.ResponseWriter, r *http.Request) {
	env := mock.findEnvironment(w, r)
	if env == nil {
		return
	}
	query := r.URL.Query()
	snapshots := append([]mockSnapshot{}, env.snapshots...)
	snapshots = restrictMockSnapshotInterval(snapshots, query.Get("interval"))
	if query.Get("reverse") != "true" {
		slices.Reverse(snapshots)
	}
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("per_page"))
	snapshots, _ = mockPage(snapshots, max(page, 1), max(limit, 1))
	mockJSON(w, http.StatusOK, snapshots)
}

func restrictMockSnapshotInterval(snapshots []mockSnapshot, interval string) []mockSnapshot {
	if len(snapshots) == 0 || interval == "" {
		return snapshots
	}
	if interval == "NOW" {
		return snapshots[len(snapshots)-1:]
	}
	start, end, ok := strings.Cut(interval, "..")
	if !ok {
		return snapshots
	}
	from, _ := strconv.Atoi(start)
	to, _ := strconv.Atoi(end)
	return snapshots[min(max(from-1, 0), len(snapshots)):min(max(to, from-1, 0), len(snapshots))]
}

func (mock *kosliMock) getSnapshot(w http.ResponseWriter, r *http.Request) {
	env := mock.findEnvironment(w, r)
	if env == nil {
		return
	}
	selector := r.PathValue("selector")
	index := mockSnapshotIndex(env.snapshots, selector)
	if index < 1 || index > len(env.snapshots) {
		if selector == "-1" {
			selector = "#-1"
		}
		mockError(w, http.StatusNotFound, fmt.Sprintf("Org: '%s'. Snapshot '%s%s' resolves to '%s#%d'. len(snapshots) == %d. Indexes are 1-based",
			r.PathValue("org"), env.Name, selector, env.Name, index, len(env.snapshots)))
		return
	}
	mockJSON(w, http.StatusOK, env.snapshots[index-1])
}

func mockSnapshotIndex(snapshots []mockSnapshot, selector string) int {
	switch {
	case selector == "-1":
		return len(snapshots)
	case strings.HasPrefix(selector, "~"):
		offset, _ := strconv.Atoi(selector[1:])
		return len(snapshots) - offset
	case strings.HasPrefix(selector, "@{") && strings.HasSuffix(selector, "}"):
		at, err := time.Parse("2006-01-02T15:04:05", selector[2:len(selector)-1])
		if err != nil {
			return 0
		}
		for i := len(snapshots) - 1; i >= 0; i-- {
			if snapshots[i].From <= at.Unix() {
				return i + 1
			}
		}
		return 0
	default:
		index, _ := strconv.Atoi(strings.TrimPrefix(selector, "#"))
		return index
	}
}
