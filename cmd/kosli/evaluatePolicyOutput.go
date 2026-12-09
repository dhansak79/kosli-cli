package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/kosli-dev/cli/internal/evaluations"
	"github.com/kosli-dev/cli/internal/output"
)

var evaluatePolicyOutputs = map[string]bool{"table": true, "json": true}

// printEvaluation echoes the evaluation as the server gave it, so the policy's
// outputs stay under result.outputs and cannot clash with the fields beside
// them. The table is a summary of it.
func printEvaluation(out io.Writer, evaluation *evaluations.Evaluation, format string, assertOnDeny bool) error {
	if format == "json" {
		return printEvaluationJSON(out, evaluation, assertOnDeny)
	}
	return printEvaluationTable(out, evaluation, assertOnDeny)
}

func printEvaluationJSON(out io.Writer, evaluation *evaluations.Evaluation, assertOnDeny bool) error {
	if err := output.PrintJson(evaluation.Raw, out, 0); err != nil {
		return err
	}
	if assertOnDeny && !evaluation.Result.Allow {
		return fmt.Errorf("policy denied")
	}
	return nil
}

func printEvaluationTable(out io.Writer, evaluation *evaluations.Evaluation, assertOnDeny bool) error {
	verdict := serverVerdict(evaluation.Result)
	summary := map[string]any{"allow": verdict.Allow, "violations": violationsOrEmpty(verdict.Violations)}
	if violations, ok := verdict.Outputs["violations"]; ok {
		summary["violations"] = violations
	}
	if evaluation.Policy != nil {
		summary["policy"] = evaluation.Policy
	}
	if evaluation.DecisionAttestationID != "" {
		summary["decision_attestation_id"] = evaluation.DecisionAttestationID
	}
	raw, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	return printEvaluateResultAsTableFn(assertOnDeny)(string(raw), out, 0)
}
