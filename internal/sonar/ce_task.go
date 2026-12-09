package sonar

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	log "github.com/kosli-dev/cli/internal/logger"
)

// These are the structs for the response from the ceTaskURL
type TaskResponse struct {
	Task   Task    `json:"task"`
	Errors []Error `json:"errors,omitempty"`
}
type Task struct {
	TaskID        string `json:"id"`
	ComponentName string `json:"componentName"`
	ComponentKey  string `json:"componentKey"`
	AnalysisID    string `json:"analysisId"`
	Status        string `json:"status"`
	Branch        string `json:"branch"`
	BranchType    string `json:"branchType"`
	PullRequest   string `json:"pullRequest"`
}

type ActivityResponse struct {
	Tasks []Task `json:"tasks"`
}

// ComponentTasksResponse is the response from the ce/component API
type ComponentTasksResponse struct {
	Queue   []Task  `json:"queue"`
	Current Task    `json:"current"`
	Errors  []Error `json:"errors,omitempty"`
}

func (lookup *scanLookup) readCETask(config *SonarConfig) (string, error) {
	task, err := lookup.waitForCETask(config)
	if err != nil {
		return "", err
	}

	lookup.project.Key = task.ComponentKey
	lookup.applyTask(task)
	if task.AnalysisID == "" {
		return "", fmt.Errorf("analysis ID not found on %s. The scan results are not yet available, likely due to: \n1. Your project being particularly large and the scan taking time to process, or \n2. SonarQube experiencing delays in processing scans. \nTry rerunning the command with the --max-wait flag", lookup.result.ServerUrl)
	}
	if lookup.project.Url == "" {
		lookup.project.Url, err = sonarURL(lookup.result.ServerUrl, "dashboard", url.Values{"id": {lookup.project.Key}})
		if err != nil {
			return "", err
		}
	}
	lookup.applyTaskBranch(task)
	return task.AnalysisID, nil
}

func (lookup *scanLookup) waitForCETask(config *SonarConfig) (Task, error) {
	request, err := http.NewRequest(http.MethodGet, config.CETaskURL, nil)
	if err != nil {
		return Task{}, err
	}

	wait := ceTaskWait{delay: 1}
	var data TaskResponse
	for wait.elapsed < config.MaxWait {
		if err := lookup.pollCETask(request, &data); err != nil {
			return Task{}, err
		}
		if !data.Task.isWaiting() {
			break
		}
		wait.sleep(config.MaxWait, lookup.logger)
	}

	if wait.elapsed != 0 {
		lookup.logger.Info("Waited for %d seconds for SonarQube scan to be processed. %d retries.\n", wait.elapsed, wait.retries)
	}
	return data.Task, nil
}

func (lookup *scanLookup) pollCETask(request *http.Request, data *TaskResponse) error {
	response, err := lookup.client.Do(request)
	if err != nil {
		return err
	}
	if err := json.NewDecoder(response.Body).Decode(data); err != nil {
		_ = response.Body.Close()
		return sonarResponseError(response.StatusCode)
	}
	// A task can be missing when SonarQube is down or an older scan was deleted.
	if data.Errors != nil {
		_ = response.Body.Close()
		return fmt.Errorf("%s on %s. \nSonarQube may be experiencing problems, please check https://status.sonarqube.com/ and try again later. \nOtherwise if you are attesting an older scan, the snapshot may have been deleted by SonarQube", data.Errors[0].Msg, lookup.result.ServerUrl)
	}
	if err := response.Body.Close(); err != nil {
		lookup.logger.Warn("failed to close task response body: %v", err)
	}
	return nil
}

func (task Task) isWaiting() bool {
	return task.Status == "PENDING" || task.Status == "IN_PROGRESS"
}

type ceTaskWait struct {
	delay   int
	elapsed int
	retries int
}

func (wait *ceTaskWait) sleep(maxWait int, logger *log.Logger) {
	// Cap the next sleep to the remaining --max-wait budget.
	wait.delay = min(wait.delay, maxWait-wait.elapsed)
	logger.Info("retry %d: waiting %ds for SonarQube scan to be processed...", wait.retries+1, wait.delay)
	time.Sleep(time.Duration(wait.delay) * time.Second)

	// After five minutes, slow the growth of the retry interval.
	nextDelay := wait.delay * 2
	if wait.elapsed > 300 {
		nextDelay = wait.delay + 300
	}
	wait.elapsed += wait.delay
	wait.retries++
	wait.delay = nextDelay
}

func (lookup *scanLookup) applyTask(task Task) {
	lookup.project.Name = task.ComponentName
	lookup.result.TaskID = task.TaskID
	lookup.result.Status = task.Status
}

func (lookup *scanLookup) applyTaskBranch(task Task) {
	switch {
	case task.PullRequest != "":
		lookup.result.PullRequest = task.PullRequest
		lookup.result.Branch = nil
	case task.Branch != "":
		lookup.result.Branch = &Branch{Name: task.Branch, Type: task.BranchType}
	default:
		lookup.result.Branch = nil
	}
}

func (lookup *scanLookup) findTaskID(analysisID string) error {
	endpoint, err := sonarURL(lookup.result.ServerUrl, "api/ce/activity", url.Values{"component": {lookup.project.Key}})
	if err != nil {
		return err
	}
	response, err := lookup.client.Get(endpoint)
	if err != nil {
		return err
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			lookup.logger.Warn("failed to close CE activity response body: %v", err)
		}
	}()

	var data ActivityResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return sonarResponseError(response.StatusCode)
	}

	for _, task := range data.Tasks {
		if lookup.matchesTask(task, analysisID) {
			lookup.applyTask(task)
			lookup.applyTaskBranch(task)
			break
		}
	}
	return nil
}

func (lookup *scanLookup) matchesTask(task Task, analysisID string) bool {
	if analysisID != "" {
		return task.AnalysisID == analysisID
	}
	return lookup.result.PullRequest != "" && task.PullRequest == lookup.result.PullRequest
}

// isLatestTaskOfProject reports whether the CE task is the project's last finished
// task, on any branch or pull request, with none of its branch in progress. SonarQube
// saves a scan's analysis before it records the task as finished, so a task in
// progress may already have replaced the branch's latest analysis. Unlike
// api/ce/activity, api/ce/component needs only Browse permission.
func (lookup *scanLookup) isLatestTaskOfProject() (bool, error) {
	componentURL, err := sonarURL(lookup.result.ServerUrl, "api/ce/component", url.Values{"component": {lookup.project.Key}})
	if err != nil {
		return false, err
	}
	componentResponse, err := lookup.client.Get(componentURL)
	if err != nil {
		return false, err
	}
	defer func() { _ = componentResponse.Body.Close() }()

	componentData := &ComponentTasksResponse{}
	if err := json.NewDecoder(componentResponse.Body).Decode(componentData); err != nil {
		return false, sonarResponseError(componentResponse.StatusCode)
	}
	if componentData.Errors != nil {
		return false, fmt.Errorf("SonarQube error: %s", componentData.Errors[0].Msg)
	}
	for _, task := range componentData.Queue {
		if task.canReplaceBranchAnalysis(lookup.result.Branch.Name) {
			return false, nil
		}
	}
	return componentData.Current.TaskID == lookup.result.TaskID, nil
}

func (task Task) canReplaceBranchAnalysis(branch string) bool {
	if task.Status == "PENDING" || task.PullRequest != "" {
		return false
	}
	return task.Branch == "" || task.Branch == branch
}
