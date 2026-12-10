package main

import (
	"fmt"
)

func policyFailures(policy policyEvaluation) []string {
	var failures []string
	for _, rule := range policy.RuleEvaluations {
		if rule.Ignored || rule.Satisfied {
			continue
		}
		failures = appendRuleFailures(failures, rule)
	}
	return failures
}

func appendRuleFailures(failures []string, rule ruleEvaluation) []string {
	for _, resolution := range rule.Resolutions {
		if message := policyFailureMessage(rule.Rule, resolution); message != "" {
			failures = append(failures, message)
		}
	}
	return failures
}

func policyFailureMessage(rule evaluatedRule, resolution ruleResolution) string {
	forControl := resolution.Context.ForControl
	switch resolution.Type {
	case "legacy_flow":
		return "artifact comes from a legacy flow and does not have the new attestations"
	case "missing_attestation":
		if forControl != "" {
			return fmt.Sprintf("artifact is missing required %v for control '%v'", rule.Definition.Type, forControl)
		}
		return fmt.Sprintf("artifact is missing required '%v' (type: %v) attestation in trail", rule.Definition.Name, rule.Definition.Type)
	case "non_compliant_attestation":
		if forControl != "" {
			return fmt.Sprintf("decision for control '%v' is non-compliant in trail", forControl)
		}
		return fmt.Sprintf("attestation '%v' is non-compliant in trail", rule.Definition.Name)
	case "non_compliant_in_trail":
		return "artifact is not compliant in trail"
	default:
		return ""
	}
}
