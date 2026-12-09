package main

import (
	"fmt"
	"strings"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/kosli-dev/cli/internal/jira"
)

type jiraIssueSearch struct {
	ids    []string
	source string
}

// jiraSearchCommit reads the original commit text even if some fields are
// redacted from the commit info submitted in the attestation.
func (o *attestJiraOptions) jiraSearchCommit() (*gitview.CommitInfo, error) {
	view, err := gitview.New(o.srcRepoRoot)
	if err != nil {
		return nil, err
	}
	return view.GetCommitInfoFromCommitSHA(o.payload.Commit.Sha1, true, []string{})
}

func (o *attestJiraOptions) searchJiraIssues(commitInfo *gitview.CommitInfo) jiraIssueSearch {
	if key := gitview.NormalizeTrailerKey(o.trailerKey); key != "" {
		return o.searchJiraTrailer(commitInfo, key)
	}

	text := jiraSearchText(commitInfo, o.secondarySource, o.ignoreBranchMatch)
	issueIDs := jira.FindJiraIssueKeys(text, o.projectKeys)
	logger.Debug("Checked for Jira issue references in Git commit %s on branch %s commit message:\n%s", commitInfo.Sha1, commitInfo.Branch, commitInfo.Message)
	return jiraIssueSearch{ids: issueIDs, source: "commit message or branch name"}
}

type jiraTrailerMatch struct {
	key    string
	values []string
	ids    []string
}

func (o *attestJiraOptions) searchJiraTrailer(commitInfo *gitview.CommitInfo, key string) jiraIssueSearch {
	if o.ignoreBranchMatch {
		logger.Warn("--ignore-branch-match has no effect when --jira-trailer is set")
	}
	values := gitview.GetTrailerValues(commitInfo.Message, key)
	ids := jira.FindJiraIssueKeys(strings.Join(values, "\n"), o.projectKeys)
	logger.Debug("Checked for Jira issue references in trailer '%s' of Git commit %s: %v", key, commitInfo.Sha1, values)
	o.warnJiraTrailerMatch(commitInfo.Message, jiraTrailerMatch{key: key, values: values, ids: ids})
	return jiraIssueSearch{ids: ids, source: fmt.Sprintf("trailer '%s'", key)}
}

func (o *attestJiraOptions) warnJiraTrailerMatch(message string, match jiraTrailerMatch) {
	switch {
	case !gitview.TrailerKeyExists(message, match.key):
		warnMissingJiraTrailer(message, match.key)
	case len(match.values) == 0:
		logger.Warn("trailer '%s' was found but had no value", match.key)
	case len(match.ids) > 0:
		return
	case len(o.projectKeys) > 0:
		logger.Warn("trailer '%s' values %v did not match project filter %v", match.key, match.values, o.projectKeys)
	default:
		logger.Warn("trailer '%s' values %v did not contain valid Jira issue keys", match.key, match.values)
	}
}

func warnMissingJiraTrailer(message, key string) {
	if gitview.TrailerKeyExistsAnywhere(message, key) {
		logger.Warn("a '%s' line was found outside the last block of the commit message and was ignored", key)
		return
	}
	logger.Warn("trailer '%s' was not found in the commit message", key)
}

// jiraSearchText joins the texts that are searched for Jira issue keys: the commit
// message, the branch name unless ignoreBranchMatch is set, and the secondary source
// when one is given.
func jiraSearchText(commitInfo *gitview.CommitInfo, secondarySource string, ignoreBranchMatch bool) string {
	searchTexts := []string{commitInfo.Message}
	if !ignoreBranchMatch {
		searchTexts = append(searchTexts, commitInfo.Branch)
	}
	if secondarySource != "" {
		searchTexts = append(searchTexts, secondarySource)
	}
	return strings.Join(searchTexts, "\n")
}
