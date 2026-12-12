package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func (mock *kosliMock) artifactState(trail mockTrailKey) string {
	status := mockMissingAttestations(mock.flows[trail.flow].Template)
	if len(status) == 0 {
		return "COMPLIANT"
	}
	if len(status["attestations_statuses"].([]map[string]any)) == 0 &&
		len(status["artifacts_statuses"].(map[string]any)) == 0 {
		return "COMPLIANT"
	}
	return "INCOMPLETE"
}

type mockArtifactLookup struct {
	kind, identity, trail string
}

func (mock *kosliMock) lookupArtifact(w http.ResponseWriter, r *http.Request) {
	flow := mockResourceKey{org: r.PathValue("org"), name: r.PathValue("flow")}
	lookup := mockArtifactLookup{
		kind: r.PathValue("kind"), identity: r.PathValue("identity"), trail: r.URL.Query().Get("trail"),
	}
	if lookup.identity == "latest_commit" {
		mock.latestArtifactCommit(w, flow, lookup.kind)
		return
	}

	artifacts := make([]map[string]any, 0)
	for key, artifact := range mock.artifacts {
		if key.trail.flow == flow && artifact.matchesIdentity(lookup) {
			artifacts = append(artifacts, artifact.response(flow))
		}
	}
	if len(artifacts) == 0 {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Artifact with %s '%s' does not exist in flow '%s' belonging to organization '%s'",
			lookup.kind, lookup.identity, flow.name, flow.org))
		return
	}
	mockSort(artifacts, mockArtifactURL, "asc")
	if lookup.kind == "fingerprint" {
		mockJSON(w, http.StatusOK, artifacts[0])
		return
	}
	mockJSON(w, http.StatusOK, artifacts)
}

func (artifact mockArtifact) matchesIdentity(lookup mockArtifactLookup) bool {
	if lookup.trail != "" && lookup.trail != artifact.TrailName {
		return false
	}
	switch lookup.kind {
	case "fingerprint":
		return artifact.Fingerprint == lookup.identity
	case "commit_sha":
		return artifact.Commit == lookup.identity
	default:
		return false
	}
}

func (mock *kosliMock) latestArtifactCommit(w http.ResponseWriter, flow mockResourceKey, fingerprint string) {
	var latest mockArtifact
	for key, artifact := range mock.artifacts {
		if key.trail.flow != flow || artifact.Fingerprint != fingerprint {
			continue
		}
		if artifact.sequence > latest.sequence {
			latest = artifact
		}
	}
	var commit any
	if latest.Commit != "" {
		commit = latest.Commit
	}
	mockJSON(w, http.StatusOK, map[string]any{"latest_commit": commit})
}

func (mock *kosliMock) listArtifacts(w http.ResponseWriter, r *http.Request) {
	org := r.PathValue("org")
	query := r.URL.Query()
	if !mock.validateArtifactFilters(w, org, query) {
		return
	}
	artifacts := mock.selectArtifacts(org, query)
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("per_page"))
	artifacts, _ = mockPage(artifacts, max(page, 1), max(limit, 1))
	mockJSON(w, http.StatusOK, artifacts)
}

func (mock *kosliMock) validateArtifactFilters(w http.ResponseWriter, org string, query url.Values) bool {
	flow := query.Get("flow_name")
	if flow != "" && mock.flows[mockResourceKey{org: org, name: flow}] == nil {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Flow named '%s' does not exist for organization '%s'", flow, org))
		return false
	}
	if repo := query.Get("repo_name"); repo != "" && !mock.hasArtifactRepo(org, repo) {
		mockError(w, http.StatusNotFound, fmt.Sprintf("Repo '%s' not found", repo))
		return false
	}
	return true
}

func (mock *kosliMock) hasArtifactRepo(org, repo string) bool {
	for key, artifact := range mock.artifacts {
		if key.trail.flow.org == org && artifact.RepoInfo.Name == repo {
			return true
		}
	}
	return false
}

func (mock *kosliMock) selectArtifacts(org string, query url.Values) []map[string]any {
	artifacts := make([]map[string]any, 0)
	for key, artifact := range mock.artifacts {
		if key.trail.flow.org == org && artifact.matchesFilters(key.trail.flow.name, query) {
			artifacts = append(artifacts, artifact.response(key.trail.flow))
		}
	}
	mockSort(artifacts, mockArtifactURL, "asc")
	return artifacts
}

func mockArtifactURL(artifact map[string]any) string {
	return artifact["html_url"].(string)
}

func (artifact mockArtifact) matchesFilters(flow string, query url.Values) bool {
	if name := query.Get("flow_name"); name != "" && flow != name {
		return false
	}
	repo := query.Get("repo_name")
	return repo == "" || artifact.RepoInfo.Name == repo
}

func (artifact mockArtifact) response(flow mockResourceKey) map[string]any {
	href, _ := url.JoinPath(localHost, flow.org, "flows", flow.name, "artifacts", artifact.Fingerprint)
	return map[string]any{
		"filename": artifact.Filename, "flow_name": flow.name, "trail_name": artifact.TrailName,
		"template_reference_name": artifact.Name, "fingerprint": artifact.Fingerprint,
		"created_at": mockTimestamp, "git_commit": artifact.Commit, "commit_url": artifact.CommitURL,
		"build_url": artifact.BuildURL, "html_url": href + "?artifact_id=" + strconv.Itoa(artifact.sequence),
		"state": artifact.state, "history": []map[string]any{{"event": "cli reported", "timestamp": mockTimestamp}},
	}
}

func (mock *kosliMock) searchArtifacts(w http.ResponseWriter, r *http.Request) {
	identity, org := r.PathValue("identity"), r.PathValue("org")
	artifacts := make([]map[string]any, 0)
	fingerprints, commits := map[string]bool{}, map[string]bool{}
	for key, artifact := range mock.artifacts {
		if key.trail.flow.org != org {
			continue
		}
		if strings.HasPrefix(artifact.Fingerprint, identity) {
			fingerprints[artifact.Fingerprint] = true
		} else if strings.HasPrefix(artifact.Commit, identity) {
			commits[artifact.Commit] = true
		} else {
			continue
		}
		response := artifact.response(key.trail.flow)
		response["name"], response["flow"] = artifact.Filename, key.trail.flow.name
		response["has_provenance"], response["compliance_state"] = true, artifact.state
		artifacts = append(artifacts, response)
	}
	if len(artifacts) == 0 {
		mockError(w, http.StatusNotFound, fmt.Sprintf("No matches for '%s'.", identity))
		return
	}
	mockSort(artifacts, mockArtifactURL, "asc")
	mockJSON(w, http.StatusOK, map[string]any{
		"artifacts":   artifacts,
		"resolved_to": map[string]any{"fingerprints": map[string]int{"count": len(fingerprints)}, "commits": map[string]int{"count": len(commits)}},
	})
}
