package main

import (
	"encoding/json"
	"fmt"
	"io"
)

type assertArtifactResult struct {
	Scope             string             `json:"scope"`
	Compliant         bool               `json:"compliant"`
	Environment       string             `json:"environment"`
	HTMLURL           string             `json:"html_url"`
	PolicyEvaluations []policyEvaluation `json:"policy_evaluations"`
	Flows             []assertedFlow     `json:"flows"`
}

type policyEvaluation struct {
	PolicyName      string           `json:"policy_name"`
	Status          string           `json:"status"`
	RuleEvaluations []ruleEvaluation `json:"rule_evaluations"`
}

type ruleEvaluation struct {
	Ignored     bool             `json:"ignored"`
	Satisfied   bool             `json:"satisfied"`
	Rule        evaluatedRule    `json:"rule"`
	Resolutions []ruleResolution `json:"resolutions"`
}

type evaluatedRule struct {
	Definition struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"definition"`
}

type ruleResolution struct {
	Type    string `json:"type"`
	Context struct {
		ForControl string `json:"for_control"`
	} `json:"context"`
}

type assertedFlow struct {
	Flow             string `json:"flow"`
	Trail            string `json:"trail"`
	ComplianceStatus struct {
		AttestationsStatuses []attestationStatus `json:"attestations_statuses"`
	} `json:"compliance_status"`
}

type attestationStatus struct {
	AttestationName string `json:"attestation_name"`
	AttestationType string `json:"attestation_type"`
	Status          string `json:"status"`
	IsCompliant     bool   `json:"is_compliant"`
	Unexpected      bool   `json:"unexpected"`
}

// assertCompliant decodes only the compliant field, so the exit code CI gates
// on does not depend on the shape of anything the table printer reads.
func assertCompliant(raw string) error {
	var result struct {
		Compliant bool `json:"compliant"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return err
	}
	if !result.Compliant {
		return fmt.Errorf("Artifact is not compliant")
	}
	return nil
}

func printAssertAsTable(raw string, out io.Writer, page int) error {
	var result assertArtifactResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return err
	}

	if result.Compliant {
		logger.Info("COMPLIANT")
	} else {
		logger.Info("Error: NON-COMPLIANT")
	}

	switch result.Scope {
	case "environment":
		logger.Info("Environment: %v", result.Environment)
		printAssertedPolicies(result.PolicyEvaluations)
	case "policy":
		printAssertedPolicies(result.PolicyEvaluations)
	}

	for _, flow := range result.Flows {
		printAssertedFlow(flow, result.HTMLURL)
	}

	return nil
}

func printAssertedPolicies(policies []policyEvaluation) {
	logger.Info("%-32v %-30v", "Policy-name", "status")
	for _, policy := range policies {
		logger.Info("  %-32v %-30v", policy.PolicyName, policy.Status)
		if policy.Status == "COMPLIANT" {
			continue
		}
		for _, failure := range policyFailures(policy) {
			logger.Info("    %v", failure)
		}
	}
	logger.Info("")
}

func printAssertedFlow(flow assertedFlow, htmlURL string) {
	logger.Info("Flow: %v\n  Trail: %v", flow.Flow, flow.Trail)
	logger.Info("  %-32v %-30v %-15v %-10v", "Attestation-name", "type", "status", "compliant")
	for _, att := range flow.ComplianceStatus.AttestationsStatuses {
		unexpected := ""
		if att.Unexpected {
			unexpected = "unexpected"
		}
		logger.Info("    %-32v %-30v %-15v %-10v %-10v", att.AttestationName, att.AttestationType, att.Status, att.IsCompliant, unexpected)
	}
	logger.Info("  See more details at %s", htmlURL)
}
