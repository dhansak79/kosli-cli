package sonar

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type QualityGate struct {
	Status     string      `json:"status"`
	Conditions []Condition `json:"conditions"`
}

type Condition struct {
	Metric         string `json:"metric"`
	ErrorThreshold string `json:"errorThreshold"`
	Operator       string `json:"operator"`
	Value          string `json:"value,omitempty"`
	Status         string `json:"status"`
}

// These are the structs for the response from the qualitygates/project_status API
type QualityGateResponse struct {
	ProjectStatus ProjectStatus `json:"projectStatus"`
	Errors        []Error       `json:"errors,omitempty"`
}

type ProjectStatus struct {
	Status     string       `json:"status"`
	Conditions []Conditions `json:"conditions"`
}

type Conditions struct {
	Status         string `json:"status"`
	MetricKey      string `json:"metricKey"`
	Comparator     string `json:"comparator"`
	ErrorThreshold string `json:"errorThreshold"`
	ActualValue    string `json:"actualValue"`
}

func (lookup *scanLookup) loadQualityGate(analysisID string) (*QualityGate, error) {
	gate, err := lookup.readQualityGate(analysisID)
	if err != nil {
		return nil, err
	}
	if lookup.gateIsBranchLatest(analysisID) {
		if err := lookup.verifyLatestBranchGate(); err != nil {
			return nil, err
		}
	}
	return gate, nil
}

func (lookup *scanLookup) readQualityGate(analysisID string) (*QualityGate, error) {
	endpoint, err := sonarURL(lookup.result.ServerUrl, "api/qualitygates/project_status", lookup.gateParams(analysisID))
	if err != nil {
		return nil, err
	}
	response, err := lookup.client.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	var data QualityGateResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return nil, sonarResponseError(response.StatusCode)
	}
	// Bad task or analysis IDs are normally caught before requesting the gate.
	if data.Errors != nil {
		return nil, fmt.Errorf("SonarQube error: %s", data.Errors[0].Msg)
	}
	return data.ProjectStatus.qualityGate(), nil
}

func (lookup *scanLookup) gateParams(analysisID string) url.Values {
	if lookup.result.PullRequest != "" {
		return url.Values{"projectKey": {lookup.project.Key}, "pullRequest": {lookup.result.PullRequest}}
	}
	if lookup.gateIsBranchLatest(analysisID) {
		return url.Values{"projectKey": {lookup.project.Key}, "branch": {lookup.result.Branch.Name}}
	}
	return url.Values{"analysisId": {analysisID}}
}

// gateIsBranchLatest reports whether the quality gate can only be read as the
// branch's latest. Only a short-lived branch is found without an analysis ID.
func (lookup *scanLookup) gateIsBranchLatest(analysisID string) bool {
	return analysisID == "" && lookup.result.Branch != nil
}

func (status ProjectStatus) qualityGate() *QualityGate {
	// The server expects an empty array when the gate has no conditions.
	conditions := make([]Condition, 0, len(status.Conditions))
	for _, condition := range status.Conditions {
		conditions = append(conditions, Condition{
			Metric:         condition.MetricKey,
			ErrorThreshold: condition.ErrorThreshold,
			Operator:       condition.Comparator,
			Value:          condition.ActualValue,
			Status:         condition.Status,
		})
	}
	return &QualityGate{Status: status.Status, Conditions: conditions}
}
