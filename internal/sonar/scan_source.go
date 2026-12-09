package sonar

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	log "github.com/kosli-dev/cli/internal/logger"
)

func (lookup *scanLookup) findAnalysis(config *SonarConfig) (string, error) {
	// report-task.txt supplies the server, dashboard and CE task URLs when present.
	err := config.readFile(lookup.project, lookup.result, lookup.logger)
	if err == nil {
		return lookup.findTaskAnalysis(config)
	}
	if config.CETaskURL != "" {
		// A directly supplied CE task URL provides the server URL without report-task.txt.
		parsedURL, parseErr := url.Parse(config.CETaskURL)
		if parseErr != nil {
			return "", fmt.Errorf("failed to parse CE task URL: %s", parseErr)
		}
		lookup.result.ServerUrl = fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)
		return lookup.findTaskAnalysis(config)
	}
	return lookup.findConfiguredAnalysis(config, err)
}

func (lookup *scanLookup) findConfiguredAnalysis(config *SonarConfig, reportErr error) (string, error) {
	// The project key plus revision or PR ID is enough when report-task.txt is unavailable.
	if !config.hasProjectScan() {
		return "", fmt.Errorf("%s. Alternatively provide the project key and either revision or pull-request ID for the scan to attest", reportErr)
	}

	lookup.project.Key = config.ProjectKey
	lookup.result.ServerUrl = config.ServerURL
	lookup.result.Revision = config.Revision
	// Without a CE task, the branch comes from the user. PR scans are separate (#1116).
	if config.Branch != "" && config.PullRequest == "" {
		lookup.result.Branch = &Branch{Name: config.Branch}
	}

	dashboard, err := sonarURL(lookup.result.ServerUrl, "dashboard", url.Values{"id": {lookup.project.Key}})
	if err != nil {
		return "", err
	}
	lookup.project.Url = dashboard

	analysisID, err := lookup.findConfiguredRevision()
	if err != nil {
		return "", err
	}
	return analysisID, lookup.findTaskID(analysisID)
}

func (config *SonarConfig) hasProjectScan() bool {
	return config.ProjectKey != "" && (config.Revision != "" || config.PullRequest != "")
}

func (lookup *scanLookup) findConfiguredRevision() (string, error) {
	if lookup.result.PullRequest != "" {
		return "", nil
	}
	return lookup.analysisForRevision()
}

func (lookup *scanLookup) findTaskAnalysis(config *SonarConfig) (string, error) {
	if config.CETaskURL == "" {
		return "", nil
	}
	analysisID, err := lookup.readCETask(config)
	if err != nil {
		return "", err
	}
	// PR metadata comes from the dedicated pull request lookup.
	if lookup.result.PullRequest != "" {
		return analysisID, nil
	}
	return analysisID, lookup.readProjectAnalysis(analysisID)
}

func (sc *SonarConfig) readFile(project *Project, results *SonarResults, logger *log.Logger) error {
	metadata, err := os.Open(filepath.Join(sc.WorkingDir, "report-task.txt"))
	if err != nil {
		return fmt.Errorf("%s. Check your working directory is set correctly", err)
	}
	defer func() {
		if err := metadata.Close(); err != nil {
			// Log warning for cleanup error
			logger.Warn("failed to close metadata file: %v", err)
		}
	}()

	scanner := bufio.NewScanner(metadata)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "serverUrl=") {
			results.ServerUrl = strings.TrimPrefix(line, "serverUrl=")
			continue
		}
		if strings.HasPrefix(line, "dashboardUrl=") {
			project.Url = strings.TrimPrefix(line, "dashboardUrl=")
			continue
		}
		if strings.HasPrefix(line, "ceTaskUrl=") {
			sc.CETaskURL = strings.TrimPrefix(line, "ceTaskUrl=")
			continue
		}
	}
	return nil
}
