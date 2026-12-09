package main

import (
	"fmt"
	"strings"

	"github.com/kosli-dev/cli/internal/digest"
	"github.com/kosli-dev/cli/internal/evaluations"
)

// decision resolves where the outcome is recorded, or nil where none was
// asked for. The flags are read as resolved values rather than as flags the
// caller typed, so KOSLI_FLOW and KOSLI_TRAIL satisfy the destination too.
func (o *evaluatePolicyOptions) decision() (*evaluations.Decision, error) {
	if o.control == "" {
		// Accepting these silently would look like a decision was recorded.
		if given := namedDecisionFlags(o.name, o.fingerprint); given != "" {
			return nil, fmt.Errorf("%s records a decision, so it needs --control", given)
		}
		// --flow and --trail are not refused with them: a pipeline sets those
		// for every command it runs, and without a control they name nothing.
		return nil, nil
	}

	if err := o.validateDecisionDestination(); err != nil {
		return nil, err
	}

	name := o.name
	if name == "" {
		name = o.control + "-decision"
	}

	return &evaluations.Decision{
		Control:     o.control,
		Name:        name,
		Flow:        o.flowName,
		Trail:       o.trailName,
		Fingerprint: o.fingerprint,
	}, nil
}

func (o *evaluatePolicyOptions) validateDecisionDestination() error {
	var missing []string
	if o.flowName == "" {
		missing = append(missing, "--flow")
	}
	if o.trailName == "" {
		missing = append(missing, "--trail")
	}
	if len(missing) > 0 {
		return fmt.Errorf(
			"a decision is recorded in a trail, so --control needs %s "+
				"(set as flags, or as KOSLI_FLOW and KOSLI_TRAIL)",
			strings.Join(missing, " and "))
	}

	// A malformed fingerprint is ours to catch; one that names no artifact is
	// the API's.
	if o.fingerprint == "" {
		return nil
	}
	return digest.ValidateDigest(o.fingerprint)
}

// namedDecisionFlags names the decision flags that were given, so a refusal
// speaks of what was typed.
func namedDecisionFlags(name, fingerprint string) string {
	var given []string
	if name != "" {
		given = append(given, "--name")
	}
	if fingerprint != "" {
		given = append(given, "--fingerprint")
	}
	return strings.Join(given, " and ")
}
