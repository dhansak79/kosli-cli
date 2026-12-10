package main

import (
	"io"
	"net/http"
	"net/url"

	"github.com/kosli-dev/cli/internal/docgen"
	"github.com/kosli-dev/cli/internal/output"
	"github.com/kosli-dev/cli/internal/requests"
	"github.com/spf13/cobra"
)

const assertArtifactShortDesc = `Assert the compliance status of an artifact in Kosli. ` +
	`
There are three ways to choose what to assert against:

1. Against an environment. When ^--environment^ is specified,
asserts against all policies currently attached to the given environment.
2. Against one or more policies. When ^--policy^ is specified,
asserts against all the given policies.
3. Against flow templates. When neither ^--environment^ nor ^--policy^
is specified, asserts against the template files of the flows the artifact
is found in.

^--environment^ and ^--policy^ are mutually exclusive.

^--flow^ can be combined with any of the above to narrow the lookup
to a specific flow. Without ^--flow^, all flows containing the artifact
(by fingerprint) are considered.
`

const assertArtifactLongDesc = assertArtifactShortDesc + `
Exits with zero code if the artifact has compliant status,
non-zero code if non-compliant status.

` + kosliIgnoreDesc

const assertArtifactExample = `
# assert that an artifact meets all compliance requirements for an environment
kosli assert artifact \
	--fingerprint 184c799cd551dd1d8d5c5f9a5d593b2e931f5e36122ee5c793c1d08a19839cc0 \
	--environment prod \
	--api-token yourAPIToken \
	--org yourOrgName 

# assert that an artifact meets a set of policies
kosli assert artifact \
	--fingerprint 184c799cd551dd1d8d5c5f9a5d593b2e931f5e36122ee5c793c1d08a19839cc0 \
	--policy has-approval,has-been-integration-tested \
	--api-token yourAPIToken \
	--org yourOrgName 

# fail if an artifact has a non-compliant status in a single flow (using the artifact fingerprint)
export KOSLI_FLOW=yourFlowName
kosli assert artifact \
	--fingerprint 184c799cd551dd1d8d5c5f9a5d593b2e931f5e36122ee5c793c1d08a19839cc0 \
	--flow yourFlowName \
	--api-token yourAPIToken \
	--org yourOrgName 

# fail if an artifact has a non-compliant status in any flow (using the artifact name and type)
unset KOSLI_FLOW
kosli assert artifact library/nginx:1.21 \
	--artifact-type docker \
	--api-token yourAPIToken \
	--org yourOrgName 
`

type assertArtifactOptions struct {
	fingerprintOptions *fingerprintOptions
	fingerprint        string // This is calculated or provided by the user
	flowName           string
	envName            string
	policyNames        []string
	output             string
}

func newAssertArtifactCmd(out io.Writer) *cobra.Command {
	o := &assertArtifactOptions{}
	o.fingerprintOptions = new(fingerprintOptions)
	cmd := &cobra.Command{
		Annotations: map[string]string{
			docgen.JSONOutputAPIAnnotation: "asserts/assert-artifact",
		},
		Use:     "artifact [IMAGE-NAME | FILE-PATH | DIR-PATH]",
		Short:   assertArtifactShortDesc,
		Long:    assertArtifactLongDesc,
		Example: assertArtifactExample,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			err := RequireGlobalFlags(global, []string{"Org", "ApiToken"})
			if err != nil {
				return errorBeforePrintingUsageUnlessLogin(cmd, err)
			}

			err = o.fingerprintOptions.validateArtifactArg(args, o.fingerprint, false)
			if err != nil {
				return ErrorBeforePrintingUsage(cmd, err.Error())
			}
			return ValidateRegistryFlags(cmd, o.fingerprintOptions)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(out, args)
		},
	}

	cmd.Flags().StringVarP(&o.fingerprint, "fingerprint", "F", "", fingerprintFlag)
	cmd.Flags().StringVarP(&o.flowName, "flow", "f", "", flowNameFlag)
	cmd.Flags().StringVar(&o.envName, "environment", "", envNameFlag)
	cmd.Flags().StringVarP(&o.output, "output", "o", "table", outputFlag)
	cmd.Flags().StringSliceVar(&o.policyNames, "policy", []string{}, policyName)

	addFingerprintFlags(cmd, o.fingerprintOptions)
	addDryRunFlag(cmd)
	cmd.MarkFlagsMutuallyExclusive("environment", "policy")

	return cmd
}

func (o *assertArtifactOptions) run(out io.Writer, args []string) error {
	var err error
	if o.fingerprint == "" {
		o.fingerprint, err = GetSha256Digest(args[0], o.fingerprintOptions, logger)
		if err != nil {
			return err
		}
	}

	fullURL, err := o.assertionURL()
	if err != nil {
		return err
	}

	reqParams := &requests.RequestParams{
		Method: http.MethodGet,
		URL:    fullURL,
		Token:  global.ApiToken,
	}
	response, err := kosliClient.Do(reqParams)
	if err != nil {
		return err
	}

	err = output.FormattedPrint(response.Body, o.output, out, 0,
		map[string]output.FormatOutputFunc{
			"table": printAssertAsTable,
			"json":  output.PrintJson,
		})
	if err != nil {
		return err
	}

	return assertCompliant(response.Body)
}

func (o *assertArtifactOptions) assertionURL() (string, error) {
	baseURL, err := url.JoinPath(global.Host, "api/v2/asserts", global.Org, "fingerprint", o.fingerprint)
	if err != nil {
		return "", err
	}
	params := url.Values{}

	if o.flowName != "" {
		params.Add("flow_name", o.flowName)
	}

	if o.envName != "" {
		params.Add("environment_name", o.envName)
	}

	for _, policy := range o.policyNames {
		params.Add("policy_name", policy)
	}

	if len(params) > 0 {
		return baseURL + "?" + params.Encode(), nil
	}
	return baseURL, nil
}
