package aws

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
)

// getFilteredLambdaFuncs reads each page and counts functions before filtering.
func getFilteredLambdaFuncs(client LambdaAPI, filter *filters.CompiledResourceFilter) ([]types.FunctionConfiguration, int, error) {
	functions := []types.FunctionConfiguration{}
	listed := 0
	input := &lambda.ListFunctionsInput{}
	for {
		page, err := client.ListFunctions(context.TODO(), input)
		if err != nil {
			return functions, listed, err
		}
		listed += len(page.Functions)
		functions, err = appendMatchingAWSResources(functions, page.Functions, filter, lambdaFunctionName)
		if err != nil {
			return functions, listed, err
		}
		if page.NextMarker == nil {
			return functions, listed, nil
		}
		input.Marker = page.NextMarker
	}
}

func lambdaFunctionName(function types.FunctionConfiguration) string {
	return *function.FunctionName
}

// GetLambdaPackageData returns a digest and metadata of a Lambda function package
func (staticCreds *AWSStaticCreds) GetLambdaPackageData(filter *filters.ResourceFilterOptions, logger *logger.Logger) ([]*LambdaData, error) {
	client, err := NewLambdaClientFunc(staticCreds)
	if err != nil {
		return []*LambdaData{}, err
	}
	return getLambdaPackageDataFromClient(client, filter, logger)
}

// getLambdaPackageDataFromClient fetches Lambda function data using the provided LambdaAPI client.
func getLambdaPackageDataFromClient(client LambdaAPI, filter *filters.ResourceFilterOptions, logger *logger.Logger) ([]*LambdaData, error) {
	// Compile once for all pages of functions.
	compiledFilter := filter.Compile()
	functions, listed, err := getFilteredLambdaFuncs(client, compiledFilter)
	if err != nil {
		return []*LambdaData{}, err
	}
	compiledFilter.WarnIfLeftOutAll(listed, len(functions), "lambda functions", logger)
	return readLambdaPackages(client, functions)
}

func readLambdaPackages(client LambdaAPI, functions []types.FunctionConfiguration) ([]*LambdaData, error) {
	data := []*LambdaData{}
	var wg sync.WaitGroup
	var mutex sync.Mutex

	// The first error stops workers that have yet to start. Concurrent AWS
	// calls finish as before and contribute any successful results.
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	for _, function := range functions {
		name := lambdaFunctionName(function)
		wg.Go(func() {
			if ctx.Err() != nil {
				return
			}
			packageData, err := readLambdaPackage(client, name)
			if err != nil {
				cancel(err)
				return
			}

			mutex.Lock()
			data = append(data, packageData)
			mutex.Unlock()
		})
	}

	wg.Wait()
	return data, context.Cause(ctx)
}

func readLambdaPackage(client LambdaAPI, functionName string) (*LambdaData, error) {
	function, err := client.GetFunctionConfiguration(context.TODO(), &lambda.GetFunctionConfigurationInput{
		FunctionName: aws.String(functionName),
	})
	if err != nil {
		return &LambdaData{}, err
	}
	return processOneLambdaFunc(function)
}
