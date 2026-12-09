package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/kosli-dev/cli/internal/gitview"
	"github.com/spf13/cobra"
)

func (o *attestJiraOptions) validateJiraCommand(cmd *cobra.Command, args []string) error {
	if err := CustomMaximumNArgs(1, args); err != nil {
		return err
	}
	if err := RequireGlobalFlags(global, []string{"Org", "ApiToken"}); err != nil {
		return errorBeforePrintingUsageUnlessLogin(cmd, err)
	}
	if err := validateJiraFlagPairs(cmd); err != nil {
		return err
	}
	if err := o.validateJiraTrailerFlag(cmd); err != nil {
		return err
	}
	if err := ValidateSliceValues(o.redactedCommitInfo, allowedCommitRedactionValues); err != nil {
		return fmt.Errorf("%s for --redact-commit-info", err.Error())
	}
	if err := o.fingerprintOptions.validateAttestationArtifactArg(args, o.payload.ArtifactFingerprint); err != nil {
		return ErrorBeforePrintingUsage(cmd, err.Error())
	}
	return ValidateRegistryFlags(cmd, o.fingerprintOptions)
}

func validateJiraFlagPairs(cmd *cobra.Command) error {
	for _, pair := range []struct {
		flags      flagNames
		atLeastOne bool
	}{
		{flags: flagNames{"fingerprint", "artifact-type"}},
		{flags: flagNames{"jira-pat", "jira-api-token"}, atLeastOne: true},
		{flags: flagNames{"jira-pat", "jira-username"}, atLeastOne: true},
		{flags: flagNames{"jira-trailer", "jira-secondary-source"}},
	} {
		if err := MuXRequiredFlags(cmd, pair.flags, pair.atLeastOne); err != nil {
			return err
		}
	}
	return nil
}

func (o *attestJiraOptions) validateJiraTrailerFlag(cmd *cobra.Command) error {
	if !cmd.Flags().Changed("jira-trailer") {
		return nil
	}
	normalizedKey := gitview.NormalizeTrailerKey(o.trailerKey)
	switch {
	case normalizedKey == "":
		return emptyFlagValueError("jira-trailer")
	case strings.Contains(normalizedKey, ":"), strings.IndexFunc(normalizedKey, unicode.IsSpace) >= 0:
		return fmt.Errorf("flag '--jira-trailer' is not a valid trailer key: trailer keys cannot contain colons or whitespace")
	}
	return nil
}

// jiraProjectKeyRegexp is compiled once, so validateJiraProjectKeys does not re-compile a
// constant pattern on every invocation.
//
// According to Jira documentation https://confluence.atlassian.com/adminjiraserver/changing-the-project-key-format-938847081.html
// the Jira project key has to start with a capital letter and can then have capital letters numbers and underscore.
// But Jira itself will accept lower case letters when searching a repository for matching branches and commits.
var jiraProjectKeyRegexp = regexp.MustCompile("^[A-Za-z][A-Za-z0-9_]{1,9}$")

// normaliseJiraProjectKeys trims each project key in place. cobra splits a comma-separated
// list with encoding/csv, which does not trim, so --jira-project-key "ABC, DEF" arrives as
// {"ABC", " DEF"} and the untrimmed fragment fails validation. Normalising means a single
// canonical key reaches both the validation below and jira.FindJiraIssueKeys, rather than
// each trimming separately and having to agree.
func (o *attestJiraOptions) normaliseJiraProjectKeys() {
	for i, projectKey := range o.projectKeys {
		o.projectKeys[i] = strings.TrimSpace(projectKey)
	}
}

// validateJiraProjectKeys normalises the keys first, so that a caller cannot reach the
// validation without it and get the untrimmed keys rejected.
//
// Keys are reported with %q, because a key that is only whitespace normalises to "" and %v
// renders that as nothing at all, leaving an error naming no key.
func (o *attestJiraOptions) validateJiraProjectKeys() error {
	o.normaliseJiraProjectKeys()
	invalidKeys := []string{}
	for _, projectKey := range o.projectKeys {
		isValid := jiraProjectKeyRegexp.MatchString(projectKey)
		if !isValid {
			invalidKeys = append(invalidKeys, projectKey)
		}
	}
	if len(invalidKeys) > 0 {
		return fmt.Errorf("invalid Jira project keys: %q", invalidKeys)
	}
	return nil
}
