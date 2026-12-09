package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

type attestArtifactOptions struct {
	fingerprintOptions   *fingerprintOptions
	flowName             string
	gitReference         string
	redactedCommitInfo   []string
	srcRepoRoot          string
	displayName          string
	payload              AttestArtifactPayload
	externalFingerprints map[string]string
	externalURLs         map[string]string
	annotations          map[string]string
	repoID               string
	repoName             string
	repoURL              string
	repoProvider         string
	repoNameExplicit     bool
	buildCmd             []string
	recordBuildCommand   bool
	failOnAttestError    bool
	usageHeaders         map[string]string
}

const attestArtifactShortDesc = `Attest an artifact creation to a Kosli flow.  `

const attestArtifactLongDesc = attestArtifactShortDesc + `
` + fingerprintDesc + kosliIgnoreDesc + `

This command always requires access to a git repository to associate the artifact to the git commit it originates from.
` + commitRepoDesc + ` ^--commit^ defaults to the CI commit in some CIs, otherwise to HEAD.
The command fails if no repository is found at ^--repo-root^, even when ^--fingerprint^ is given.
` + commitDetailsDesc + `

Running a build command is experimental (beta) and may change between releases without warning.
Everything after ^--^ runs as a build command, and the artifact is attested only if the build succeeds.
Its fingerprint is calculated after the build. The build command and its duration are recorded in the
^build_command^ and ^build_duration_seconds^ annotations. Masking in ^build_command^ only covers the API token and the
values of environment variables whose names look secret (e.g. containing TOKEN, SECRET, PASS, KEY or AUTH); a secret
typed literally in the command is recorded as is, so use ^--record-build-command=false^ to leave out the command.
If the build fails, nothing is attested and Kosli exits with the build's exit code. With
^--fail-on-attest-error=false^, a network error, or a 5xx, 429 or 409 (lock conflict) response from Kosli, after
a successful build prints a warning and exits 0; any other 4xx response, such as an invalid token, still fails.`

const attestArtifactExample = `
# Attest that a file type artifact has been created, and let Kosli calculate its fingerprint
kosli attest artifact FILE.tgz \
	--artifact-type file \
	--build-url https://exampleci.com \
	--commit-url https://github.com/YourOrg/YourProject/commit/yourCommitShaThatThisArtifactWasBuiltFrom \
	--commit yourCommitShaThatThisArtifactWasBuiltFrom \
	--flow yourFlowName \
	--trail yourTrailName \
	--name yourTemplateArtifactName \
	--api-token yourApiToken \
	--org yourOrgName


# Attest that an artifact has been created and provide its fingerprint (sha256) 
kosli attest artifact ANOTHER_FILE.txt \
	--build-url https://exampleci.com \
	--commit-url https://github.com/YourOrg/YourProject/commit/yourCommitShaThatThisArtifactWasBuiltFrom \
	--commit yourCommitShaThatThisArtifactWasBuiltFrom \
	--flow yourFlowName \
	--trail yourTrailName \
	--fingerprint yourArtifactFingerprint \
	--name yourTemplateArtifactName \
	--api-token yourApiToken \
	--org yourOrgName

# Attest that an artifact has been created and provide external attachments
kosli attest artifact ANOTHER_FILE.txt \
	--build-url https://exampleci.com \
	--commit-url https://github.com/YourOrg/YourProject/commit/yourCommitShaThatThisArtifactWasBuiltFrom \
	--commit yourCommitShaThatThisArtifactWasBuiltFrom \
	--flow yourFlowName \
	--trail yourTrailName \
	--fingerprint yourArtifactFingerprint \
	--external-url label=https://example.com/attachment \
	--external-fingerprint label=yourExternalAttachmentFingerprint \
	--name yourTemplateArtifactName \
	--api-token yourApiToken \
	--org yourOrgName

# [experimental] Build an artifact and attest it in one step (the attestation only happens if the build succeeds)
kosli attest artifact dist/app \
	--artifact-type file \
	--name yourTemplateArtifactName \
	--flow yourFlowName \
	--trail yourTrailName \
	--api-token yourApiToken \
	--org yourOrgName \
	-- go build -o dist/app ./cmd/app
`

func newAttestArtifactCmd(out io.Writer) *cobra.Command {
	o := new(attestArtifactOptions)
	o.fingerprintOptions = new(fingerprintOptions)
	cmd := &cobra.Command{
		//Args:    cobra.MaximumNArgs(1), // See CustomMaximumNArgs() below
		Use:     "artifact {IMAGE-NAME | FILE-PATH | DIR-PATH} [-- BUILD-COMMAND...]",
		Short:   attestArtifactShortDesc,
		Long:    attestArtifactLongDesc,
		Example: attestArtifactExample,
		PreRunE: o.validateInputs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.runCommand(cmd, args, out)
		},
	}

	ci := WhichCI()
	cmd.Flags().StringVarP(&o.payload.Fingerprint, "fingerprint", "F", "", fingerprintFlag)
	cmd.Flags().StringVarP(&o.flowName, "flow", "f", "", flowNameFlag)
	cmd.Flags().StringVarP(&o.gitReference, "commit", "g", DefaultValueForCommit(ci, true), gitCommitFlag)
	cmd.Flags().StringSliceVar(&o.redactedCommitInfo, "redact-commit-info", []string{}, attestationRedactCommitInfoFlag)
	cmd.Flags().StringVarP(&o.payload.BuildUrl, "build-url", "b", DefaultValue(ci, "build-url"), buildUrlFlag)
	cmd.Flags().StringVarP(&o.payload.CommitUrl, "commit-url", "u", DefaultValue(ci, "commit-url"), commitUrlFlag)
	cmd.Flags().StringVar(&o.srcRepoRoot, "repo-root", ".", repoRootFlag)
	cmd.Flags().StringVarP(&o.payload.Name, "name", "n", "", templateArtifactName)
	cmd.Flags().StringVarP(&o.displayName, "display-name", "N", "", artifactDisplayName)
	cmd.Flags().StringVarP(&o.payload.TrailName, "trail", "T", "", trailNameFlag)
	cmd.Flags().StringToStringVar(&o.externalFingerprints, "external-fingerprint", map[string]string{}, externalFingerprintFlag)
	cmd.Flags().StringToStringVar(&o.externalURLs, "external-url", map[string]string{}, externalURLFlag)
	cmd.Flags().StringToStringVar(&o.annotations, "annotate", map[string]string{}, annotationFlag)
	cmd.Flags().BoolVar(&o.recordBuildCommand, "record-build-command", true, recordBuildCommandFlag)
	cmd.Flags().BoolVar(&o.failOnAttestError, "fail-on-attest-error", true, failOnAttestErrorFlag)
	cmd.Flags().StringVar(&o.repoID, "repo-id", DefaultValue(ci, "repo-id"), repoIDFlag)
	cmd.Flags().StringVar(&o.repoName, "repository", DefaultValue(ci, "repository"), attestationRepoNameFlag)
	cmd.Flags().StringVar(&o.repoURL, "repo-url", DefaultValue(ci, "repo-url"), repoURLFlag)
	cmd.Flags().StringVar(&o.repoProvider, "repo-provider", DefaultValue(ci, "repo-provider"), repoProviderFlag)
	addFingerprintFlags(cmd, o.fingerprintOptions)

	addDryRunFlag(cmd)

	err := RequireFlags(cmd, []string{"trail", "flow", "name", "build-url", "commit-url"})
	if err != nil {
		logger.Error("failed to configure required flags: %v", err)
	}

	return cmd
}

func (o *attestArtifactOptions) validateInputs(cmd *cobra.Command, args []string) error {
	args, buildCmd, err := splitArtifactAndBuildArgs(cmd.ArgsLenAtDash(), args)
	if err != nil {
		return err
	}
	o.buildCmd = buildCmd

	err = CustomMaximumNArgs(1, args)
	if err != nil {
		return err
	}

	err = validateBuildCommand(o.buildCmd, o.payload.Fingerprint)
	if err != nil {
		return err
	}

	err = RequireGlobalFlags(global, []string{"Org", "ApiToken"})
	if err != nil {
		return errorBeforePrintingUsageUnlessLogin(cmd, err)
	}

	err = ValidateSliceValues(o.redactedCommitInfo, allowedCommitRedactionValues)
	if err != nil {
		return fmt.Errorf("%s for --redact-commit-info", err.Error())
	}

	err = o.fingerprintOptions.validateArtifactArg(args, o.payload.Fingerprint, true)
	if err != nil {
		return ErrorBeforePrintingUsage(cmd, err.Error())
	}

	if err := validateRepoFlags(o.repoURL, o.repoProvider, cmd.Flags().Changed("repo-url")); err != nil {
		return err
	}

	return ValidateRegistryFlags(cmd, o.fingerprintOptions)
}

func (o *attestArtifactOptions) runCommand(cmd *cobra.Command, args []string, out io.Writer) error {
	o.repoNameExplicit = cmd.Flags().Changed("repository")
	o.usageHeaders = usageHeaders(cmd)
	args = args[:len(args)-len(o.buildCmd)]
	if len(o.buildCmd) > 0 {
		if err := o.runBuild(args[0], cmd.InOrStdin(), out, cmd.ErrOrStderr()); err != nil {
			return err
		}
	}
	return o.run(args)
}

func (o *attestArtifactOptions) run(args []string) error {
	if err := o.preparePayload(args); err != nil {
		return err
	}
	return o.sendAttestations()
}

// splitArtifactAndBuildArgs splits the positional args at "--" (dash is
// cobra's ArgsLenAtDash) into the artifact args and the build command.
func splitArtifactAndBuildArgs(dash int, args []string) (artifactArgs, buildCmd []string, err error) {
	if dash < 0 {
		return args, nil, nil
	}
	// "-- NAME" predates build commands and lets an artifact name start with "-".
	if dash == 0 && len(args) == 1 {
		return args, nil, nil
	}
	if dash == len(args) {
		return nil, nil, fmt.Errorf("no build command given after --")
	}
	return args[:dash], args[dash:], nil
}

func validateBuildCommand(buildCmd []string, fingerprint string) error {
	if len(buildCmd) == 0 {
		return nil
	}
	if fingerprint != "" {
		return fmt.Errorf("--fingerprint cannot be combined with a build command")
	}
	return nil
}
