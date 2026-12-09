package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kosli-dev/cli/internal/jira"
)

type jiraLookupSummary struct {
	found              int
	unconfirmedIDs     []string
	unconfirmedReasons []string
	issueLog           string
}

func (o *attestJiraOptions) lookupJiraIssues(config *jira.JiraConfig, issueIDs []string) (jiraLookupSummary, error) {
	var summary jiraLookupSummary
	for _, issueID := range issueIDs {
		result, err := config.GetJiraIssueInfo(issueID, o.issueFields, logger)
		if err != nil {
			return jiraLookupSummary{}, err
		}
		o.payload.JiraResults = append(o.payload.JiraResults, result)
		summary.record(issueID, result)
	}
	return summary, nil
}

func (summary *jiraLookupSummary) record(issueID string, result *jira.JiraIssueInfo) {
	switch result.LookupStatus {
	case jira.IssueFound:
		summary.found++
	case jira.LookupUnverified:
		summary.unconfirmedIDs = append(summary.unconfirmedIDs, issueID)
		// Many issues in a run can share the same cause. Report each reason once.
		if !slices.Contains(summary.unconfirmedReasons, result.LookupReason) {
			summary.unconfirmedReasons = append(summary.unconfirmedReasons, result.LookupReason)
		}
	case jira.IssueMissing:
		// Counted as neither found nor unconfirmed.
	}
	summary.issueLog += fmt.Sprintf("\n\t%s: %s", result.IssueID, jiraIssueLogLine(result))
}

func (summary jiraLookupSummary) warnUnconfirmed() {
	if len(summary.unconfirmedIDs) > 0 {
		logger.Warn("%s", jiraUnconfirmedWarning(summary.unconfirmedIDs, summary.unconfirmedReasons))
	}
}

func (summary jiraLookupSummary) assertFailures(enabled bool, search jiraIssueSearch) []error {
	if !enabled {
		return nil
	}
	if len(search.ids) == 0 {
		return []error{fmt.Errorf("no Jira references are found in %s", search.source)}
	}
	if summary.found == len(search.ids) {
		return nil
	}

	// Prefix reasons so they don't read like additional entries in the issue list.
	var reasonLog strings.Builder
	for _, reason := range summary.unconfirmedReasons {
		reasonLog.WriteString("\n\treason: ")
		reasonLog.WriteString(reason)
	}
	unconfirmed := len(summary.unconfirmedIDs)
	missing := len(search.ids) - summary.found - unconfirmed
	return []error{fmt.Errorf("%s from references found in %s%s%s",
		jiraAssertHeadline(missing, unconfirmed), search.source, summary.issueLog, reasonLog.String())}
}

// jiraAssertHeadline names what went wrong in the first line of an --assert failure. A
// lookup Jira never answered is not evidence of a missing issue; when every lookup was
// answered the wording is unchanged.
func jiraAssertHeadline(missing, unconfirmed int) string {
	switch {
	case unconfirmed == 0:
		return "missing Jira issues"
	case missing == 0:
		return "unconfirmed Jira issues"
	default:
		return "missing or unconfirmed Jira issues"
	}
}

// jiraUnconfirmedWarning builds the one warning covering every lookup Jira did not answer.
// The cause is run-level - an expired token, an unreachable host - so warning per issue would
// repeat one sentence per issue key.
func jiraUnconfirmedWarning(issueIDs, reasons []string) string {
	return fmt.Sprintf("could not confirm %s in Jira: %s. Unconfirmed issues are counted as not found in the attestation.",
		strings.Join(issueIDs, ", "), strings.Join(reasons, "; "))
}

// jiraIssueLogLine describes one lookup for the per-issue list in the log and the --assert
// error. An unanswered lookup reads as not confirmed but still counts as not found
// everywhere else, so compliance and the --assert exit code are unchanged.
func jiraIssueLogLine(result *jira.JiraIssueInfo) string {
	switch result.LookupStatus {
	case jira.IssueFound:
		return "issue found"
	case jira.LookupUnverified:
		return "issue not confirmed"
	default:
		return "issue not found"
	}
}
