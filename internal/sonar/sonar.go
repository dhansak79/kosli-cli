package sonar

import (
	"fmt"
	"net/http"
	"net/url"

	log "github.com/kosli-dev/cli/internal/logger"
)

// SonarConfig specifies the scan to attest and its lookup settings.
type SonarConfig struct {
	APIToken    string
	WorkingDir  string
	CETaskURL   string
	Revision    string
	ProjectKey  string
	ServerURL   string
	PullRequest string
	Branch      string
	MaxWait     int
}

// Structs to build the JSON for our attestation payload
type SonarResults struct {
	ServerUrl   string       `json:"serverUrl"`
	TaskID      string       `json:"taskId"`
	Status      string       `json:"status"`
	AnalysedAt  string       `json:"analysedAt"`
	Revision    string       `json:"revision"`
	Project     Project      `json:"project"`
	Branch      *Branch      `json:"branch,omitempty"`
	PullRequest string       `json:"pullRequest,omitempty"`
	QualityGate *QualityGate `json:"qualityGate,omitempty"`
}

type Project struct {
	Key  string `json:"key"`
	Name string `json:"name,omitempty"`
	Url  string `json:"url"`
}

type Branch struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type scanLookup struct {
	client  *http.Client
	logger  *log.Logger
	project *Project
	result  *SonarResults
}

func (sc *SonarConfig) GetSonarResults(logger *log.Logger) (*SonarResults, error) {
	if sc.APIToken == "" {
		return nil, fmt.Errorf("API token must be given to retrieve data from SonarQube")
	}

	// Authenticate via Bearer (SonarQube Cloud and Server >= 10.0), transparently
	// falling back to Basic for a self-hosted Server < 10.0 that rejects Bearer tokens.
	lookup := scanLookup{
		client:  newAuthedClient(sc.APIToken, schemeAuto),
		logger:  logger,
		project: &Project{},
		result:  &SonarResults{PullRequest: sc.PullRequest},
	}

	analysisID, err := lookup.findAnalysis(sc)
	if err != nil {
		return nil, err
	}
	if err := lookup.loadPullRequest(sc); err != nil {
		return nil, err
	}

	qualityGate, err := lookup.loadQualityGate(analysisID)
	if err != nil {
		return nil, err
	}
	lookup.result.Project = *lookup.project
	lookup.result.QualityGate = qualityGate
	return lookup.result, nil
}

func sonarURL(serverURL, apiPath string, params url.Values) (string, error) {
	u, err := url.Parse(serverURL)
	if err != nil {
		return "", err
	}
	u = u.JoinPath(apiPath)
	u.RawQuery = params.Encode()
	return u.String(), nil
}

// Struct for error messages from sonar APIs
type Error struct {
	Msg string `json:"msg"`
}
