package sonar

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	log "github.com/kosli-dev/cli/internal/logger"
)

// These are the structs for the response from the project_analyses/search API
type ProjectAnalyses struct {
	Analyses []Analysis `json:"analyses"`
	Errors   []Error    `json:"errors,omitempty"`
}

type Analysis struct {
	Key      string `json:"key"`
	Date     string `json:"date"`
	Revision string `json:"revision"`
}

func GetProjectAnalysisFromRevision(client *http.Client, result *SonarResults, project *Project, logger *log.Logger) (string, error) {
	lookup := scanLookup{client: client, result: result, project: project, logger: logger}
	return lookup.analysisForRevision()
}

func (lookup *scanLookup) analysisForRevision() (string, error) {
	response, err := lookup.searchAnalyses()
	if err != nil {
		return "", err
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			lookup.logger.Warn("failed to close project analyses response body: %v", err)
		}
	}()

	data, err := decodeAnalyses(response)
	if err != nil {
		return "", err
	}
	revision := lookup.result.Revision
	if data.Errors != nil {
		sonarErr := fmt.Errorf("SonarQube error: %s", data.Errors[0].Msg)
		return "", lookup.shortLivedBranchAnalysis(sonarErr, isOfRevision(lookup.project, revision))
	}

	var analysisID string
	for _, analysis := range data.Analyses {
		if analysis.Revision == revision {
			lookup.result.AnalysedAt = analysis.Date
			analysisID = analysis.Key
			break
		}
	}
	if lookup.result.AnalysedAt == "" {
		return "", lookup.revisionNotFound()
	}
	return analysisID, nil
}

func (lookup *scanLookup) revisionNotFound() error {
	scope := "only the project's main branch was searched, because no --sonar-branch was given"
	advice := "Check the revision is correct, and pass --sonar-branch if the scan ran on another branch."
	if branch := lookup.result.Branch; branch != nil && branch.Name != "" {
		scope = fmt.Sprintf("branch %s was searched", branch.Name)
		advice = "Check the revision and the branch are correct. Only the most recent analyses are searched, so an older scan may not be listed."
	}
	return fmt.Errorf("analysis for revision %s of project %s not found: %s. %s \nThe scan may still be being processed by SonarQube, try again later.\n Otherwise if you are attesting an older scan, the snapshot may also have been deleted by SonarQube", lookup.result.Revision, lookup.project.Key, scope, advice)
}

func GetProjectAnalysisFromAnalysisID(client *http.Client, result *SonarResults, project *Project, analysisID string) error {
	lookup := scanLookup{client: client, result: result, project: project}
	return lookup.readProjectAnalysis(analysisID)
}

func (lookup *scanLookup) readProjectAnalysis(analysisID string) error {
	response, err := lookup.searchAnalyses()
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	data, err := decodeAnalyses(response)
	if err != nil {
		return err
	}
	if data.Errors != nil {
		sonarErr := fmt.Errorf("SonarQube error: %s", data.Errors[0].Msg)
		return lookup.shortLivedBranchAnalysis(sonarErr, lookup.isOfLatestTask)
	}

	for _, analysis := range data.Analyses {
		if analysis.Key == analysisID {
			lookup.result.AnalysedAt = analysis.Date
			lookup.result.Revision = analysis.Revision
			break
		}
	}
	if lookup.result.AnalysedAt == "" {
		return fmt.Errorf("analysis with ID %s not found on %s. Snapshot may have been deleted by SonarQube", analysisID, lookup.result.ServerUrl)
	}
	return nil
}

func (lookup *scanLookup) searchAnalyses() (*http.Response, error) {
	endpoint, err := lookup.analysesSearchURL()
	if err != nil {
		return nil, err
	}
	return lookup.client.Get(endpoint)
}

func decodeAnalyses(response *http.Response) (*ProjectAnalyses, error) {
	data := &ProjectAnalyses{}
	if err := json.NewDecoder(response.Body).Decode(data); err != nil {
		return nil, sonarResponseError(response.StatusCode)
	}
	return data, nil
}

// analysesSearchURL scopes the search to the branch when we know it; SonarQube
// otherwise searches only the project's main branch (#861, #1116). ps is SonarQube's
// maximum: the endpoint returns the 100 newest analyses by default, which can leave
// an older revision unmatched, and we search these results by revision.
func (lookup *scanLookup) analysesSearchURL() (string, error) {
	params := url.Values{"project": {lookup.project.Key}, "ps": {"500"}}
	if lookup.result.Branch != nil && lookup.result.Branch.Name != "" {
		params.Set("branch", lookup.result.Branch.Name)
	}
	return sonarURL(lookup.result.ServerUrl, "api/project_analyses/search", params)
}
