package main

import (
	"fmt"
	urlPackage "net/url"
	"strconv"
	"strings"
)

// handleExpressions parses ~ and # expressions and returns
// a name (usually flow name), an ID (positive for fixed IDs or negative for reverse IDs),
// and an error if the expression is invalid
func handleExpressions(expression string) (string, int, error) {
	separator, ambiguous := expressionSeparator(expression, "~#")
	if ambiguous {
		return "", 0, fmt.Errorf("invalid expression: %s. Both '~' and '#' are present", expression)
	}
	if separator == "" {
		return expression, -1, nil
	}

	name, suffix, _ := strings.Cut(expression, separator)
	if name == "" {
		return "", 0, fmt.Errorf("invalid expression: %s. Flow name is missing", expression)
	}
	id, err := strconv.Atoi(suffix)
	if err != nil {
		return "", 0, fmt.Errorf("invalid expression: %s. '%s' is not an integer", expression, suffix)
	}
	if separator == "~" {
		id = -id - 1
	}
	return name, id, nil
}

// handleSnapshotExpressions parses ~, # and @ expressions and returns
// an environment name, a url encoded snapshot fragment,
// and an error if the expression is invalid
func handleSnapshotExpressions(expression string) (string, string, error) {
	separator, ambiguous := expressionSeparator(expression, "~#@")
	if ambiguous {
		return "", "", fmt.Errorf("invalid expression: %s. Only one of '@', '~' or '#' can be present", expression)
	}
	if separator == "" {
		return expression, "-1", nil
	}

	name, suffix, _ := strings.Cut(expression, separator)
	if name == "" {
		return "", "", fmt.Errorf("invalid expression: %s. Environment name is missing", expression)
	}
	return name, urlPackage.PathEscape(separator + suffix), nil
}

// handleArtifactExpression parses artifact expressions (with @ and :) and returns
// flow name, an ID (fingerprint or commit sha), the separator found, and an error
// if the expression is invalid
func handleArtifactExpression(expression string) (string, string, string, error) {
	separator, ambiguous := expressionSeparator(expression, "@:")
	if ambiguous {
		return "", "", "", fmt.Errorf("invalid expression: %s. Both '@' and ':' are present", expression)
	}
	if separator == "" {
		return "", "", "", fmt.Errorf("invalid expression: %s", expression)
	}

	flow, identity, _ := strings.Cut(expression, separator)
	if flow == "" {
		return "", "", "", fmt.Errorf("invalid expression: %s. Flow name is missing", expression)
	}
	if identity == "" {
		return "", "", "", fmt.Errorf("invalid expression: %s. Artifact identity is missing", expression)
	}
	return flow, identity, separator, nil
}

func expressionSeparator(expression, candidates string) (separator string, ambiguous bool) {
	for _, candidate := range candidates {
		if !strings.ContainsRune(expression, candidate) {
			continue
		}
		if separator != "" {
			return "", true
		}
		separator = string(candidate)
	}
	return separator, false
}

func handleCustomAttestationTypeExpression(expression string) (string, string, error) {
	items := strings.SplitN(expression, "@v", 2)
	if len(items) == 1 {
		return "", "", fmt.Errorf("version number should be given as '@v<version#>'")
	}
	if items[0] == "" {
		return "", "", fmt.Errorf("attestation type name is required")
	}

	return items[0], items[1], nil
}
