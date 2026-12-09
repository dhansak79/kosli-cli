package main

import (
	"io"
	"strings"

	"github.com/kosli-dev/cli/internal/jira"
	"github.com/spf13/cobra"
)

type JiraAttestationPayload struct {
	*CommonAttestationPayload
	JiraResults []*jira.JiraIssueInfo `json:"jira_results"`
}

type attestJiraOptions struct {
	*CommonAttestationOptions
	baseURL           string
	username          string
	apiToken          string
	pat               string
	projectKeys       []string
	issueFields       string
	secondarySource   string
	trailerKey        string
	ignoreBranchMatch bool
	assert            bool
	payload           JiraAttestationPayload
}

func newAttestJiraCmd(out io.Writer) *cobra.Command {
	o := &attestJiraOptions{
		CommonAttestationOptions: &CommonAttestationOptions{
			fingerprintOptions: &fingerprintOptions{},
		},
		payload: JiraAttestationPayload{
			CommonAttestationPayload: &CommonAttestationPayload{},
		},
	}
	cmd := &cobra.Command{
		// Args:    cobra.MaximumNArgs(1), // See CustomMaximumNArgs() below
		Use:     "jira [IMAGE-NAME | FILE-PATH | DIR-PATH]",
		Short:   attestJiraShortDesc,
		Long:    attestJiraLongDesc,
		Example: attestJiraExample,
		PreRunE: o.validateJiraCommand,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(args)
		},
	}

	ci := WhichCI()
	addAttestationFlags(cmd, o.CommonAttestationOptions, o.payload.CommonAttestationPayload, ci)
	cmd.Flags().StringVar(&o.baseURL, "jira-base-url", "", jiraBaseUrlFlag)
	cmd.Flags().StringVar(&o.username, "jira-username", "", jiraUsernameFlag)
	cmd.Flags().StringVar(&o.apiToken, "jira-api-token", "", jiraAPITokenFlag)
	cmd.Flags().StringVar(&o.pat, "jira-pat", "", jiraPATFlag)
	cmd.Flags().StringSliceVar(&o.projectKeys, "jira-project-key", []string{}, jiraProjectKeyFlag)
	cmd.Flags().StringVar(&o.issueFields, "jira-issue-fields", "", jiraIssueFieldFlag)
	cmd.Flags().StringVar(&o.secondarySource, "jira-secondary-source", "", jiraSecondarySourceFlag)
	cmd.Flags().StringVar(&o.trailerKey, "jira-trailer", "", jiraTrailerFlag)
	cmd.Flags().BoolVar(&o.ignoreBranchMatch, "ignore-branch-match", false, ignoreBranchMatchFlag)
	cmd.Flags().BoolVar(&o.assert, "assert", false, attestationAssertFlag)

	err := RequireFlags(cmd, []string{"flow", "trail", "name", "commit", "jira-base-url"})
	if err != nil {
		logger.Error("failed to configure required flags: %v", err)
	}

	return cmd
}

func (o *attestJiraOptions) run(args []string) error {
	o.commitRequiredFor = "search for Jira issue keys"
	if err := o.CommonAttestationOptions.run(args, o.payload.CommonAttestationPayload); err != nil {
		return err
	}

	o.baseURL = strings.TrimSuffix(o.baseURL, "/")
	config := jira.NewJiraConfig(o.baseURL, o.username, o.apiToken, o.pat)
	o.payload.JiraResults = []*jira.JiraIssueInfo{}

	if err := o.validateJiraProjectKeys(); err != nil {
		return err
	}
	commitInfo, err := o.jiraSearchCommit()
	if err != nil {
		return err
	}
	search := o.searchJiraIssues(commitInfo)
	logger.Debug("the following Jira references are found: %v", search.ids)

	summary, err := o.lookupJiraIssues(config, search.ids)
	if err != nil {
		return err
	}
	summary.warnUnconfirmed()
	return newAttestationSubmitter().submit(attestationSubmission{
		flow:           o.flowName,
		trail:          o.trailName,
		slug:           "jira",
		label:          "jira",
		payload:        o.payload,
		attachments:    o.attachments,
		assertFailures: summary.assertFailures(o.assert, search),
	})
}
