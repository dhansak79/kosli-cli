package main

import (
	"io"

	"github.com/kosli-dev/cli/internal/evaluate"
)

func (o *commonEvaluateOptions) evaluateLocally(out io.Writer, input, params map[string]any) error {
	if err := validateOutputRules(o.outputRules); err != nil {
		return err
	}

	policySource, err := loadPolicy(o.policyRef)
	if err != nil {
		return err
	}

	result, err := evaluate.Evaluate(string(policySource), input, params, o.outputRules...)
	if err != nil {
		return err
	}
	if len(o.outputRules) > 0 && o.output == "table" {
		logger.Warn("--output-rule values are only shown with --output json")
	}

	return printEvaluateResult(out, result, evaluationOutput{
		format:       o.output,
		input:        input,
		params:       params,
		showInput:    o.showInput,
		assertOnDeny: o.assertOnDeny(),
	})
}
