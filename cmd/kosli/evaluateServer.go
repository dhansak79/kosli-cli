package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/kosli-dev/cli/internal/evaluations"
	"github.com/kosli-dev/cli/internal/requests"
)

// maxServerSideTrails mirrors the ceiling the evaluations API publishes in its
// OpenAPI schema. Checked here so that a caller naming too many is told which
// limit they crossed, rather than reading it out of a rejected request. Drift
// makes this refuse what the API would accept, so the two are worth comparing
// whenever that schema changes.
const maxServerSideTrails = 100

// serverSideWaitOptions is how long a verdict is waited for, and the seam a
// test shrinks it through. It lives here rather than being an override of the
// package default, so a test never reaches into another package's state to set
// it and can never leave a shortened budget behind for whatever runs next.
var serverSideWaitOptions = evaluations.WaitOptions{}

// evaluateServerSide asks the Kosli server to evaluate the named trails and
// prints the verdict it answers with. Nothing about the trails is read here:
// the server assembles what the policy sees, which is the point of the flag.
func evaluateServerSide(out io.Writer, o *commonEvaluateOptions, trails []evaluations.TrailRef) error {
	if err := o.refuseWhatTheServerCannotDo(); err != nil {
		return err
	}

	return runServerEvaluation(out, serverEvaluation{
		policyRefs:   []string{o.policyRef},
		params:       o.params,
		trails:       trails,
		output:       o.output,
		assertOnDeny: o.assertOnDeny(),
	})
}

type serverEvaluation struct {
	identifier   string
	version      int64
	policyRefs   []string
	params       string
	trails       []evaluations.TrailRef
	decision     *evaluations.Decision
	output       string
	assertOnDeny bool
}

// runServerEvaluation prints the outcome as the local evaluate trail path does,
// so the two paths print the same bytes for the same verdict.
func runServerEvaluation(out io.Writer, spec serverEvaluation) error {
	evaluation, err := awaitServerEvaluation(spec)
	if err != nil || evaluation == nil {
		return err
	}
	return printEvaluateResult(out, serverVerdict(evaluation.Result), evaluationOutput{
		format:       spec.output,
		assertOnDeny: spec.assertOnDeny,
		decisionID:   evaluation.DecisionAttestationID,
	})
}

// awaitServerEvaluation is shared by every command that evaluates away from
// this machine, so they cannot drift on what they send or on which outcome is
// a verdict. It returns nil after a dry run, which sends nothing.
func awaitServerEvaluation(spec serverEvaluation) (*evaluations.Evaluation, error) {
	request, err := spec.createRequest()
	if err != nil {
		return nil, err
	}
	client := evaluations.NewClient(kosliClient, global.Host, global.ApiToken, global.DryRun)
	created, err := client.Create(global.Org, request)
	if err != nil {
		return nil, serverSideRequestError(err)
	}
	if created == nil {
		// A dry run sent nothing, so there is no evaluation to wait for.
		return nil, nil
	}
	return readServerVerdict(client, created.ID)
}

func (spec serverEvaluation) createRequest() (evaluations.CreateRequest, error) {
	if len(spec.trails) > maxServerSideTrails {
		return evaluations.CreateRequest{}, fmt.Errorf("a server-side evaluation takes at most %d trails, got %d",
			maxServerSideTrails, len(spec.trails))
	}

	// Parsed before the policy is read: --params is local and cheap to check,
	// and a remote policy fetched first would be thrown away by a typo in it.
	params, err := parseParams(spec.params)
	if err != nil {
		return evaluations.CreateRequest{}, err
	}

	var files map[string]string
	if spec.identifier == "" {
		files, err = policyBundle(spec.policyRefs)
		if err != nil {
			return evaluations.CreateRequest{}, err
		}
	}
	return evaluations.CreateRequest{
		Trails:     spec.trails,
		Files:      files,
		Identifier: spec.identifier,
		Version:    spec.version,
		Params:     params,
		Decision:   spec.decision,
	}, nil
}

func readServerVerdict(client *evaluations.Client, id string) (*evaluations.Evaluation, error) {
	if id == "" {
		// Without an id there is nothing to read the verdict back from, and
		// asking anyway would fetch a different resource and blame the answer.
		return nil, errors.New("the Kosli server accepted the evaluation but named no id, " +
			"so its verdict cannot be read back")
	}
	evaluation, err := client.WaitForTerminal(context.Background(), global.Org, id, serverSideWaitOptions)
	if err != nil {
		return nil, serverSideReadError(id, err)
	}
	// Status decides, not the presence of a result: an evaluation that reports
	// a failure has decided nothing, whatever else it carries. Reading it the
	// other way round would let a stray result print as a verdict, which is the
	// one outcome none of this may produce.
	if evaluation.Status != evaluations.StatusCompleted || evaluation.Result == nil {
		return nil, serverSideFailure(evaluation)
	}
	return evaluation, nil
}

// refuseWhatTheServerCannotDo rejects the options that have no server-side
// answer, rather than accepting them and quietly doing something else.
// Honouring either one only halfway would be worse than refusing it: a filter
// that was ignored would evaluate more than the caller asked about, and an
// input printed from here would not be the input the server judged.
//
// Stated as errors rather than as a cobra exclusion group so that each one can
// say why, which is what an insider reaching for an undocumented flag needs.
func (o *commonEvaluateOptions) refuseWhatTheServerCannotDo() error {
	if len(o.attestations) > 0 {
		return fmt.Errorf(
			"--attestations is not supported with --server-side; " +
				"filtering is done here and the server has no equivalent")
	}
	if o.showInput {
		return fmt.Errorf(
			"--show-input is not supported with --server-side; " +
				"the server does not return the input it evaluated")
	}
	if len(o.outputRules) > 0 {
		return fmt.Errorf(
			"--output-rule is not supported with --server-side; " +
				"the server returns what the policy annotates as an entrypoint")
	}
	return nil
}

// serverSideRequestError reports a refusal from the API as the status it
// answered with and whatever it said about why.
func serverSideRequestError(err error) error {
	// An expired wait is not a failed request: it already says what happened
	// and names the evaluation, so it travels untouched.
	var stillPending *evaluations.StillPendingError
	if errors.As(err, &stillPending) {
		return err
	}

	var apiError *requests.APIError
	if !errors.As(err, &apiError) {
		// Retried and given up on inside the shared HTTP client, which throws
		// the body away as it goes, so there is no status or message to report.
		return fmt.Errorf("could not get a server-side evaluation from Kosli: %w", err)
	}
	// Without a message the API wrote there is only the status to report.
	// Quoting what arrived instead would dress a proxy's page, or the decoder's
	// complaint about one, as the server's own reason.
	if !apiError.HasServerMessage || apiError.Message == "" {
		return fmt.Errorf("the Kosli server answered %s", requests.HTTPStatus(apiError.StatusCode))
	}
	return fmt.Errorf("the Kosli server answered %s: %s", requests.HTTPStatus(apiError.StatusCode), apiError.Message)
}

// serverSideReadError reports a failure to read a verdict back. By this point
// the evaluation exists and the server holds its answer, so the id travels: it
// is the one thing that makes the outcome recoverable.
//
// Separate from the create's own mapping because every sentence there is
// written for a request that has not happened yet. Reused here, a refusal would
// blame a feature flag that has already let a create through, and a 404 would
// deny support for a route the create just used.
func serverSideReadError(id string, err error) error {
	// An expired wait already names the evaluation and says where to read it.
	var stillPending *evaluations.StillPendingError
	if errors.As(err, &stillPending) {
		return err
	}
	return fmt.Errorf("could not read server-side evaluation %s back: %w", id, err)
}

// serverSideFailure reports an evaluation that answered no verdict. It is
// never a denial: a policy that could not run has decided nothing.
func serverSideFailure(evaluation *evaluations.Evaluation) error {
	if evaluation.Failure == nil {
		return fmt.Errorf("server-side evaluation %s answered no verdict and no reason", evaluation.ID)
	}
	return fmt.Errorf("server-side evaluation failed (%s): %s",
		evaluation.Failure.Kind, evaluation.Failure.Message)
}
