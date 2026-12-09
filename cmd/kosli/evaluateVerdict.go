package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/kosli-dev/cli/internal/evaluate"
	"github.com/kosli-dev/cli/internal/evaluations"
	"github.com/kosli-dev/cli/internal/output"
)

// serverVerdict maps a server verdict onto the shared one, carrying every
// output the policy returned. An empty or null violations output is left out so
// it cannot replace the verdict's own list. Any other output named like a key the
// page already gives a meaning is left out, as --output-rule refuses it on the
// local path, so an output cannot change the verdict the exit code is read from.
func serverVerdict(result *evaluations.Result) *evaluate.Result {
	verdict := &evaluate.Result{Allow: result.Allow, Violations: result.Violations}
	for rule, value := range result.Outputs {
		if !includeServerOutput(rule, value) {
			continue
		}
		if verdict.Outputs == nil {
			verdict.Outputs = map[string]any{}
		}
		verdict.Outputs[rule] = value
	}
	return verdict
}

func includeServerOutput(rule string, value any) bool {
	if rule != "violations" {
		return !slices.Contains(evaluateResultKeys, rule)
	}
	if value == nil {
		return false
	}
	list, ok := value.([]any)
	return !ok || len(list) > 0
}

// violationsOrEmpty keeps an absent list of violations printing as [] rather
// than null, so a caller can read the field as a list unconditionally.
func violationsOrEmpty(violations []string) []string {
	if violations == nil {
		return []string{}
	}
	return violations
}

var evaluateResultKeys = []string{"allow", "violations", "input", "params", "decision_attestation_id"}

func validateOutputRules(rules []string) error {
	for _, rule := range rules {
		if slices.Contains(evaluateResultKeys, rule) {
			return fmt.Errorf("--output-rule cannot be '%s', it is already part of the output", rule)
		}
	}
	return nil
}

type evaluationOutput struct {
	format       string
	input        map[string]any
	params       map[string]any
	showInput    bool
	assertOnDeny bool
	decisionID   string
}

// printEvaluateResult renders a verdict, whatever produced it, so that every
// evaluation path prints the same bytes for the same verdict.
func printEvaluateResult(out io.Writer, result *evaluate.Result, view evaluationOutput) error {
	raw, err := json.Marshal(evaluationResultFields(result, view))
	if err != nil {
		return fmt.Errorf("failed to marshal output: %v", err)
	}

	return output.FormattedPrint(string(raw), view.format, out, 0,
		map[string]output.FormatOutputFunc{
			"json":  printEvaluateResultAsJsonFn(view.assertOnDeny),
			"table": printEvaluateResultAsTableFn(view.assertOnDeny),
		})
}

func evaluationResultFields(result *evaluate.Result, view evaluationOutput) map[string]any {
	fields := map[string]any{
		"allow":      result.Allow,
		"violations": violationsOrEmpty(result.Violations),
	}
	maps.Copy(fields, result.Outputs)

	// The decision id is only present when the server reported one.
	if view.decisionID != "" {
		fields["decision_attestation_id"] = view.decisionID
	}
	if view.showInput {
		fields["input"] = view.input
	}
	if view.showInput && view.params != nil {
		fields["params"] = view.params
	}
	return fields
}

func printEvaluateResultAsJsonFn(assertOnDeny bool) output.FormatOutputFunc {
	return func(raw string, out io.Writer, _ int) error {
		if err := output.PrintJson(raw, out, 0); err != nil {
			return err
		}

		var result map[string]any
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return err
		}
		if !assertOnDeny {
			return nil
		}
		if allow, ok := result["allow"].(bool); ok && !allow {
			return fmt.Errorf("policy denied")
		}
		return nil
	}
}

func printEvaluateResultAsTableFn(assertOnDeny bool) output.FormatOutputFunc {
	return func(raw string, out io.Writer, _ int) error {
		var result map[string]any
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return err
		}

		allow, _ := result["allow"].(bool)
		rows, violations := evaluationTableVerdict(allow, result["violations"])
		rows = append(rows, evaluationTableReferences(result)...)
		tabFormattedPrint(out, []string{}, rows)
		if allow || !assertOnDeny {
			return nil
		}
		if len(violations) > 0 {
			return fmt.Errorf("policy denied: %v", violations)
		}
		return fmt.Errorf("policy denied")
	}
}

func evaluationTableVerdict(allow bool, violations any) ([]string, []string) {
	if allow {
		return []string{"RESULT:\tALLOWED"}, nil
	}

	rows := []string{"RESULT:\tDENIED"}
	list := violationList(violations)
	messages := make([]string, len(list))
	for i, violation := range list {
		messages[i] = violationText(violation)
		label := ""
		if i == 0 {
			label = "VIOLATIONS:"
		}
		rows = append(rows, fmt.Sprintf("%s\t%s", label, messages[i]))
	}
	return rows, messages
}

func evaluationTableReferences(result map[string]any) []string {
	rows := []string{}
	if policy, ok := result["policy"].(map[string]any); ok {
		rows = append(rows, fmt.Sprintf("POLICY:\t%s", citedPolicyText(policy)))
	}
	if id, ok := result["decision_attestation_id"].(string); ok && id != "" {
		rows = append(rows, fmt.Sprintf("DECISION:\t%s", id))
	}
	return rows
}

// citedPolicyText names a published policy by its identifier and version, and
// an inline one by its digest alone.
func citedPolicyText(policy map[string]any) string {
	identifier, _ := policy["identifier"].(string)
	if identifier == "" {
		return fmt.Sprintf("%s", policy["digest"])
	}
	return fmt.Sprintf("%s, version %.0f (%s)", identifier, policy["version"], policy["digest"])
}

// violationText is a violation as a line of text. A message is printed as it
// is; a structured violation is printed as its JSON.
func violationText(violation any) string {
	if message, ok := violation.(string); ok {
		return message
	}
	// Decoded from JSON, so it always encodes back.
	encoded, _ := json.Marshal(violation)
	return string(encoded)
}

// violationList is the violations to print one per row. A server-side policy
// shapes its own violations, so a value that is not a list is one violation
// rather than none.
func violationList(violations any) []any {
	switch value := violations.(type) {
	case nil:
		return nil
	case []any:
		return value
	default:
		return []any{value}
	}
}
