package sonar

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// These are the structs for the response from the project_branches/list API
type BranchesResponse struct {
	Branches []BranchInfo `json:"branches"`
}

type BranchInfo struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	AnalysisDate string   `json:"analysisDate"`
	Commit       PRCommit `json:"commit"`
}

// shortLivedBranchAnalysis takes the revision and date of the analysis being attested
// from a SonarCloud short-lived branch, whose analyses api/project_analyses/search
// refuses. api/project_branches/list gives only the branch's latest analysis, so
// isAttested decides whether that is the one being attested. It returns fallbackErr,
// SonarQube's own error, when the branch cannot be looked up or is not a listed
// short-lived branch.
func (lookup *scanLookup) shortLivedBranchAnalysis(fallbackErr error, isAttested func(BranchInfo) error) error {
	if lookup.result.Branch == nil {
		return fallbackErr
	}
	branch, err := lookup.listedShortLivedBranch()
	if err != nil || branch == nil {
		return fallbackErr
	}
	if branch.Commit.SHA == "" {
		return fmt.Errorf("branch %s of project %s is short-lived on SonarQube Cloud and has no analysis yet.\nThe scan may still be being processed by SonarQube, try again later", branch.Name, lookup.project.Key)
	}
	if err := isAttested(*branch); err != nil {
		return err
	}
	lookup.result.Revision = branch.Commit.SHA
	lookup.result.AnalysedAt = branch.AnalysisDate
	lookup.result.Branch.Type = branch.Type
	return nil
}

// listedShortLivedBranch returns the branch from api/project_branches/list when
// SonarCloud lists it as short-lived, and nil when it does not.
func (lookup *scanLookup) listedShortLivedBranch() (*BranchInfo, error) {
	branchesURL, err := sonarURL(lookup.result.ServerUrl, "api/project_branches/list", url.Values{"project": {lookup.project.Key}})
	if err != nil {
		return nil, err
	}
	branchesResponse, err := lookup.client.Get(branchesURL)
	if err != nil {
		return nil, err
	}
	defer func() { _ = branchesResponse.Body.Close() }()

	branchesData := &BranchesResponse{}
	if branchesResponse.StatusCode/100 != 2 || json.NewDecoder(branchesResponse.Body).Decode(branchesData) != nil {
		return nil, sonarResponseError(branchesResponse.StatusCode)
	}
	for _, branch := range branchesData.Branches {
		if branch.Name == lookup.result.Branch.Name && branch.Type == "SHORT" {
			return &branch, nil
		}
	}
	return nil, nil
}

// isOfRevision accepts the branch's latest analysis when it is of revision. SonarCloud
// keeps only that analysis, so any other revision's is gone or not processed yet.
func isOfRevision(project *Project, revision string) func(BranchInfo) error {
	return func(branch BranchInfo) error {
		if branch.Commit.SHA == revision {
			return nil
		}
		return fmt.Errorf("analysis for revision %s of project %s not found: branch %s is short-lived on SonarQube Cloud, which keeps only its latest analysis, and that is of revision %s.\nThe scan for your revision may still be being processed by SonarQube, try again later.\nOtherwise check the revision is correct, or analyse the branch as long-lived: SonarQube Cloud decides this from the branch name when the branch is first analysed", revision, project.Key, branch.Name, branch.Commit.SHA)
	}
}

// isOfLatestTask accepts the branch's latest analysis when it is the CE task's, that
// is when no later task of the project has started. It is checked after the branch
// listing, so that a task finishing in between is caught.
func (lookup *scanLookup) isOfLatestTask(branch BranchInfo) error {
	isLatest, err := lookup.isLatestTaskOfProject()
	if err != nil || isLatest {
		return err
	}
	return fmt.Errorf("could not find the revision of the scan in task %s: branch %s of project %s is short-lived on SonarQube Cloud, which gives only the revision of its latest analysis, and another task of the project finished after this one, or another scan of the branch is still being processed.\nAttest the scan with --sonar-project-key and --sonar-revision instead, without report-task.txt or --sonar-ce-task-url", lookup.result.TaskID, branch.Name, lookup.project.Key)
}

func (lookup *scanLookup) verifyLatestBranchGate() error {
	// A short-lived branch's gate is its latest, so a push processed since the
	// revision was matched would have replaced it with the newer commit's.
	branch, err := lookup.listedShortLivedBranch()
	if err == nil && branch == nil {
		err = fmt.Errorf("the branch is no longer listed")
	}
	if err != nil {
		return fmt.Errorf("could not confirm that the latest analysis of short-lived branch %s of project %s is still of revision %s, so its quality gate may be of another commit: %w", lookup.result.Branch.Name, lookup.project.Key, lookup.result.Revision, err)
	}
	if branch.Commit.SHA != lookup.result.Revision {
		return fmt.Errorf("a newer analysis, of revision %s, replaced the analysis of revision %s on short-lived branch %s of project %s while it was being attested.\nSonarQube Cloud keeps only the latest analysis of a short-lived branch, so revision %s can no longer be attested", branch.Commit.SHA, lookup.result.Revision, branch.Name, lookup.project.Key, lookup.result.Revision)
	}
	return nil
}
