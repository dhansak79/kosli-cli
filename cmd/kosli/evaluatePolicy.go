package main

import (
	"io"

	"github.com/kosli-dev/cli/internal/docgen"
	"github.com/spf13/cobra"
)

const evaluatePolicyShortDesc = `Evaluate a policy against a trail in Kosli.`

const evaluatePolicyLongDesc = evaluatePolicyShortDesc + `
The policy is evaluated where the trail is stored, against the trail as Kosli
recorded it, and the verdict is printed here.

Name what to evaluate with ` + "`--context trail=<flow>/<trail>`" + `, repeated once per
trail. Trails named in one command are all evaluated at the same instant.

Name the policy with one of:
  - ` + "`--identifier`" + `: a rego policy published to Kosli. Its current version, the
    highest-numbered valid one, is evaluated, and the evaluation cites that version.
    Append ` + "`@v<n>`" + `, as in ` + "`pr-approved@v2`" + `, to evaluate version n instead, which
    must be valid; publishing a newer version does not change what it runs.
  - ` + "`--path`" + `: the policy's files on this machine, sent with the evaluation.

` + "`--path`" + ` takes a Rego file or a directory, and can be given more than once,
so a policy and a shared library are sent together from wherever each is kept.
Every ` + "`--path`" + ` joins one bundle. A file is keyed by its own name, and a file
in a directory by its path relative to that directory. Files in dot-directories,
such as ` + "`.git`" + `, are left out; every other file travels, so notes such as
` + "`README.md`" + ` stay with the policy. Only the directory's own files travel: a
link that leads outside it is refused, as is anything that is not a regular file.

Of what travels, the evaluator loads only:
  - Rego modules: ` + "`*.rego`" + `, other than tests (` + "`*_test.rego`" + `). Modules import
    each other by package, so where each file sits does not matter.
  - Data files: ` + "`data.json`" + `, ` + "`data.yaml`" + `, ` + "`data.yml`" + `, ` + "`*.ergo.yaml`" + ` and
    ` + "`*.ergo.yml`" + `. Each is read into ` + "`data`" + ` at its directory's path in the
    bundle, so ` + "`controls/x/data.yaml`" + ` becomes ` + "`data.controls.x`" + `. A data file
    cannot write ` + "`data.params`" + `, which belongs to ` + "`--params`" + `.
Every other file is carried but not read.

Two loaded files under one name are refused, naming both. For any other file the
first ` + "`--path`" + ` given wins, and the copy left behind is named on stderr.

The policy package is the one that declares ` + "`allow`" + `; every other package is a
library. Where several packages declare ` + "`allow`" + `, annotate an entrypoint in exactly
one of them to say which is the policy. In the policy package:
  - ` + "`allow`" + ` is always evaluated, whether annotated or not. It must be a boolean
    for every input, so give it a default (` + "`default allow := false`" + `): an undefined
    ` + "`allow`" + ` fails the evaluation rather than denying.
  - Every rule annotated with ` + "`# METADATA`" + ` and ` + "`# entrypoint: true`" + ` is evaluated
    too, and returned under its rule name in ` + "`result.outputs`" + `, such as
    ` + "`violations`" + ` or ` + "`report`" + `. A rule undefined for this input is left out.
  - Every other rule is evaluated only as far as those rules need it.
An entrypoint annotated outside the policy package, or on a function, is refused.

Pass ` + "`--control`" + ` to record the outcome as a decision against that control, in the
` + "`--flow`" + ` and ` + "`--trail`" + ` given. The decision is recorded where the policy runs, so
the verdict is never asserted from here. Without ` + "`--control`" + ` nothing is recorded.
Only a published policy can record a decision, so ` + "`--control`" + ` needs ` + "`--identifier`" + `.

Use ` + "`--params`" + ` to pass values the policy reads as ` + "`data.params`" + `. For a
published policy, they must match the params schema of the version evaluated.
Pass ` + "`--assert`" + ` to exit with a non-zero status when the policy denies.
The policy that ran is printed with the verdict: a published policy by its
identifier, version and digest, and an inline one by its digest.
Use ` + "`--output json`" + ` to print the evaluation as Kosli returns it.`

const evaluatePolicyExample = `
# evaluate a policy against a trail:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--path yourPolicyFile.rego \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate the current version of a published rego policy against a trail:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--identifier yourPolicyIdentifier \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate version 2 of a published rego policy, whatever its current version:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--identifier yourPolicyIdentifier@v2 \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate a policy directory with a shared library kept elsewhere:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--path yourPolicyDirectory \
	--path path/to/ergo/ergo.rego \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate several trails at one instant:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--context trail=anotherFlowName/anotherTrailName \
	--path yourPolicyFile.rego \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate a policy with parameters (inline JSON or @file.json):
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--path yourPolicyFile.rego \
	--params '{"protected_branch": "master"}' \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate a published policy and record the outcome as a decision:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--identifier yourPolicyIdentifier \
	--control yourControlIdentifier \
	--flow yourFlowName \
	--trail yourTrailName \
	--fingerprint yourArtifactFingerprint \
	--api-token yourAPIToken \
	--org yourOrgName

# evaluate a policy and fail the step when it denies:
kosli evaluate policy \
	--context trail=yourFlowName/yourTrailName \
	--path yourPolicyFile.rego \
	--assert \
	--api-token yourAPIToken \
	--org yourOrgName`

type evaluatePolicyOptions struct {
	contexts    []string
	identifier  string
	paths       []string
	oldPolicies []string
	params      string
	output      string
	assert      bool
	control     string
	flowName    string
	trailName   string
	name        string
	fingerprint string
}

func newEvaluatePolicyCmd(out io.Writer) *cobra.Command {
	o := new(evaluatePolicyOptions)
	cmd := &cobra.Command{
		Annotations: map[string]string{
			docgen.JSONOutputSourceAnnotation: docgen.JSONOutputSourceCLI,
		},
		Use:     "policy",
		Short:   evaluatePolicyShortDesc,
		Long:    evaluatePolicyLongDesc,
		Example: evaluatePolicyExample,
		Args:    cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			err := RequireGlobalFlags(global, []string{"Org", "ApiToken"})
			if err != nil {
				return errorBeforePrintingUsageUnlessLogin(cmd, err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(out)
		},
	}

	cmd.Flags().StringArrayVar(&o.contexts, "context", []string{}, policyContextFlag)
	cmd.Flags().StringVar(&o.identifier, "identifier", "", "Identifier of a rego policy published to Kosli. Its current version is evaluated, or version n given as <identifier>@v<n>.")
	cmd.Flags().StringArrayVarP(&o.paths, "path", "p", []string{}, "Path of a Rego policy file, or of a directory sent as one bundle. Repeat it to send a policy with libraries kept elsewhere.")
	// Kept one release because sdlc-policies runs the latest CLI and passes --policy.
	cmd.Flags().StringArrayVar(&o.oldPolicies, "policy", []string{}, "Deprecated alias of --path.")
	cmd.Flags().StringVar(&o.params, "params", "", policyParamsFlag)
	cmd.Flags().StringVarP(&o.output, "output", "o", "table", outputFlag)
	cmd.Flags().BoolVar(&o.assert, "assert", false, policyAssertFlag)
	cmd.Flags().StringVar(&o.control, "control", "", policyControlFlag)
	cmd.Flags().StringVarP(&o.flowName, "flow", "f", "", policyDecisionFlowFlag)
	cmd.Flags().StringVar(&o.trailName, "trail", "", policyDecisionTrailFlag)
	cmd.Flags().StringVar(&o.name, "name", "", policyDecisionNameFlag)
	cmd.Flags().StringVar(&o.fingerprint, "fingerprint", "", policyDecisionFingerprintFlag)

	err := RequireFlags(cmd, []string{"context"})
	if err != nil {
		logger.Error("failed to configure required flags: %v", err)
	}
	err = DeprecateFlags(cmd, map[string]string{"policy": "use --path instead"})
	if err != nil {
		logger.Error("failed to deprecate flags: %v", err)
	}

	return cmd
}

func (o *evaluatePolicyOptions) run(out io.Writer) error {
	request, err := o.evaluationRequest()
	if err != nil {
		return err
	}
	evaluation, err := awaitServerEvaluation(request)
	if err != nil || evaluation == nil {
		return err
	}
	return printEvaluation(out, evaluation, o.output, o.assert)
}
