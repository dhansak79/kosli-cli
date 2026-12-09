package aws

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/stretchr/testify/require"
)

func TestLambdaDiscoveryReturnsLaterPageError(t *testing.T) {
	client := &lambdaLaterPageErrorClient{
		FakeLambdaClient: fakeLambdaClientWithFunctions("alpha", "beta", "gamma"),
		err:              errors.New("list later Lambda page"),
	}
	client.PageSize = 2
	filter := &filters.ResourceFilterOptions{IncludeNames: []string{"beta", "gamma"}}

	functions, listed, err := getFilteredLambdaFuncs(client, filter.Compile())

	require.ErrorIs(t, err, client.err)
	require.Equal(t, []string{"beta"}, functionNames(functions))
	require.Equal(t, 2, listed)

	data, err := getLambdaPackageDataFromClient(client, filter, logger.NewStandardLogger())
	require.ErrorIs(t, err, client.err)
	require.Equal(t, []*LambdaData{}, data)
}

func TestLambdaDiscoveryKeepsSuccessfulInFlightResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := &orderedLambdaConfigurationClient{
			FakeLambdaClient: fakeLambdaClientWithFunctions("alpha", "beta"),
			successStarted:   make(chan struct{}),
			failureStarted:   make(chan struct{}),
			err:              errors.New("read Lambda configuration"),
		}
		client.Functions[0].PackageType = types.PackageTypeImage

		data, err := getLambdaPackageDataFromClient(client, &filters.ResourceFilterOptions{}, logger.NewStandardLogger())

		require.ErrorIs(t, err, client.err)
		require.Len(t, data, 1)
		require.Equal(t, map[string]string{"alpha": "abc123"}, data[0].Digests)
	})
}

type lambdaLaterPageErrorClient struct {
	*FakeLambdaClient
	err error
}

func (f *lambdaLaterPageErrorClient) ListFunctions(ctx context.Context, params *lambda.ListFunctionsInput, opts ...func(*lambda.Options)) (*lambda.ListFunctionsOutput, error) {
	if params.Marker != nil {
		return nil, f.err
	}
	return f.FakeLambdaClient.ListFunctions(ctx, params, opts...)
}

type orderedLambdaConfigurationClient struct {
	*FakeLambdaClient
	successStarted chan struct{}
	failureStarted chan struct{}
	err            error
}

func (f *orderedLambdaConfigurationClient) GetFunctionConfiguration(ctx context.Context, params *lambda.GetFunctionConfigurationInput, opts ...func(*lambda.Options)) (*lambda.GetFunctionConfigurationOutput, error) {
	if *params.FunctionName == "alpha" {
		close(f.successStarted)
		<-f.failureStarted
		return f.FakeLambdaClient.GetFunctionConfiguration(ctx, params, opts...)
	}
	<-f.successStarted
	close(f.failureStarted)
	return nil, f.err
}
