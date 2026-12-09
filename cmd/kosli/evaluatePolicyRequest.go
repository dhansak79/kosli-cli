package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kosli-dev/cli/internal/evaluations"
)

func (o *evaluatePolicyOptions) evaluationRequest() (serverEvaluation, error) {
	policyRefs := append(append([]string{}, o.paths...), o.oldPolicies...)
	identifier, version, err := o.resolvePolicySource(policyRefs)
	if err != nil {
		return serverEvaluation{}, err
	}

	// Refused before the request: a format refused where it is printed would
	// leave a decision recorded, and a rerun would record a second.
	if _, known := evaluatePolicyOutputs[o.output]; !known {
		return serverEvaluation{}, fmt.Errorf("unsupported output format: %s. Valid formats are: [table, json]", o.output)
	}

	trails, err := parseTrailContexts(o.contexts)
	if err != nil {
		return serverEvaluation{}, err
	}

	decision, err := o.decision()
	if err != nil {
		return serverEvaluation{}, err
	}

	return serverEvaluation{
		identifier: identifier,
		version:    version,
		policyRefs: policyRefs,
		params:     o.params,
		trails:     trails,
		decision:   decision,
	}, nil
}

func (o *evaluatePolicyOptions) resolvePolicySource(policyRefs []string) (string, int64, error) {
	// Check resolved values so KOSLI_IDENTIFIER is refused next to --path.
	if o.identifier != "" && len(policyRefs) > 0 {
		return "", 0, fmt.Errorf("only one of --identifier or --path can be given")
	}
	if o.identifier != "" {
		return policyReference(o.identifier)
	}
	if len(policyRefs) == 0 {
		return "", 0, fmt.Errorf("one of --identifier or --path is required")
	}
	// Older evaluate commands still accept remote policies.
	for _, ref := range policyRefs {
		if isRemotePolicyRef(ref) {
			return "", 0, fmt.Errorf("--path takes a file or a directory on this machine, not a URL")
		}
	}
	// Publishing is admin-only and validated, so files from here would let
	// whoever records a decision also write the policy behind it.
	if o.control != "" {
		return "", 0, fmt.Errorf("a decision can only be recorded from a published policy: " +
			"publish it with 'kosli publish rego-policy', then evaluate it with --identifier")
	}
	return "", 0, nil
}

// policyReference splits --identifier into the policy's identifier and the
// version it pins, 0 for none. An identifier cannot contain '@', so the first
// one starts the version.
func policyReference(value string) (string, int64, error) {
	identifier, suffix, pinned := strings.Cut(value, "@")
	if !pinned {
		return value, 0, nil
	}
	version, valid := parsePinnedPolicyVersion(suffix)
	if identifier == "" || !valid {
		return "", 0, fmt.Errorf(
			"invalid policy reference '%s': expected <identifier> or <identifier>@v<n>", value)
	}
	return identifier, version, nil
}

func parsePinnedPolicyVersion(suffix string) (int64, bool) {
	digits, prefixed := strings.CutPrefix(suffix, "v")
	if !prefixed {
		return 0, false
	}
	version, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || version < 1 {
		return 0, false
	}
	// Compared back to its digits, so "+2" and "02" are refused too.
	return version, strconv.FormatInt(version, 10) == digits
}

// parseTrailContexts reads the --context values as trail references, keeping
// the order they were given in. `trail` is the only kind of context there is
// today; the key is spelled out so another kind can be added without a second
// flag.
func parseTrailContexts(values []string) ([]evaluations.TrailRef, error) {
	trails := make([]evaluations.TrailRef, 0, len(values))
	for _, value := range values {
		trail, err := parseTrailContext(value)
		if err != nil {
			return nil, err
		}
		trails = append(trails, trail)
	}
	return trails, nil
}

func parseTrailContext(value string) (evaluations.TrailRef, error) {
	kind, reference, found := strings.Cut(value, "=")
	if !found || kind != "trail" {
		return evaluations.TrailRef{}, fmt.Errorf("--context %q is not a context this command knows; "+
			"expected trail=<flow>/<trail>", value)
	}
	flow, trail, _ := strings.Cut(reference, "/")
	switch {
	case flow == "", trail == "", strings.Contains(trail, "/"):
		return evaluations.TrailRef{}, fmt.Errorf("--context %q does not name a trail; "+
			"expected trail=<flow>/<trail>", value)
	}
	return evaluations.TrailRef{Flow: flow, Trail: trail}, nil
}
